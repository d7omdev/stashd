package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoadMissingGivesDefaults(t *testing.T) {
	s, err := LoadFrom(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil || !reflect.DeepEqual(s, Defaults()) {
		t.Fatalf("%v %+v", err, s)
	}
}

func TestSaveLoadRoundTripAndPartialFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	s := Defaults()
	s.Theme, s.AccentColor, s.TrayItemsCount = "light", "#F472B6", 9
	if err := SaveTo(p, s); err != nil {
		t.Fatal(err)
	}
	got, err := LoadFrom(p)
	if err != nil || got.Theme != "light" || got.AccentColor != "#f472b6" || got.TrayItemsCount != 9 {
		t.Fatalf("%v %+v", err, got)
	}
	// A file with only some keys keeps defaults for the rest.
	os.WriteFile(p, []byte(`{"compact_mode": true}`), 0o644)
	got, _ = LoadFrom(p)
	if !got.CompactMode || got.PasteSimulationDelayMs != 150 || got.Theme != "system" {
		t.Fatalf("%+v", got)
	}
	// No temp files left behind.
	entries, _ := os.ReadDir(filepath.Dir(p))
	if len(entries) != 1 {
		t.Fatalf("leftovers: %v", entries)
	}
}

func TestNormalizeRejectsBadValues(t *testing.T) {
	s := Defaults()
	s.Theme, s.AccentColor, s.TrayItemsCount, s.CopyToolCmd = "neon", "red", 999, " "
	s.Normalize()
	d := Defaults()
	if s.Theme != d.Theme || s.AccentColor != d.AccentColor || s.TrayItemsCount != d.TrayItemsCount || s.CopyToolCmd != d.CopyToolCmd {
		t.Fatalf("%+v", s)
	}
}

func TestThemePaletteAndColors(t *testing.T) {
	s := Defaults()
	if err := s.Set("theme", json.RawMessage(`"palette"`)); err != nil || s.Theme != "palette" {
		t.Fatal(err, s.Theme)
	}
	if err := s.Set("colors", json.RawMessage(`{"background":"#002B36","text":"red"}`)); err != nil {
		t.Fatal(err)
	}
	if want := (Colors{Background: "#002b36"}); s.Colors != want {
		t.Fatalf("got %+v, want %+v", s.Colors, want)
	}
	// Setting one colour keeps the others; an empty one goes back to the theme's.
	if err := s.Set("colors", json.RawMessage(`{"accent":"#268bd2"}`)); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "settings.json")
	if err := SaveTo(p, s); err != nil {
		t.Fatal(err)
	}
	got, err := LoadFrom(p)
	if want := (Colors{Background: "#002b36", Accent: "#268bd2"}); err != nil || got.Colors != want {
		t.Fatalf("%v got %+v, want %+v", err, got.Colors, want)
	}
	if err := s.Set("colors", json.RawMessage(`{"background":""}`)); err != nil || s.Colors.Background != "" {
		t.Fatal(err, s.Colors)
	}
}

func TestSet(t *testing.T) {
	s := Defaults()
	if err := s.Set("accent_color", json.RawMessage(`"#4ade80"`)); err != nil || s.AccentColor != "#4ade80" {
		t.Fatal(err, s.AccentColor)
	}
	if err := s.Set("hover_to_select", json.RawMessage(`false`)); err != nil || s.HoverToSelect {
		t.Fatal(err)
	}
	if err := s.Set("nope", json.RawMessage(`1`)); err == nil {
		t.Fatal("unknown key accepted")
	}
	if err := s.Set("tray_items_count", json.RawMessage(`"many"`)); err == nil || s.TrayItemsCount != 20 {
		t.Fatal("bad type accepted", s.TrayItemsCount)
	}
}

func TestServiceConfigKeepsOtherKeys(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	os.WriteFile(p, []byte(`{"maxHistory": 100, "deleteAfter": 0, "historyFile": "clipboard_history.json", "keyBindings": {"choose": "enter"}}`), 0o644)
	c, err := LoadService(p)
	if err != nil || c.MaxHistory != 100 || c.KeepDays != 0 {
		t.Fatalf("%v %+v", err, c)
	}
	c.MaxHistory, c.KeepDays = 500, 30
	c.ExcludedApps = []string{"KeePassXC", " keepassxc ", "", "Bitwarden"}
	if err := SaveService(p, c); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	var raw map[string]any
	json.Unmarshal(b, &raw)
	if raw["historyFile"] != "clipboard_history.json" || raw["keyBindings"] == nil {
		t.Fatalf("lost keys: %s", b)
	}
	if raw["deleteAfter"].(float64) != 30*86400 || raw["maxHistory"].(float64) != 500 {
		t.Fatalf("%s", b)
	}
	c2, _ := LoadService(p)
	if !reflect.DeepEqual(c2.ExcludedApps, []string{"KeePassXC", "Bitwarden"}) || c2.KeepDays != 30 {
		t.Fatalf("%+v", c2)
	}
	if SaveService(p, ServiceConfig{MaxHistory: -1}) == nil {
		t.Fatal("negative accepted")
	}
}

func TestImportClipseGUI(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.ini")
	ini := `[General]
clipse_dir = ~/.config/clipse
enter_to_paste = False
compact_mode = True
hover_to_select = yes
tray_items_count = 12
paste_simulation_delay_ms = oops

[Style]
accent_color = #ffcc00
selection_color = #4A90E2
theme = Adwaita-dark

; comment
[Commands]
paste_simulation_cmd_wayland = wtype -M ctrl -M shift -P v -p v -m shift -m ctrl
`
	os.WriteFile(p, []byte(ini), 0o644)
	s := Defaults()
	took, err := ImportClipseGUI(p, &s)
	if err != nil {
		t.Fatal(err)
	}
	if s.EnterToPaste || !s.CompactMode || !s.HoverToSelect || s.TrayItemsCount != 12 {
		t.Fatalf("general: %+v", s)
	}
	if s.PasteSimulationDelayMs != 150 {
		t.Fatal("malformed int should be skipped")
	}
	if s.AccentColor != "#4a90e2" || s.Theme != "dark" {
		t.Fatalf("style: %s %s", s.AccentColor, s.Theme)
	}
	if !strings.Contains(s.PasteSimulationCmdWayland, "shift") {
		t.Fatal("commands not imported")
	}
	if strings.Contains(strings.Join(took, ","), "paste_simulation_delay_ms") {
		t.Fatalf("reported a skipped key: %v", took)
	}
	if _, err := ImportClipseGUI(filepath.Join(t.TempDir(), "missing.ini"), &s); err == nil {
		t.Fatal("missing file should error")
	}
}

func TestOpenOnSpaceDefaultsOnForOldFiles(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	os.WriteFile(p, []byte(`{"compact_mode": true}`), 0o644)
	got, err := LoadFrom(p)
	if err != nil || !got.OpenOnSpace {
		t.Fatalf("open_on_space should default on: %+v %v", got.OpenOnSpace, err)
	}
}

func TestPasteCommands(t *testing.T) {
	c := Defaults().PasteCommands()
	if c.CopyToolCmd != "wl-copy" || c.PasteSimulationCmdWayland != "wtype -M ctrl -P v -p v -m ctrl" || c.PasteSimulationDelayMs != 150 {
		t.Errorf("defaults drifted from clipse-gui: %+v", c)
	}
}

func TestCompositorDecorationsDefaultsOffAndCanBeSet(t *testing.T) {
	p := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(p, []byte(`{"theme":"dark"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := LoadFrom(p)
	if err != nil || s.CompositorDecorations {
		t.Fatalf("should default off for old files: %+v %v", s.CompositorDecorations, err)
	}
	if err := s.Set("compositor_decorations", []byte("true")); err != nil {
		t.Fatal(err)
	}
	if err := SaveTo(p, s); err != nil {
		t.Fatal(err)
	}
	if got, err := LoadFrom(p); err != nil || !got.CompositorDecorations {
		t.Fatalf("not saved: %+v %v", got.CompositorDecorations, err)
	}
}

func TestEnvFileOverrides(t *testing.T) {
	dir := t.TempDir()
	sp := filepath.Join(dir, "custom-settings.json")
	cp := filepath.Join(dir, "custom-config.json")
	t.Setenv("STASHD_SETTINGS_FILE", sp)
	t.Setenv("STASHD_CONFIG_FILE", cp)
	if got := Path(); got != sp {
		t.Fatalf("Path() = %q, want %q", got, sp)
	}
	if got := ServiceConfigPath(); got != cp {
		t.Fatalf("ServiceConfigPath() = %q, want %q", got, cp)
	}
}
