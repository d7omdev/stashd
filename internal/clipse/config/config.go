package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/d7omdev/stashd/internal/clipse/utils"
)

type Config struct {
	AllowDuplicates   bool              `json:"allowDuplicates"`
	HistoryFilePath   string            `json:"historyFile"`
	MaxHistory        int               `json:"maxHistory"`
	DeleteAfter       int               `json:"deleteAfter"`
	LogFilePath       string            `json:"logFile"`
	PollInterval      int               `json:"pollInterval"`
	MaxEntryLength    int               `json:"maxEntryLength"`
	ThemeFilePath     string            `json:"themeFile"`
	TempDirPath       string            `json:"tempDir"`
	KeyBindings       map[string]string `json:"keyBindings"`
	ImageDisplay      ImageDisplay      `json:"imageDisplay"`
	ExcludedApps      []string          `json:"excludedApps"`
	AutoPaste         AutoPaste         `json:"autoPaste"`
	EnableMouse       bool              `json:"enableMouse"`
	EnableDescription bool              `json:"enableDescription"`
}

type AutoPaste struct {
	Enabled bool   `json:"enabled"`
	Keybind string `json:"keybind"`
	Buffer  int    `json:"buffer"`
}

type ImageDisplay struct {
	Type      string `json:"type"`
	ScaleX    int    `json:"scaleX"`
	ScaleY    int    `json:"scaleY"`
	HeightCut int    `json:"heightCut"`
}

// Global config object, accessed and used when any configuration is needed.
var ClipseConfig = defaultConfig()

// ReadErr is why Init couldn't read the config, or nil. ClipseConfig then lacks the
// user's ignore list, so nothing may be recorded.
var ReadErr error

func Init() error {
	dir, path, err := configPaths()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		jsonData, err := json.MarshalIndent(defaultConfig(), "", "    ")
		if err != nil {
			return err
		}
		if err := os.WriteFile(path, jsonData, 0600); err != nil {
			return err
		}
	}

	ClipseConfig, ReadErr = Read()
	if ReadErr != nil {
		utils.LogERROR(fmt.Sprintf("%s (nothing is recorded or cleaned up until it is fixed)", ReadErr))
	}

	if err := initHistoryFile(); err != nil {
		return err
	}
	if err := os.MkdirAll(ClipseConfig.TempDirPath, 0700); err != nil {
		return err
	}
	if filepath.Dir(ClipseConfig.TempDirPath) == dir { // a folder the user chose keeps its own mode
		return os.Chmod(ClipseConfig.TempDirPath, 0700)
	}
	return nil
}

func configPaths() (dir, path string, err error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", "", fmt.Errorf("find config dir: %w", err)
	}
	dir = filepath.Join(base, defaultClipseDir)
	path = filepath.Join(dir, defaultConfigFile)
	if p := os.Getenv("STASHD_CONFIG_FILE"); p != "" {
		path = p
	}
	return dir, path, nil
}

// Read returns the config on disk without touching ClipseConfig. The result is
// usable even with an error, but then has no history limits: falling back to the
// default ones would delete clips from anyone who had raised them.
func Read() (Config, error) {
	c := defaultConfig()
	dir, path, err := configPaths()
	if err != nil {
		return c, err
	}
	data, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(data, &c)
	}
	if err != nil {
		err = fmt.Errorf("read %s: %w", path, err)
		c.MaxHistory, c.DeleteAfter = 0, 0
	}
	c.HistoryFilePath = utils.ExpandRel(utils.ExpandHome(c.HistoryFilePath), dir)
	c.TempDirPath = utils.ExpandRel(utils.ExpandHome(c.TempDirPath), dir)
	c.ThemeFilePath = utils.ExpandRel(utils.ExpandHome(c.ThemeFilePath), dir)
	c.LogFilePath = utils.ExpandRel(utils.ExpandHome(c.LogFilePath), dir)
	return c, err
}
