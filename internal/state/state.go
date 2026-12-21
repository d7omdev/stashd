// Package state holds small runtime switches (pause) in ~/.config/stashd/state.json.
package state

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type State struct {
	Paused bool `json:"paused"`
}

func path() string {
	if p := os.Getenv("STASHD_STATE"); p != "" {
		return p
	}
	dir, _ := os.UserConfigDir()
	return filepath.Join(dir, "stashd", "state.json")
}

func Load() (State, error) {
	var s State
	raw, err := os.ReadFile(path())
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal(raw, &s)
}

func SetPaused(p bool) error {
	s, _ := Load()
	s.Paused = p
	if err := os.MkdirAll(filepath.Dir(path()), 0o700); err != nil {
		return err
	}
	raw, _ := json.MarshalIndent(s, "", "  ")
	tmp := path() + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path())
}
