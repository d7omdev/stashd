// Package importer brings an existing clipse history into Stashd, pins included.
// It reads the file with clipse's own loader (config.ReadJSONHistory).
package importer

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/d7omdev/stashd/internal/clipse/config"
	"github.com/d7omdev/stashd/internal/clipse/utils"
	"github.com/d7omdev/stashd/internal/store"
)

// ClipseHistoryPath finds clipse's history file, honouring historyFile in its config.json.
func ClipseHistoryPath() (string, error) {
	confDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(confDir, "clipse")
	path := filepath.Join(dir, "clipboard_history.json")
	if raw, err := os.ReadFile(filepath.Join(dir, "config.json")); err == nil {
		var c struct {
			HistoryFile string `json:"historyFile"`
		}
		if json.Unmarshal(raw, &c) == nil && c.HistoryFile != "" {
			path = utils.ExpandRel(utils.ExpandHome(c.HistoryFile), dir)
		}
	}
	return path, nil
}

// Result summarises an import.
type Result struct {
	Found, Imported, Pinned, Images, MissingImages int
}

// Import copies clipse items (and their image files, into imageDir) into s.
// Running it twice is safe: items already present (same timestamp) are skipped.
func Import(s *store.Store, historyPath, imageDir string) (Result, error) {
	items, err := config.ReadJSONHistory(historyPath)
	if err != nil {
		return Result{}, fmt.Errorf("read clipse history: %w", err)
	}
	res := Result{Found: len(items)}
	clips := make([]store.Clip, 0, len(items))
	// clipse stores newest first; insert oldest first so ids follow time.
	for i := len(items) - 1; i >= 0; i-- {
		it := items[i]
		created, err := time.ParseInLocation(utils.DateLayout, it.Recorded, time.Local)
		if err != nil {
			created = time.Now()
		}
		c := store.Clip{Value: it.Value, Recorded: it.Recorded, FilePath: it.FilePath, Pinned: it.Pinned, CreatedAt: created}
		if c.FilePath != "" && c.FilePath != "null" {
			dst, err := copyImage(c.FilePath, imageDir)
			if err != nil {
				res.MissingImages++
				continue
			}
			c.FilePath = dst
			res.Images++
		}
		if c.Pinned {
			res.Pinned++
		}
		clips = append(clips, c)
	}
	n, err := s.Import(clips)
	res.Imported = n
	return res, err
}

func copyImage(src, dir string) (string, error) {
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, filepath.Base(src))
	if _, err := os.Stat(dst); err == nil {
		return dst, nil
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(dst)
		return "", err
	}
	return dst, out.Close()
}
