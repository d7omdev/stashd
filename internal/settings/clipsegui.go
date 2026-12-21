package settings

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ClipseGUIPath is clipse-gui's settings file.
func ClipseGUIPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "clipse-gui", "settings.ini")
}

// ImportClipseGUI reads clipse-gui's settings.ini on top of s and reports
// which keys it took. Unknown or malformed values are skipped, never guessed.
func ImportClipseGUI(path string, s *Settings) ([]string, error) {
	ini, err := readINI(path)
	if err != nil {
		return nil, err
	}
	var took []string
	boolKey := func(sec, key string, dst *bool) {
		if v, ok := ini[sec][key]; ok {
			if b, ok := parseBool(v); ok {
				*dst = b
				took = append(took, key)
			}
		}
	}
	intKey := func(sec, key string, dst *int) {
		if v, ok := ini[sec][key]; ok {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				*dst = n
				took = append(took, key)
			}
		}
	}
	strKey := func(sec, key string, dst *string) {
		if v, ok := ini[sec][key]; ok && strings.TrimSpace(v) != "" {
			*dst = strings.TrimSpace(v)
			took = append(took, key)
		}
	}

	boolKey("General", "enter_to_paste", &s.EnterToPaste)
	boolKey("General", "compact_mode", &s.CompactMode)
	boolKey("General", "protect_pinned_items", &s.ProtectPinnedItems)
	boolKey("General", "hover_to_select", &s.HoverToSelect)
	boolKey("General", "minimize_to_tray", &s.MinimizeToTray)
	intKey("General", "tray_items_count", &s.TrayItemsCount)
	boolKey("General", "tray_paste_on_select", &s.TrayPasteOnSelect)
	boolKey("General", "open_links_with_browser", &s.OpenLinksWithBrowser)
	boolKey("General", "clear_search_on_escape", &s.ClearSearchOnEscape)
	intKey("General", "paste_simulation_delay_ms", &s.PasteSimulationDelayMs)

	// clipse-gui's selection colour is what Stashd calls the accent (its
	// "accent_color" was a yellow highlight, not the selection).
	strKey("Style", "selection_color", &s.AccentColor)
	if v, ok := ini["Style"]["theme"]; ok {
		switch t := strings.ToLower(strings.TrimSpace(v)); {
		case strings.Contains(t, "light"):
			s.Theme, took = "light", append(took, "theme")
		case strings.Contains(t, "dark"):
			s.Theme, took = "dark", append(took, "theme")
		}
	}

	strKey("Commands", "copy_tool_cmd", &s.CopyToolCmd)
	strKey("Commands", "x11_copy_tool_cmd", &s.X11CopyToolCmd)
	strKey("Commands", "paste_simulation_cmd_wayland", &s.PasteSimulationCmdWayland)
	strKey("Commands", "paste_simulation_cmd_x11", &s.PasteSimulationCmdX11)

	s.Normalize()
	return took, nil
}

func parseBool(v string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "yes", "true", "on":
		return true, true
	case "0", "no", "false", "off":
		return false, true
	}
	return false, false
}

// readINI parses Python configparser files well enough for clipse-gui:
// [sections], key = value or key: value, # and ; comments.
func readINI(path string) (map[string]map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]map[string]string{}
	sec := ""
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || line[0] == '#' || line[0] == ';' {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			sec = strings.TrimSpace(line[1 : len(line)-1])
			if out[sec] == nil {
				out[sec] = map[string]string{}
			}
			continue
		}
		i := strings.IndexAny(line, "=:")
		if i < 0 || sec == "" {
			continue
		}
		out[sec][strings.ToLower(strings.TrimSpace(line[:i]))] = strings.TrimSpace(line[i+1:])
	}
	return out, sc.Err()
}
