package paste

import "testing"

func TestCopyNeedsCommand(t *testing.T) {
	t.Setenv("WAYLAND_DISPLAY", "")
	if err := (Commands{}).Copy("x", ""); err == nil {
		t.Error("expected error for empty copy command")
	}
}
