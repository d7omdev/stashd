package main

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestDaemonX11Privacy runs the daemon on a virtual X display and copies as a
// normal app, while paused, as a password manager and from an ignored app.
func TestDaemonX11Privacy(t *testing.T) {
	for _, tool := range []string{"Xvfb", "cc"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " not installed")
		}
	}
	e := newEnv(t)
	owner := filepath.Join(e.dir, "owner")
	if out, err := exec.Command("cc", "-o", owner, "testdata/x11owner.c", "-lX11").CombinedOutput(); err != nil {
		t.Fatalf("cc: %v\n%s", err, out)
	}

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	x := exec.Command("Xvfb", "-displayfd", "3", "-noreset", "-screen", "0", "320x240x24", "-nolisten", "tcp")
	x.ExtraFiles = []*os.File{w}
	if err := x.Start(); err != nil {
		t.Fatal(err)
	}
	w.Close()
	defer func() { x.Process.Signal(syscall.SIGTERM); x.Wait() }()
	r.SetReadDeadline(time.Now().Add(20 * time.Second))
	num, err := bufio.NewReader(r).ReadString('\n')
	if err != nil {
		t.Fatalf("Xvfb: %v", err)
	}
	e.env = append(e.env, "DISPLAY=:"+strings.TrimSpace(num), "STASHD_NO_TRAY=1")

	window := filepath.Join(e.dir, "window")
	focus := func(name string) { os.WriteFile(window, []byte(name), 0o600) }
	focus("Editor")
	os.WriteFile(filepath.Join(e.dir, "fakebin", "xdotool"), []byte("#!/bin/sh\ncat '"+window+"'\n"), 0o755)

	d := exec.Command(e.bin, "daemon")
	d.Env = e.env
	if err := d.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { d.Process.Signal(syscall.SIGTERM); d.Wait() }()
	copyText := func(args ...string) {
		t.Helper()
		c := exec.Command(owner, args...)
		c.Env = e.env
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("owner: %v\n%s", err, out)
		}
	}
	for i := 0; len(e.list()) == 0; i++ { // until the daemon is listening
		if i == 15 {
			t.Fatal("the daemon never recorded a copy")
		}
		copyText("first")
	}
	e.run(nil, nil, "pause")
	copyText("while paused")
	e.run(nil, nil, "resume")
	copyText("password", "x-kde-passwordManagerHint")
	focus("KeePassXC")
	copyText("from an ignored app")
	focus("Editor")
	copyText("last")

	var got []string
	for _, c := range e.list() {
		got = append(got, c.Value)
	}
	if strings.Join(got, ",") != "last,first" {
		t.Fatalf("history is %q, want only last and first", got)
	}
}
