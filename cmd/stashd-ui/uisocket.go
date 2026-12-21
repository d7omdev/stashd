package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	qt "github.com/mappu/miqt/qt6"
	"github.com/mappu/miqt/qt6/mainthread"

	"github.com/d7omdev/stashd/internal/cursor"
	"github.com/d7omdev/stashd/internal/ipc"
	"github.com/d7omdev/stashd/internal/settings"
)

// serveUI answers one-line requests: popup | show | toggle | hide | settings | get | set | quit.
// popup/show/settings reply "shown" once the first frame is on screen.
func (a *app) serveUI() error {
	path := ipc.UISocketPath()
	if c, err := net.DialTimeout("unix", path, 200*time.Millisecond); err == nil {
		c.Close()
		return fmt.Errorf("stashd-ui is already running (%s)", path)
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	ln, err := net.Listen("unix", path)
	if err != nil {
		return err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		ln.Close()
		return err
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go a.handleUI(c)
		}
	}()
	return nil
}

func (a *app) addWaiter() chan string {
	w := make(chan string, 1)
	a.mu.Lock()
	a.waiters = append(a.waiters, w)
	a.mu.Unlock()
	return w
}

func (a *app) notifyShown() {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, w := range a.waiters {
		w <- "shown"
	}
	a.waiters = nil
}

func (a *app) currentPrefs() settings.Settings {
	return mainthread.Wait2(func() settings.Settings { return a.prefs })
}

func (a *app) handleUI(c net.Conn) {
	defer c.Close()
	_ = c.SetReadDeadline(time.Now().Add(5 * time.Second))
	line, err := bufio.NewReader(c).ReadString('\n')
	if err != nil && line == "" {
		return
	}
	req := strings.TrimSpace(line)
	if strings.HasPrefix(req, "set ") {
		a.uiSet(c, req)
		return
	}
	var wait chan string
	switch req {
	case "popup":
		p := cursor.Locate() // off the Qt thread: may run hyprctl
		wait = a.addWaiter()
		mainthread.Wait(func() { a.showPopup(p) })
	case "settings":
		wait = a.addWaiter()
		mainthread.Wait(func() {
			a.showWindow()
			a.window.QObject.SetProperty("settingsOpen", qt.NewQVariant8(true))
		})
	case "show", "toggle":
		if req == "toggle" && mainthread.Wait2(func() bool { return a.window.IsVisible() }) {
			mainthread.Wait(a.dismiss)
			break
		}
		wait = a.addWaiter()
		mainthread.Wait(a.showWindow)
	case "hide":
		mainthread.Wait(a.dismiss)
	case "get":
		b, _ := json.Marshal(a.currentPrefs())
		fmt.Fprintln(c, string(b))
		return
	case "quit":
		fmt.Fprintln(c, "bye")
		mainthread.Wait(func() { qt.QCoreApplication_Exit() })
		return
	default:
		fmt.Fprintln(c, "error: unknown request")
		return
	}
	if wait == nil {
		fmt.Fprintln(c, "ok")
		return
	}
	select {
	case r := <-wait:
		fmt.Fprintln(c, r)
	case <-time.After(3 * time.Second):
		fmt.Fprintln(c, "timeout")
	}
}

// uiSet handles "set <key> <json value>" and replies with the stored value.
func (a *app) uiSet(c net.Conn, req string) {
	parts := strings.SplitN(req, " ", 3)
	if len(parts) != 3 {
		fmt.Fprintln(c, "error: usage: set KEY JSON")
		return
	}
	var serr error
	mainthread.Wait(func() { serr = a.setSetting(parts[1], parts[2]) })
	if serr != nil {
		fmt.Fprintln(c, "error:", serr)
		return
	}
	m := map[string]json.RawMessage{}
	b, _ := json.Marshal(a.currentPrefs())
	_ = json.Unmarshal(b, &m)
	fmt.Fprintln(c, string(m[parts[1]]))
}

// watch subscribes to the daemon and reloads on every change.
func (a *app) watch() {
	for {
		c, err := net.Dial("unix", ipc.SocketPath())
		if err != nil {
			time.Sleep(2 * time.Second)
			continue
		}
		fmt.Fprintln(c, `{"op":"subscribe"}`)
		sc := bufio.NewScanner(c)
		for sc.Scan() {
			var ev ipc.Event
			if json.Unmarshal(sc.Bytes(), &ev) == nil && ev.Event == "changed" {
				mainthread.Wait(a.reload)
			}
		}
		c.Close()
		time.Sleep(time.Second)
	}
}
