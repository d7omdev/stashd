package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"

	"github.com/d7omdev/stashd/internal/clipse/utils"
)

// Deleted is a removed clip held in memory only, so undo never leaves a deleted secret on disk.
//
// ponytail: image bytes stay in RAM for the undo window; cap them if bulk-deleting huge images hurts.
type Deleted struct {
	clip  Clip
	image []byte
}

// Take deletes clips and returns what PutBack needs to restore them. Unknown
// timestamps are skipped. An image that can't be read is deleted without undo.
func (s *Store) Take(timeStamps []string) ([]Deleted, error) {
	var out []Deleted
	for _, ts := range timeStamps {
		rows, err := s.db.Query(`SELECT `+cols+` FROM clips WHERE recorded = ?`, ts)
		if err != nil {
			return nil, err
		}
		clips, err := scan(rows)
		if err != nil {
			return nil, err
		}
		for _, c := range clips {
			d := Deleted{clip: c}
			if c.FilePath != "null" {
				if d.image, err = os.ReadFile(c.FilePath); err != nil {
					utils.LogERROR("no undo for image: " + err.Error())
					continue
				}
			}
			out = append(out, d)
		}
	}
	return out, s.Delete(timeStamps)
}

// PutBack restores clips with their time and pin. Text copied again since the
// delete stays where it is and only regains the pin.
func (s *Store) PutBack(deleted []Deleted) error {
	for _, d := range deleted {
		if d.clip.FilePath == "null" && !s.Rules.AllowDuplicates {
			var id int64
			err := s.db.QueryRow(`UPDATE clips SET pinned = max(pinned, ?) WHERE file_path = 'null' AND value = ? RETURNING id`, d.clip.Pinned, d.clip.Value).Scan(&id)
			if err == nil {
				continue
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
		if d.image != nil {
			if err := os.WriteFile(d.clip.FilePath, d.image, 0o600); err != nil {
				return fmt.Errorf("restore image: %w", err)
			}
		}
		if _, err := s.Import([]Clip{d.clip}); err != nil {
			return err
		}
	}
	return nil
}
