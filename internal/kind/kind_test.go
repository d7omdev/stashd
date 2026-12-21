package kind

import "testing"

func TestDetect(t *testing.T) {
	cases := map[string]Kind{
		"https://github.com/d7omdev/clipse-gui/releases": URL,
		"open.spotify.com/playlist/1H56B9":               URL,
		"#8B5CF6":                                        Color,
		"rgb(12, 34, 56)":                                Color,
		"~/workspace/apps/clipse-gui/list_row.py":        Path,
		"/usr/bin/stashd":                                Path,
		"hyprctl dispatch exec '[float] clipse-gui'":     Code,
		"SELECT id FROM clips WHERE pinned = 1;":         Code,
		"func main() {\n\tfmt.Println(1)\n}":             Code,
		"Thanks for the quick reply, I can start Monday.": Text,
		"اتفقنا نتقابل بكرة الساعة ٨ عند المكتب":          Text,
		"":                                               Text,
	}
	for in, want := range cases {
		if got := Detect(in, false); got != want {
			t.Errorf("Detect(%q) = %s, want %s", in, got, want)
		}
	}
	if Detect("📷 1-2.png", true) != Image {
		t.Error("image flag")
	}
}
