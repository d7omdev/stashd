package config

// Stashd addition (not in upstream clipse): the history functions in history.go
// keep their upstream signatures, but when Backend is set they delegate to it
// instead of reading and rewriting clipboard_history.json. Stashd plugs its
// SQLite store in here; the JSON code stays for importing clipse history.

import (
	"encoding/json"
	"os"
)

// HistoryBackend is the storage behind clipse's history API.
type HistoryBackend interface {
	// Add stores a new item at the top, applying duplicate and size rules.
	Add(item ClipboardItem) error
	// History returns all items, newest first.
	History() []ClipboardItem
	Delete(timeStamps []string) error
	Clear(clearType string) error
	// TogglePin flips the pin state and returns the previous state, like upstream.
	TogglePin(timeStamp string) (bool, error)
}

// Backend, when non-nil, replaces the JSON file as history storage.
var Backend HistoryBackend

// ReadJSONHistory decodes a clipse clipboard_history.json file.
func ReadJSONHistory(path string) ([]ClipboardItem, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var data ClipboardHistory
	if err := json.NewDecoder(f).Decode(&data); err != nil {
		return nil, err
	}
	return data.ClipboardHistory, nil
}

// IsDuplicate exposes upstream's duplicate rule (same text, or same image identifier).
func IsDuplicate(a, b ClipboardItem) bool { return isItemDuplicate(a, b) }

// Stashd addition: upstream hard-codes ~/.config/clipse and clipse.log. These
// are variables so Stashd can use ~/.config/stashd without touching Init.
var (
	defaultClipseDir = "clipse"
	defaultLogFile   = "clipse.log"
)

// SetAppDir changes the config directory name and log file name used by Init.
func SetAppDir(dir, logFile string) {
	defaultClipseDir, defaultLogFile = dir, logFile
	ClipseConfig = defaultConfig()
}
