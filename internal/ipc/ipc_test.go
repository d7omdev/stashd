package ipc

import (
	"bufio"
	"encoding/json"
	"net"
	"path/filepath"
	"testing"
	"time"
)

func TestListAndSubscribeNotify(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "s.sock")
	srv, err := Listen(sock, func(r Request) (any, error) {
		return map[string]any{"op": r.Op, "limit": r.Limit}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()

	var out struct {
		Op    string `json:"op"`
		Limit int    `json:"limit"`
	}
	if err := Call(sock, Request{Op: "list", Limit: 5}, &out); err != nil || out.Op != "list" || out.Limit != 5 {
		t.Fatalf("call: %+v %v", out, err)
	}

	c, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	json.NewEncoder(c).Encode(Request{Op: "subscribe"})
	r := bufio.NewScanner(c)
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	if !r.Scan() || !json.Valid(r.Bytes()) {
		t.Fatal("no subscribed ack")
	}
	start := time.Now()
	Notify(sock)
	if !r.Scan() {
		t.Fatal("no change event")
	}
	var ev Event
	json.Unmarshal(r.Bytes(), &ev)
	if ev.Event != "changed" {
		t.Fatalf("event %+v", ev)
	}
	if d := time.Since(start); d > 100*time.Millisecond {
		t.Fatalf("event took %s", d)
	}
}

func TestSecondDaemonRefused(t *testing.T) {
	sock := filepath.Join(t.TempDir(), "s.sock")
	srv, err := Listen(sock, func(Request) (any, error) { return nil, nil })
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	if _, err := Listen(sock, func(Request) (any, error) { return nil, nil }); err == nil {
		t.Fatal("second listener should fail")
	}
}

func TestUISocketPath(t *testing.T) {
	t.Setenv("STASHD_SOCKET", "/run/stashd.sock")
	if got := UISocketPath(); got != "/run/stashd-ui.sock" {
		t.Errorf("got %s", got)
	}
}
