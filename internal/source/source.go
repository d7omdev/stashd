// Package source names the app that owns the focused window, for the "from Kitty" line.
package source

import (
	"encoding/json"
	"os"
	"os/exec"
	"strings"

	"github.com/d7omdev/stashd/internal/clipse/shell"
)

// Window returns the focused window's class and title, unshortened. Either may be
// empty: GNOME and KDE on Wayland don't tell, and wlrctl gives only the class.
func Window() (class, title string) {
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "" {
		if out, err := exec.Command("hyprctl", "activewindow", "-j").Output(); err == nil {
			var w struct {
				Class string `json:"class"`
				Title string `json:"title"`
			}
			if json.Unmarshal(out, &w) == nil {
				return w.Class, w.Title
			}
		}
	}
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		return shell.WLActiveWindowTitle(), ""
	}
	if os.Getenv("DISPLAY") != "" {
		return shell.X11ActiveWindowClass(), shell.X11ActiveWindowTitle()
	}
	return "", ""
}

// Name is the short app name shown on a clip: from the class where possible, else the title.
func Name(class, title string) string { return Pretty(firstNonEmpty(class, title)) }

// ImageName names an image after the window it was copied from, without the
// trailing app name ("Pull requests — Zen Browser"). "" when that says no more than the app.
func ImageName(class, title string) string {
	title = strings.Join(strings.Fields(title), " ")
	app := strings.ToLower(Name(class, ""))
	if app == "" || title == "" {
		return title
	}
	for _, sep := range []string{" — ", " – ", " - "} {
		if i := strings.LastIndex(title, sep); i > 0 && strings.Contains(strings.ToLower(title[i:]), app) {
			title = title[:i]
			break
		}
	}
	if strings.EqualFold(title, app) || strings.EqualFold(title, app+" browser") {
		return ""
	}
	return title
}

// Pretty turns "org.mozilla.firefox" / "kitty" into "Firefox" / "Kitty".
func Pretty(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.LastIndex(s, "."); i >= 0 && !strings.Contains(s, " ") {
		s = s[i+1:]
	}
	r := []rune(s)
	if len(r) == 0 {
		return ""
	}
	if len(r) > 40 {
		r = r[:40]
	}
	return strings.ToUpper(string(r[:1])) + string(r[1:])
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}
