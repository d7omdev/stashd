// Package privacy decides whether a clipboard change must not be stored.
package privacy

import (
	"os/exec"
	"strings"
)

// PasswordManagerHint is the MIME type password managers (KeePassXC, Bitwarden,
// 1Password, KDE apps) offer alongside a secret to ask clipboard managers to skip it.
const PasswordManagerHint = "x-kde-passwordManagerHint"

// Reason explains why a clip was skipped; empty means it may be stored.
type Reason string

const (
	Allowed     Reason = ""
	Sensitive   Reason = "sensitive (password manager)"
	Paused      Reason = "history paused"
	ExcludedApp Reason = "excluded app"
)

// Input is everything the filter looks at for one clipboard change.
type Input struct {
	ClipboardState string   // $CLIPBOARD_STATE set by wl-paste --watch ("data", "sensitive", "clear", "nil")
	MimeTypes      []string // offered MIME types
	SourceApp      string   // focused app class or window title
	Paused         bool
	IgnoreApps     []string // case-insensitive substrings
	KeepSensitive  bool     // user turned off "skip password-manager copies"
}

// Check returns why the change must be skipped, or Allowed.
func Check(in Input) Reason {
	if in.Paused {
		return Paused
	}
	if !in.KeepSensitive {
		if in.ClipboardState == "sensitive" {
			return Sensitive
		}
		for _, m := range in.MimeTypes {
			if strings.EqualFold(strings.TrimSpace(m), PasswordManagerHint) {
				return Sensitive
			}
		}
	}
	if app := strings.ToLower(strings.TrimSpace(in.SourceApp)); app != "" {
		for _, ig := range in.IgnoreApps {
			if ig = strings.ToLower(strings.TrimSpace(ig)); ig != "" && strings.Contains(app, ig) {
				return ExcludedApp
			}
		}
	}
	return Allowed
}

// WaylandMimeTypes lists the types currently offered on the Wayland clipboard.
func WaylandMimeTypes() []string {
	out, err := exec.Command("wl-paste", "--list-types").Output()
	if err != nil {
		return nil
	}
	return strings.Fields(string(out))
}
