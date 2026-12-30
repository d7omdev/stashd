package source

import "testing"

func TestName(t *testing.T) {
	for _, c := range []struct{ class, title, want string }{
		{"org.mozilla.firefox", "Some page", "Firefox"},
		{"kitty", "", "Kitty"},
		{"", "مرحبا", "مرحبا"},
		{"", "", ""},
	} {
		if got := Name(c.class, c.title); got != c.want {
			t.Errorf("Name(%q, %q) = %q, want %q", c.class, c.title, got, c.want)
		}
	}
}
