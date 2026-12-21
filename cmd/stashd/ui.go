package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/d7omdev/stashd/internal/ipc"
)

// uiSocketPath must match stashd-ui's UISocketPath.
func uiSocketPath() string {
	return strings.TrimSuffix(ipc.SocketPath(), ".sock") + "-ui.sock"
}

// runUI sends popup|show|toggle|hide|quit to the resident window, starting it if needed.
// Bind this in your compositor, e.g. Hyprland: bind = SUPER, V, exec, stashd popup
func runUI(req string, args []string) error {
	timing := len(args) > 0 && args[0] == "--time"
	start := time.Now()
	reply, err := sendUI(req)
	if err != nil {
		if req == "hide" || req == "quit" {
			return nil // nothing running, nothing to hide
		}
		if err := startUI(); err != nil {
			return err
		}
		reply, err = sendUI(req)
		if err != nil {
			return err
		}
	}
	if timing {
		fmt.Printf("%s: %s in %d ms\n", req, reply, time.Since(start).Milliseconds())
	}
	if strings.HasPrefix(reply, "error") {
		return errors.New(reply)
	}
	return nil
}

func sendUI(req string) (string, error) {
	c, err := net.DialTimeout("unix", uiSocketPath(), 300*time.Millisecond)
	if err != nil {
		return "", err
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := fmt.Fprintln(c, req); err != nil {
		return "", err
	}
	line, err := bufio.NewReader(c).ReadString('\n')
	return strings.TrimSpace(line), err
}

// startUI launches `stashd-ui --resident` detached and waits for its socket.
func startUI() error {
	bin := "stashd-ui"
	if self, err := os.Executable(); err == nil {
		if p := filepath.Join(filepath.Dir(self), "stashd-ui"); fileExists(p) {
			bin = p
		}
	}
	cmd := exec.Command(bin, "--resident")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start stashd-ui: %w", err)
	}
	_ = cmd.Process.Release()
	for i := 0; i < 100; i++ {
		if c, err := net.Dial("unix", uiSocketPath()); err == nil {
			c.Close()
			return nil
		}
		time.Sleep(30 * time.Millisecond)
	}
	return errors.New("stashd-ui did not start (check `stashd-ui --resident` output)")
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}
