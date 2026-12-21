// Package ipc is the local socket between the daemon, capture processes and the UI.
// Protocol: one JSON object per line. Requests carry "op"; replies are JSON lines.
package ipc

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Request struct {
	Op       string `json:"op"` // list | subscribe | notify | pin | delete | clear | ping
	Limit    int    `json:"limit,omitempty"`
	Recorded string `json:"recorded,omitempty"`
	Type     string `json:"type,omitempty"`
}

type Event struct {
	Event string `json:"event"` // "changed"
}

// SocketPath is $XDG_RUNTIME_DIR/stashd.sock (or /tmp/stashd-$UID.sock).
func SocketPath() string {
	if p := os.Getenv("STASHD_SOCKET"); p != "" {
		return p
	}
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return filepath.Join(d, "stashd.sock")
	}
	return filepath.Join(os.TempDir(), "stashd-"+strconv.Itoa(os.Getuid())+".sock")
}

// UISocketPath is where `stashd popup` / `stashd show` reach the resident stashd-ui.
func UISocketPath() string {
	return strings.TrimSuffix(SocketPath(), ".sock") + "-ui.sock"
}

// Handler answers one request; it returns the reply to send (nil for none).
type Handler func(Request) (any, error)

// Server accepts connections and fans out change events to subscribers.
type Server struct {
	ln     net.Listener
	handle Handler
	mu     sync.Mutex
	subs   map[chan struct{}]struct{}
}

func Listen(path string, h Handler) (*Server, error) {
	if c, err := net.DialTimeout("unix", path, 200*time.Millisecond); err == nil {
		c.Close()
		return nil, errors.New("another stashd daemon is already running on " + path)
	}
	_ = os.Remove(path)
	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	_ = os.Chmod(path, 0o600)
	s := &Server{ln: ln, handle: h, subs: map[chan struct{}]struct{}{}}
	go s.loop()
	return s, nil
}

func (s *Server) Close() error { return s.ln.Close() }

// Broadcast tells every subscriber that the history changed.
func (s *Server) Broadcast() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for ch := range s.subs {
		select {
		case ch <- struct{}{}:
		default: // subscriber already has a pending event
		}
	}
}

func (s *Server) loop() {
	for {
		c, err := s.ln.Accept()
		if err != nil {
			return
		}
		go s.serve(c)
	}
}

func (s *Server) serve(c net.Conn) {
	defer c.Close()
	sc := bufio.NewScanner(c)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	enc := json.NewEncoder(c)
	for sc.Scan() {
		var req Request
		if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
			_ = enc.Encode(map[string]string{"error": "bad request"})
			continue
		}
		switch req.Op {
		case "subscribe":
			s.subscribe(c, enc)
			return
		case "notify":
			s.Broadcast()
			_ = enc.Encode(map[string]bool{"ok": true})
			continue
		}
		reply, err := s.handle(req)
		if err != nil {
			_ = enc.Encode(map[string]string{"error": err.Error()})
			continue
		}
		if reply == nil {
			reply = map[string]bool{"ok": true}
		}
		if req.Op == "pin" || req.Op == "delete" || req.Op == "clear" {
			s.Broadcast()
		}
		_ = enc.Encode(reply)
	}
}

func (s *Server) subscribe(c net.Conn, enc *json.Encoder) {
	ch := make(chan struct{}, 1)
	s.mu.Lock()
	s.subs[ch] = struct{}{}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.subs, ch)
		s.mu.Unlock()
	}()
	if enc.Encode(Event{Event: "subscribed"}) != nil {
		return
	}
	// Clients never send after subscribing, so a read returning means they hung up.
	gone := make(chan struct{})
	go func() {
		_, _ = io.Copy(io.Discard, c)
		close(gone)
	}()
	for {
		select {
		case <-gone:
			return
		case <-ch:
			_ = c.SetWriteDeadline(time.Now().Add(2 * time.Second))
			if enc.Encode(Event{Event: "changed"}) != nil {
				return
			}
		}
	}
}

// Call sends one request and decodes one reply into out (may be nil).
func Call(path string, req Request, out any) error {
	c, err := net.DialTimeout("unix", path, 500*time.Millisecond)
	if err != nil {
		return err
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(5 * time.Second))
	if err := json.NewEncoder(c).Encode(req); err != nil {
		return err
	}
	var raw json.RawMessage
	if err := json.NewDecoder(c).Decode(&raw); err != nil {
		return err
	}
	var e struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(raw, &e) == nil && e.Error != "" {
		return errors.New(e.Error)
	}
	if out != nil {
		return json.Unmarshal(raw, out)
	}
	return nil
}

// Notify tells a running daemon that history changed. A missing daemon is not an error.
func Notify(path string) {
	_ = Call(path, Request{Op: "notify"}, nil)
}
