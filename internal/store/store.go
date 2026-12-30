// Package store is Stashd's SQLite history. It implements clipse's
// config.HistoryBackend, so clipse's capture code writes here unchanged.
package store

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/d7omdev/stashd/internal/clipse/config"
	"github.com/d7omdev/stashd/internal/clipse/utils"
	"github.com/d7omdev/stashd/internal/kind"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// Clip is a stored item with the extra metadata the UI needs.
type Clip struct {
	ID        int64     `json:"id"`
	Value     string    `json:"value"`
	Recorded  string    `json:"recorded"` // clipse timestamp, used as the stable key
	FilePath  string    `json:"filePath"` // "null" for text, like clipse
	Pinned    bool      `json:"pinned"`
	Kind      kind.Kind `json:"kind"`
	SourceApp string    `json:"sourceApp"`
	CreatedAt time.Time `json:"createdAt"`
}

// ImageName is the name an image was given, or "" when it only has clipse's file label.
func (c Clip) ImageName() string {
	if strings.HasPrefix(c.Value, "📷 ") {
		return ""
	}
	return c.Value
}

func (c Clip) item() config.ClipboardItem {
	return config.ClipboardItem{Value: c.Value, Recorded: c.Recorded, FilePath: c.FilePath, Pinned: c.Pinned}
}

// Rules are the history limits. Zero means "no limit".
type Rules struct {
	AllowDuplicates bool
	MaxItems        int           // unpinned items kept
	MaxAge          time.Duration // unpinned items older than this are dropped
}

type Store struct {
	db    *sql.DB
	Rules Rules
	// SourceApp, when set, names the app a new clip came from.
	SourceApp func() string
	// ImageName, when set, is stored as the value of a new image, so search finds it.
	ImageName string
	now       func() time.Time
}

const schema = `
CREATE TABLE IF NOT EXISTS clips (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  value      TEXT    NOT NULL,
  recorded   TEXT    NOT NULL UNIQUE,
  file_path  TEXT    NOT NULL DEFAULT 'null',
  pinned     INTEGER NOT NULL DEFAULT 0,
  kind       TEXT    NOT NULL DEFAULT 'text',
  source_app TEXT    NOT NULL DEFAULT '',
  created_ns INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS clips_created ON clips(created_ns DESC);
CREATE INDEX IF NOT EXISTS clips_value ON clips(value) WHERE file_path = 'null';
`

// DefaultPath is $STASHD_DB, else $XDG_DATA_HOME/stashd/stashd.db.
func DefaultPath() string {
	if p := os.Getenv("STASHD_DB"); p != "" {
		return p
	}
	dir := os.Getenv("XDG_DATA_HOME")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dir, "stashd", "stashd.db")
}

// Open opens (and creates) the database at path.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	if err := makePrivate(path); err != nil {
		return nil, err
	}
	// immediate: transactions here read before they write, and SQLite fails that
	// upgrade with SQLITE_BUSY (ignoring busy_timeout) when another process wrote in between.
	db, err := sql.Open("sqlite", "file:"+path+"?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=secure_delete(1)")
	if err != nil {
		return nil, err
	}
	if err := initSchema(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}
	return &Store{db: db, now: time.Now}, nil
}

// initSchema retries while the database is busy: switching a new file to WAL
// ignores busy_timeout, so processes creating it together would fail.
func initSchema(db *sql.DB) error {
	deadline := time.Now().Add(5 * time.Second)
	for {
		_, err := db.Exec(schema)
		var e *sqlite.Error
		if !errors.As(err, &e) || e.Code()&0xff != sqlite3.SQLITE_BUSY || time.Now().After(deadline) {
			return err
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (s *Store) Close() error { return s.db.Close() }

// makePrivate creates the database readable by the user only, and tightens files
// from versions that used the default umask. SQLite gives new -wal and -shm files the same mode.
func makePrivate(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	f.Close()
	for _, p := range []string{path, path + "-wal", path + "-shm"} {
		if err := os.Chmod(p, 0o600); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// flushDeleted empties the write-ahead log, which otherwise keeps the text of deleted clips.
func (s *Store) flushDeleted() {
	var busy, frames, done int
	if err := s.db.QueryRow(`PRAGMA wal_checkpoint(TRUNCATE)`).Scan(&busy, &frames, &done); err != nil {
		utils.LogERROR("wal checkpoint: " + err.Error())
	} else if busy != 0 {
		utils.LogERROR("wal checkpoint: database busy, deleted text stays in the log until the next one")
	}
}

// PurgeOldDeleted rewrites a database from before secure_delete once, so clips
// deleted back then are really gone. user_version records that it ran.
func (s *Store) PurgeOldDeleted() error {
	var v int
	if err := s.db.QueryRow(`PRAGMA user_version`).Scan(&v); err != nil || v >= 1 {
		return err
	}
	if _, err := s.db.Exec(`VACUUM`); err != nil {
		return err
	}
	if _, err := s.db.Exec(`PRAGMA user_version = 1`); err != nil {
		return err
	}
	s.flushDeleted()
	return nil
}

func (s *Store) source() string {
	if s.SourceApp == nil {
		return ""
	}
	return s.SourceApp()
}

// Add implements config.HistoryBackend.
func (s *Store) Add(item config.ClipboardItem) error {
	if item.FilePath == "" {
		item.FilePath = "null"
	}
	if item.Value == "" && item.FilePath == "null" {
		return nil
	}
	if item.FilePath != "null" && s.ImageName != "" {
		item.Value = s.ImageName
	}
	now := s.now()
	if item.Recorded == "" {
		item.Recorded = now.Format(utils.DateLayout)
	}
	return s.insert(Clip{Value: item.Value, Recorded: item.Recorded, FilePath: item.FilePath, Pinned: item.Pinned,
		Kind: kind.Detect(item.Value, item.FilePath != "null"), SourceApp: s.source(), CreatedAt: now}, true)
}

func (s *Store) insert(c Clip, applyRules bool) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var orphanFiles []string
	if !s.Rules.AllowDuplicates {
		dups, err := duplicates(tx, c.item())
		if err != nil {
			return err
		}
		for _, d := range dups {
			c.Pinned = c.Pinned || d.Pinned
			if _, err := tx.Exec(`DELETE FROM clips WHERE id = ?`, d.ID); err != nil {
				return err
			}
			if d.FilePath != "null" && d.FilePath != c.FilePath {
				orphanFiles = append(orphanFiles, d.FilePath)
			}
		}
	}
	_, err = tx.Exec(`INSERT INTO clips(value, recorded, file_path, pinned, kind, source_app, created_ns) VALUES(?,?,?,?,?,?,?)`,
		c.Value, c.Recorded, c.FilePath, c.Pinned, string(c.Kind), c.SourceApp, c.CreatedAt.UnixNano())
	if err != nil {
		return err
	}
	if applyRules {
		files, err := s.prune(tx)
		if err != nil {
			return err
		}
		orphanFiles = append(orphanFiles, files...)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	removeFiles(orphanFiles)
	return nil
}

// duplicates finds rows with the same text, or whose image file has the same bytes.
func duplicates(tx *sql.Tx, item config.ClipboardItem) ([]Clip, error) {
	var rows *sql.Rows
	var err error
	if item.FilePath == "null" {
		rows, err = tx.Query(`SELECT `+cols+` FROM clips WHERE file_path = 'null' AND value = ?`, item.Value)
	} else {
		rows, err = tx.Query(`SELECT ` + cols + ` FROM clips WHERE file_path != 'null'`)
	}
	if err != nil {
		return nil, err
	}
	all, err := scan(rows)
	if err != nil || item.FilePath == "null" {
		return all, err
	}
	var out []Clip
	for _, c := range all {
		if sameFile(c.FilePath, item.FilePath) {
			out = append(out, c)
		}
	}
	return out, nil
}

func sameFile(a, b string) bool {
	if a == b {
		return true
	}
	sa, err := os.Stat(a)
	if err != nil {
		return false
	}
	sb, err := os.Stat(b)
	if err != nil || sa.Size() != sb.Size() {
		return false
	}
	da, err := os.ReadFile(a)
	if err != nil {
		return false
	}
	db, err := os.ReadFile(b)
	return err == nil && bytes.Equal(da, db)
}

// prune applies MaxAge and MaxItems to unpinned rows and returns image files to delete.
func (s *Store) prune(tx *sql.Tx) ([]string, error) {
	var files []string
	collect := func(where string, args ...any) error {
		rows, err := tx.Query(`SELECT file_path FROM clips WHERE pinned = 0 AND `+where, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var fp string
			if err := rows.Scan(&fp); err != nil {
				return err
			}
			if fp != "null" {
				files = append(files, fp)
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
		_, err = tx.Exec(`DELETE FROM clips WHERE pinned = 0 AND `+where, args...)
		return err
	}
	if s.Rules.MaxAge > 0 {
		if err := collect(`created_ns < ?`, s.now().Add(-s.Rules.MaxAge).UnixNano()); err != nil {
			return nil, err
		}
	}
	if s.Rules.MaxItems > 0 {
		if err := collect(`id NOT IN (SELECT id FROM clips WHERE pinned = 0 ORDER BY created_ns DESC, id DESC LIMIT ?)`, s.Rules.MaxItems); err != nil {
			return nil, err
		}
	}
	return files, nil
}

// Prune applies the rules now (the daemon calls this periodically for MaxAge).
func (s *Store) Prune() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	files, err := s.prune(tx)
	if err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	removeFiles(files)
	s.flushDeleted()
	return nil
}

const cols = `id, value, recorded, file_path, pinned, kind, source_app, created_ns`

func scan(rows *sql.Rows) ([]Clip, error) {
	defer rows.Close()
	var out []Clip
	for rows.Next() {
		var c Clip
		var k string
		var ns int64
		if err := rows.Scan(&c.ID, &c.Value, &c.Recorded, &c.FilePath, &c.Pinned, &k, &c.SourceApp, &ns); err != nil {
			return nil, err
		}
		c.Kind, c.CreatedAt = kind.Kind(k), time.Unix(0, ns)
		out = append(out, c)
	}
	return out, rows.Err()
}

// List returns clips newest first, pinned and unpinned together.
func (s *Store) List(limit int) ([]Clip, error) {
	q := `SELECT ` + cols + ` FROM clips ORDER BY created_ns DESC, id DESC`
	if limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", limit)
	}
	rows, err := s.db.Query(q)
	if err != nil {
		return nil, err
	}
	return scan(rows)
}

// History implements config.HistoryBackend.
func (s *Store) History() []config.ClipboardItem {
	clips, err := s.List(0)
	if err != nil {
		utils.LogERROR(fmt.Sprintf("history: %s", err))
		return nil
	}
	out := make([]config.ClipboardItem, len(clips))
	for i, c := range clips {
		out[i] = c.item()
	}
	return out
}

// Delete implements config.HistoryBackend.
func (s *Store) Delete(timeStamps []string) error {
	var files []string
	defer func() { removeFiles(files) }() // also after a mid-loop error, so deleted rows don't leave image files behind
	for _, ts := range timeStamps {
		var fp string
		err := s.db.QueryRow(`DELETE FROM clips WHERE recorded = ? RETURNING file_path`, ts).Scan(&fp)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		if fp != "null" {
			files = append(files, fp)
		}
	}
	s.flushDeleted()
	return nil
}

// Clear implements config.HistoryBackend with clipse's clear types:
// "all", "images", "text", and anything else keeps only pinned items.
func (s *Store) Clear(clearType string) error {
	where := map[string]string{"all": "1=1", "images": "file_path != 'null'", "text": "file_path = 'null'"}[clearType]
	if where == "" {
		where = "pinned = 0"
	}
	rows, err := s.db.Query(`DELETE FROM clips WHERE ` + where + ` RETURNING file_path`)
	if err != nil {
		return err
	}
	defer rows.Close()
	var files []string
	for rows.Next() {
		var fp string
		if err := rows.Scan(&fp); err != nil {
			return err
		}
		if fp != "null" {
			files = append(files, fp)
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	removeFiles(files)
	s.flushDeleted()
	return nil
}

// TogglePin implements config.HistoryBackend; it returns the previous state like upstream.
func (s *Store) TogglePin(timeStamp string) (bool, error) {
	var was bool
	err := s.db.QueryRow(`UPDATE clips SET pinned = 1 - pinned WHERE recorded = ? RETURNING 1 - pinned`, timeStamp).Scan(&was)
	if errors.Is(err, sql.ErrNoRows) {
		return false, fmt.Errorf("no clip recorded at %s", timeStamp)
	}
	return was, err
}

// Import inserts clips as-is (keeping timestamps and pins) without applying limits.
func (s *Store) Import(clips []Clip) (int, error) {
	n := 0
	for _, c := range clips {
		if c.FilePath == "" {
			c.FilePath = "null"
		}
		if c.Kind == "" {
			c.Kind = kind.Detect(c.Value, c.FilePath != "null")
		}
		var exists bool
		if err := s.db.QueryRow(`SELECT EXISTS(SELECT 1 FROM clips WHERE recorded = ?)`, c.Recorded).Scan(&exists); err != nil {
			return n, err
		}
		if exists {
			continue
		}
		if err := s.insert(c, false); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

func removeFiles(files []string) {
	for _, f := range files {
		if strings.TrimSpace(f) == "" {
			continue
		}
		if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
			utils.LogERROR(fmt.Sprintf("failed to delete image file %s: %s", f, err))
		}
	}
}

var _ config.HistoryBackend = (*Store)(nil)
