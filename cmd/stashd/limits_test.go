package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/d7omdev/stashd/internal/clipse/config"
)

// The daemon must follow limits changed in Settings, and must not delete
// anything because config.json can't be read.
func TestPruneFollowsConfigOnDisk(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("STASHD_DB", filepath.Join(dir, "s.db"))
	t.Setenv("STASHD_CONFIG_FILE", "")
	path := filepath.Join(dir, "stashd", "config.json")
	write := func(s string) {
		t.Helper()
		os.MkdirAll(filepath.Dir(path), 0o700)
		if err := os.WriteFile(path, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"maxHistory": 5}`)
	daemon, err := setup()
	if err != nil {
		t.Fatal(err)
	}
	defer daemon.Close()

	write(`{"maxHistory": 20}`)
	capture, err := setup()
	if err != nil {
		t.Fatal(err)
	}
	defer capture.Close()
	for i := range 20 {
		capture.Add(config.ClipboardItem{Value: fmt.Sprint(i), Recorded: fmt.Sprint(i)})
	}
	count := func() int { c, _ := daemon.List(0); return len(c) }

	if err := pruneNow(daemon); err != nil || count() != 20 {
		t.Fatalf("raised limit: %d clips left, err %v", count(), err)
	}
	write(`{"maxHistory": 3,}`)
	if err := pruneNow(daemon); err == nil || count() != 20 {
		t.Fatalf("broken config: %d clips left, err %v", count(), err)
	}
	write(`{"maxHistory": 3}`)
	if err := pruneNow(daemon); err != nil || count() != 3 {
		t.Fatalf("lowered limit: %d clips left, err %v", count(), err)
	}
}
