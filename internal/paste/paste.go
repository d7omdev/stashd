// Package paste copies a clip back to the clipboard and optionally types Ctrl+V,
// using clipse-gui's commands and setting names (copy_tool_cmd,
// paste_simulation_cmd_wayland, paste_simulation_cmd_x11, paste_simulation_delay_ms).
package paste

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
	"unicode"
)

type Commands struct {
	CopyToolCmd               string `json:"copy_tool_cmd"`
	X11CopyToolCmd            string `json:"x11_copy_tool_cmd"`
	PasteSimulationCmdWayland string `json:"paste_simulation_cmd_wayland"`
	PasteSimulationCmdX11     string `json:"paste_simulation_cmd_x11"`
	PasteSimulationDelayMs    int    `json:"paste_simulation_delay_ms"`
}

// Defaults are clipse-gui's defaults.
func Defaults() Commands {
	return Commands{
		CopyToolCmd:               "wl-copy",
		X11CopyToolCmd:            "xclip -i -selection clipboard",
		PasteSimulationCmdWayland: "wtype -M ctrl -P v -p v -m ctrl",
		PasteSimulationCmdX11:     "xdotool key --clearmodifiers ctrl+v",
		PasteSimulationDelayMs:    150,
	}
}

func wayland() bool { return os.Getenv("WAYLAND_DISPLAY") != "" }

// Copy puts text (or an image file, when imagePath is set) on the clipboard.
func (c Commands) Copy(text, imagePath string) error {
	var args []string
	var stdin []byte
	if wayland() {
		args = strings.Fields(c.CopyToolCmd)
		if imagePath != "" {
			args = append(args, "--type", "image/png")
		}
	} else {
		args = strings.Fields(c.X11CopyToolCmd)
		if imagePath != "" {
			args = append(args, "-t", "image/png")
		}
	}
	if len(args) == 0 {
		return fmt.Errorf("no copy command configured")
	}
	if imagePath != "" {
		b, err := os.ReadFile(imagePath)
		if err != nil {
			return err
		}
		stdin = b
	} else {
		stdin = []byte(text)
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin = bytes.NewReader(stdin)
	// wl-copy/xclip fork a server that must outlive us; don't wait on its pipes.
	cmd.Stdout, cmd.Stderr = nil, nil
	return cmd.Run()
}

// SimulatePaste types Ctrl+V into the focused window after the configured delay.
func (c Commands) SimulatePaste() error {
	time.Sleep(time.Duration(c.PasteSimulationDelayMs) * time.Millisecond)
	line := c.PasteSimulationCmdX11
	if wayland() {
		line = c.PasteSimulationCmdWayland
	}
	args := strings.Fields(line)
	if len(args) == 0 {
		return nil
	}
	return exec.Command(args[0], args[1:]...).Run()
}

// Transform applies a named change before pasting: plain, trim, upper, lower, title.
func Transform(op, s string) string {
	switch op {
	case "trim":
		return strings.TrimSpace(s)
	case "upper":
		return strings.ToUpper(s)
	case "lower":
		return strings.ToLower(s)
	case "title":
		prev := ' '
		return strings.Map(func(r rune) rune {
			defer func() { prev = r }()
			if unicode.IsSpace(prev) || prev == '-' || prev == '_' {
				return unicode.ToTitle(r)
			}
			return unicode.ToLower(r)
		}, s)
	}
	return s
}

// Combine joins several clips (oldest selection first) with sep.
func Combine(values []string, sep string) string { return strings.Join(values, sep) }
