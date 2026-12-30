package source

import "testing"

func TestImageName(t *testing.T) {
	for _, c := range []struct{ class, title, want string }{
		{"zen", "Pull requests · stashd — Zen Browser", "Pull requests · stashd"},
		{"org.mozilla.firefox", "a - b - Mozilla Firefox", "a - b"},
		{"kitty", "~/Projects/stashd - nvim", "~/Projects/stashd - nvim"},
		{"zen", "Zen Browser", ""},
		{"kitty", "kitty", ""},
		{"kitty", "", ""},
		{"", "مرحبا", "مرحبا"},
	} {
		if got := ImageName(c.class, c.title); got != c.want {
			t.Errorf("ImageName(%q, %q) = %q, want %q", c.class, c.title, got, c.want)
		}
	}
}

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
