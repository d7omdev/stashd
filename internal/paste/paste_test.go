package paste

import "testing"

func TestTransform(t *testing.T) {
	cases := []struct{ op, in, want string }{
		{"trim", "  hi there \n", "hi there"},
		{"upper", "stashd", "STASHD"},
		{"lower", "StAsHd", "stashd"},
		{"title", "hello big-world foo_bar", "Hello Big-World Foo_Bar"},
		{"plain", "keep", "keep"},
		{"upper", "مرحبا", "مرحبا"},
	}
	for _, c := range cases {
		if got := Transform(c.op, c.in); got != c.want {
			t.Errorf("%s(%q)=%q want %q", c.op, c.in, got, c.want)
		}
	}
	if Combine([]string{"a", "b"}, "\n") != "a\nb" {
		t.Error("combine")
	}
	if d := Defaults(); d.PasteSimulationCmdWayland != "wtype -M ctrl -P v -p v -m ctrl" || d.PasteSimulationDelayMs != 150 {
		t.Errorf("defaults drifted from clipse-gui: %+v", d)
	}
}
