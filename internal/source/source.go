// Package source names the app that owns the focused window, for the "from Kitty" line.
package source

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"

	"github.com/d7omdev/stashd/internal/clipse/shell"
)

// App returns a short app name (window class where possible, else title).
func App() string {
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "" {
		if out, err := exec.Command("hyprctl", "activewindow", "-j").Output(); err == nil {
			var w struct {
				Class string `json:"class"`
				Title string `json:"title"`
			}
			if json.Unmarshal(out, &w) == nil {
				return Pretty(firstNonEmpty(w.Class, w.Title))
			}
		}
	}
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		return Pretty(shell.WLActiveWindowTitle())
	}
	if os.Getenv("DISPLAY") != "" {
		return Pretty(shell.X11ActiveWindowTitle())
	}
	return ""
}

// Pretty turns "org.mozilla.firefox" / "kitty" into "Firefox" / "Kitty".
func Pretty(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.LastIndex(s, "."); i >= 0 && !strings.Contains(s, " ") {
		s = s[i+1:]
	}
	if s == "" {
		return ""
	}
	if len(s) > 40 {
		s = s[:40]
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}
