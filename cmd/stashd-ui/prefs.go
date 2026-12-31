package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/d7omdev/stashd/internal/settings"
	"github.com/d7omdev/stashd/internal/state"
)

// version is set with -ldflags at release time.
var version = "0.3.0-dev"

// publishSettings sends everything the Settings page shows to QML as one JSON string.
func (a *app) publishSettings() {
	svc, err := settings.LoadService(settings.ServiceConfigPath())
	if err != nil {
		fmt.Fprintln(os.Stderr, "stashd-ui: service config:", err)
	}
	if svc.ExcludedApps == nil {
		svc.ExcludedApps = []string{}
	}
	st, _ := state.Load()
	b, _ := json.Marshal(map[string]any{
		"settings": a.prefs,
		"service": map[string]any{
			"maxHistory": svc.MaxHistory, "keepDays": svc.KeepDays,
			"excludedApps": svc.ExcludedApps, "allowDuplicates": svc.AllowDuplicates,
		},
		"paused":  st.Paused,
		"accents": settings.Accents,
		"version": version,
	})
	a.setProp("appSettingsJson", string(b))
}

func (a *app) setSetting(key, value string) error {
	next := a.prefs
	if err := next.Set(key, json.RawMessage(value)); err != nil {
		fmt.Fprintln(os.Stderr, "stashd-ui:", err)
		a.publishSettings() // snap the page back to the saved value
		return err
	}
	if err := settings.Save(next); err != nil {
		fmt.Fprintln(os.Stderr, "stashd-ui: save settings:", err)
		a.publishSettings()
		return err
	}
	a.prefs = next
	a.cmds = next.PasteCommands()
	a.setProp("appTheme", next.Theme)
	a.setProp("appAccent", next.AccentColor)
	a.setUIPrefs(next)
	if key == "start_on_login" {
		if err := setAutostart(next.StartOnLogin); err != nil {
			fmt.Fprintln(os.Stderr, "stashd-ui: autostart:", err)
		}
	}
	a.publishSettings()
	return nil
}

func (a *app) setService(value string) {
	var v struct {
		MaxHistory      int      `json:"maxHistory"`
		KeepDays        int      `json:"keepDays"`
		ExcludedApps    []string `json:"excludedApps"`
		AllowDuplicates bool     `json:"allowDuplicates"`
	}
	if err := json.Unmarshal([]byte(value), &v); err == nil {
		err = settings.SaveService(settings.ServiceConfigPath(), settings.ServiceConfig{
			MaxHistory: v.MaxHistory, KeepDays: v.KeepDays, ExcludedApps: v.ExcludedApps, AllowDuplicates: v.AllowDuplicates,
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, "stashd-ui: save service config:", err)
		}
	}
	a.publishSettings()
}

// setAutostart writes or removes ~/.config/autostart/stashd.desktop.
func setAutostart(on bool) error {
	base, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	p := filepath.Join(base, "autostart", "stashd.desktop")
	if !on {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	return os.WriteFile(p, []byte("[Desktop Entry]\nType=Application\nName=Stashd\nComment=Clipboard history\nExec=stashd-ui --resident\nIcon=stashd\nX-GNOME-Autostart-enabled=true\nNoDisplay=true\n"), 0o644)
}

// setUIPrefs publishes the settings the QML reads directly, as typed properties.
func (a *app) setUIPrefs(p settings.Settings) {
	a.setProp("appHoverSelect", p.HoverToSelect)
	a.setProp("appCompact", p.CompactMode)
	colors, _ := json.Marshal(p.Colors)
	a.setProp("appColorsJson", string(colors))
	a.setProp("appCompositorDecorations", p.CompositorDecorations)
	a.setProp("appProtectPinned", p.ProtectPinnedItems)
	a.setProp("appOpenLinks", p.OpenLinksWithBrowser)
	a.setProp("appOpenOnSpace", p.OpenOnSpace)
	a.setProp("appEnterToPaste", p.EnterToPaste)
	a.setProp("appClearSearchOnEsc", p.ClearSearchOnEscape)
}
