// Package state holds small runtime switches (pause) in ~/.config/stashd/state.json.
package state

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/d7omdev/stashd/internal/atomicfile"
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
	raw, _ := json.MarshalIndent(s, "", "  ")
	return atomicfile.Write(path(), raw, 0o700)
}
