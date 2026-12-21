package main

import (
	"os"
	"strings"
)

// preferWayland runs the UI natively on Wayland even when the session exports
// QT_QPA_PLATFORM=xcb (common on Hyprland for older Qt apps): the cursor popup
// needs layer-shell, which XWayland cannot provide. xcb stays as the fallback.
// STASHD_QT_PLATFORM forces a platform; STASHD_NO_LAYER_SHELL keeps the session's.
func preferWayland() {
	if p := os.Getenv("STASHD_QT_PLATFORM"); p != "" {
		os.Setenv("QT_QPA_PLATFORM", p)
		return
	}
	if os.Getenv("WAYLAND_DISPLAY") == "" || os.Getenv("STASHD_NO_LAYER_SHELL") != "" {
		return
	}
	if p := strings.ToLower(os.Getenv("QT_QPA_PLATFORM")); p == "" || strings.HasPrefix(p, "xcb") {
		os.Setenv("QT_QPA_PLATFORM", "wayland;xcb")
	}
}
