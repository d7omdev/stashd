package privacy

import "testing"

func TestCheck(t *testing.T) {
	cases := []struct {
		name string
		in   Input
		want Reason
	}{
		{"plain text", Input{ClipboardState: "data", MimeTypes: []string{"text/plain;charset=utf-8", "UTF8_STRING"}, SourceApp: "Kitty"}, Allowed},
		{"wl-clipboard marks sensitive", Input{ClipboardState: "sensitive"}, Sensitive},
		{"KeePassXC hint", Input{ClipboardState: "data", MimeTypes: []string{"text/plain", "x-kde-passwordManagerHint"}}, Sensitive},
		{"hint case-insensitive", Input{MimeTypes: []string{"X-KDE-PasswordManagerHint"}}, Sensitive},
		{"Bitwarden excluded by app", Input{SourceApp: "Bitwarden", IgnoreApps: []string{"bitwarden", "1password"}}, ExcludedApp},
		{"1Password substring", Input{SourceApp: "1Password - Vault", IgnoreApps: []string{"1password"}}, ExcludedApp},
		{"empty ignore entry ignored", Input{SourceApp: "Kitty", IgnoreApps: []string{""}}, Allowed},
		{"paused wins", Input{Paused: true, ClipboardState: "data"}, Paused},
	}
	for _, c := range cases {
		if got := Check(c.in); got != c.want {
			t.Errorf("%s: got %q want %q", c.name, got, c.want)
		}
	}
}

func TestKeepSensitiveWhenUserTurnsFilterOff(t *testing.T) {
	in := Input{MimeTypes: []string{"text/plain", PasswordManagerHint}}
	if Check(in) != Sensitive {
		t.Fatal("password-manager copy must be skipped by default")
	}
	in.KeepSensitive = true
	if Check(in) != Allowed {
		t.Fatal("filter off should keep it")
	}
	in.Paused = true
	if Check(in) != Paused {
		t.Fatal("pause still wins")
	}
}
