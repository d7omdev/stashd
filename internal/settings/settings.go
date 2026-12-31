// Package settings holds Stashd's user settings.
//
// Two files, so nothing is invented twice:
//   - settings.json: window, popup, tray and command settings. Keys use
//     clipse-gui's setting names where clipse-gui had the same setting, so its
//     settings.ini maps over one to one (see ImportClipseGUI).
//   - config.json: clipse's own config (history limits, excluded apps,
//     duplicates). The service reads it through clipse's loader, so the
//     Storage and Privacy settings are edited there (see ServiceConfig), and
//     keys Stashd doesn't know about are kept as they are.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/d7omdev/stashd/internal/atomicfile"
	"github.com/d7omdev/stashd/internal/paste"
)

// Settings is settings.json. Groups follow the Settings window:
// General, Privacy, Storage, Appearance, Shortcuts.
type Settings struct {
	// General
	EnterToPaste         bool `json:"enter_to_paste"`         // Enter pastes into the previous app (off: Enter only copies)
	HoverToSelect        bool `json:"hover_to_select"`        // moving the pointer over a row selects it
	ClearSearchOnEscape  bool `json:"clear_search_on_escape"` // first Esc clears the search, second closes
	OpenLinksWithBrowser bool `json:"open_links_with_browser"`
	OpenOnSpace          bool `json:"open_on_space"` // Space opens a link or path clip instead of previewing it
	MinimizeToTray       bool `json:"minimize_to_tray"`
	TrayItemsCount       int  `json:"tray_items_count"`
	TrayPasteOnSelect    bool `json:"tray_paste_on_select"`
	StartOnLogin         bool `json:"start_on_login"`

	// Privacy (the ignore list itself lives in config.json, see ServiceConfig)
	SkipPasswordManagers bool `json:"skip_password_managers"`

	// Storage
	ProtectPinnedItems bool `json:"protect_pinned_items"` // ask before deleting a pinned clip

	// Appearance
	Theme       string `json:"theme"`        // "system" | "dark" | "light" | "palette" (the desktop's Qt colours)
	AccentColor string `json:"accent_color"` // one accent, used for selection and switches
	Colors      Colors `json:"colors"`
	CompactMode bool   `json:"compact_mode"`
	// The main window drops its own shadow, margin and rounded corners, so the
	// compositor's border sits right against it.
	CompositorDecorations bool `json:"compositor_decorations"`

	// Shortcuts (global keys are bound in the compositor; these are shown in the window)
	PopupShortcut  string `json:"popup_shortcut"`
	WindowShortcut string `json:"window_shortcut"`

	// Commands (clipse-gui names and defaults)
	CopyToolCmd               string `json:"copy_tool_cmd"`
	X11CopyToolCmd            string `json:"x11_copy_tool_cmd"`
	PasteSimulationCmdWayland string `json:"paste_simulation_cmd_wayland"`
	PasteSimulationCmdX11     string `json:"paste_simulation_cmd_x11"`
	PasteSimulationDelayMs    int    `json:"paste_simulation_delay_ms"`
}

// Colors replace the theme's own colours, whichever theme is on. Empty keeps the theme's.
type Colors struct {
	Background string `json:"background"`
	Surface    string `json:"surface"`
	Text       string `json:"text"`
	Muted      string `json:"muted"`
	Accent     string `json:"accent"`
}

// Accents offered by the picker. The first is the default.
var Accents = []string{"#7c9cff", "#a78bfa", "#f472b6", "#fb7185", "#fb923c", "#facc15", "#4ade80", "#2dd4bf", "#38bdf8"}

func Defaults() Settings {
	return Settings{
		EnterToPaste:              true,
		HoverToSelect:             true,
		ClearSearchOnEscape:       true,
		OpenLinksWithBrowser:      true,
		OpenOnSpace:               true,
		MinimizeToTray:            true,
		TrayItemsCount:            20,
		TrayPasteOnSelect:         true,
		SkipPasswordManagers:      true,
		ProtectPinnedItems:        false,
		Theme:                     "system",
		AccentColor:               Accents[0],
		PopupShortcut:             "Super+V",
		WindowShortcut:            "Super+Shift+V",
		CopyToolCmd:               "wl-copy",
		X11CopyToolCmd:            "xclip -i -selection clipboard",
		PasteSimulationCmdWayland: "wtype -M ctrl -P v -p v -m ctrl",
		PasteSimulationCmdX11:     "xdotool key --clearmodifiers ctrl+v",
		PasteSimulationDelayMs:    150,
	}
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Normalize fixes values that would break the app, keeping everything else.
func (s *Settings) Normalize() {
	d := Defaults()
	switch s.Theme {
	case "system", "dark", "light", "palette":
	default:
		s.Theme = d.Theme
	}
	if !hexColor.MatchString(s.AccentColor) {
		s.AccentColor = d.AccentColor
	}
	s.AccentColor = strings.ToLower(s.AccentColor)
	for _, c := range []*string{&s.Colors.Background, &s.Colors.Surface, &s.Colors.Text, &s.Colors.Muted, &s.Colors.Accent} {
		if !hexColor.MatchString(*c) {
			*c = ""
		}
		*c = strings.ToLower(*c)
	}
	if s.TrayItemsCount < 0 || s.TrayItemsCount > 50 {
		s.TrayItemsCount = d.TrayItemsCount
	}
	if s.PasteSimulationDelayMs < 0 || s.PasteSimulationDelayMs > 5000 {
		s.PasteSimulationDelayMs = d.PasteSimulationDelayMs
	}
	if strings.TrimSpace(s.CopyToolCmd) == "" {
		s.CopyToolCmd = d.CopyToolCmd
	}
	if strings.TrimSpace(s.X11CopyToolCmd) == "" {
		s.X11CopyToolCmd = d.X11CopyToolCmd
	}
}

// PasteCommands are the copy and paste-simulation commands from these settings.
func (s Settings) PasteCommands() paste.Commands {
	return paste.Commands{
		CopyToolCmd:               s.CopyToolCmd,
		X11CopyToolCmd:            s.X11CopyToolCmd,
		PasteSimulationCmdWayland: s.PasteSimulationCmdWayland,
		PasteSimulationCmdX11:     s.PasteSimulationCmdX11,
		PasteSimulationDelayMs:    s.PasteSimulationDelayMs,
	}
}

// Dir is ~/.config/stashd (or $XDG_CONFIG_HOME/stashd).
func Dir() string {
	base, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "stashd")
}

func Path() string {
	if p := os.Getenv("STASHD_SETTINGS_FILE"); p != "" {
		return p
	}
	return filepath.Join(Dir(), "settings.json")
}

// Load reads settings.json. Missing file or missing keys get defaults.
func Load() (Settings, error) { return LoadFrom(Path()) }

func LoadFrom(path string) (Settings, error) {
	s := Defaults()
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return Defaults(), fmt.Errorf("%s: %w", path, err)
	}
	s.Normalize()
	return s, nil
}

func Save(s Settings) error { return SaveTo(Path(), s) }

// SaveTo writes atomically (temp file + rename) so a crash never leaves half a file.
func SaveTo(path string, s Settings) error {
	s.Normalize()
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(path, append(b, '\n'), 0o755)
}

// Set changes one setting by its JSON key, from the Settings window.
// value is the JSON encoding of the new value (true, 20, "#7c9cff").
func (s *Settings) Set(key string, value json.RawMessage) error {
	m := map[string]json.RawMessage{}
	b, _ := json.Marshal(s)
	_ = json.Unmarshal(b, &m)
	if _, ok := m[key]; !ok {
		return fmt.Errorf("unknown setting %q", key)
	}
	m[key] = value
	b, _ = json.Marshal(m)
	next := *s
	if err := json.Unmarshal(b, &next); err != nil {
		return fmt.Errorf("setting %q: %w", key, err)
	}
	next.Normalize()
	*s = next
	return nil
}
