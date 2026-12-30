// Command stashd is the Stashd clipboard service and CLI.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/d7omdev/stashd/internal/clipse/config"
	"github.com/d7omdev/stashd/internal/clipse/handlers"
	"github.com/d7omdev/stashd/internal/clipse/utils"
	"github.com/d7omdev/stashd/internal/importer"
	"github.com/d7omdev/stashd/internal/ipc"
	"github.com/d7omdev/stashd/internal/privacy"
	"github.com/d7omdev/stashd/internal/settings"
	"github.com/d7omdev/stashd/internal/source"
	"github.com/d7omdev/stashd/internal/state"
	"github.com/d7omdev/stashd/internal/store"
	"github.com/d7omdev/stashd/internal/tray"
)

var version = "0.2.0-dev"

const usage = `stashd - clipboard history service

Usage:
  stashd daemon            run the clipboard service (systemd user unit)
  stashd list [-n N] [--json]
  stashd pin <recorded>    toggle pin
  stashd delete <recorded>
  stashd clear [all|images|text|unpinned]
  stashd pause | resume    stop/start recording history
  stashd import-clipse [--from PATH]
  stashd popup [--time]    show the popup at the cursor (bind this to a key)
  stashd show | toggle | hide   main window
  stashd settings          open the window on Settings
  stashd quit-ui           stop the resident window process
  stashd set KEY VALUE     change a setting, e.g. stashd set accent_color '"#4ade80"' 
  stashd version
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	var err error
	switch cmd {
	case "daemon":
		err = runDaemon()
	case "store": // invoked by wl-paste --watch with the clip on stdin
		err = runStore()
	case "list":
		err = runList(args)
	case "pin", "delete":
		if len(args) != 1 {
			err = errors.New(cmd + " needs a recorded timestamp")
			break
		}
		err = withStore(func(s *store.Store) error {
			if cmd == "pin" {
				_, e := s.TogglePin(args[0])
				return e
			}
			return s.Delete(args)
		})
		ipc.Notify(ipc.SocketPath())
	case "clear":
		t := "unpinned"
		if len(args) > 0 {
			t = args[0]
		}
		err = withStore(func(s *store.Store) error { return s.Clear(t) })
		ipc.Notify(ipc.SocketPath())
	case "pause", "resume":
		err = state.SetPaused(cmd == "pause")
	case "set":
		err = runSet(args)
	case "popup", "show", "toggle", "hide", "quit-ui", "settings":
		r := cmd
		if r == "quit-ui" {
			r = "quit"
		}
		err = runUI(r, args)
	case "import-clipse":
		err = runImport(args)
	case "version", "--version", "-v":
		fmt.Println("stashd", version)
	case "help", "--help", "-h":
		fmt.Print(usage)
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "stashd:", err)
		os.Exit(1)
	}
}

// setup loads clipse's config machinery from ~/.config/stashd and opens the store.
func setup() (*store.Store, error) {
	config.SetAppDir("stashd", "stashd.log")
	s, err := store.Open(store.DefaultPath())
	if err != nil {
		return nil, err
	}
	config.Backend = s // clipse's history API now writes to SQLite
	if err := config.Init(); err != nil {
		s.Close()
		return nil, err
	}
	utils.SetUpLogger(config.ClipseConfig.LogFilePath)
	s.Rules = rules(config.ClipseConfig)
	return s, nil
}

func rules(c config.Config) store.Rules {
	return store.Rules{AllowDuplicates: c.AllowDuplicates, MaxItems: c.MaxHistory, MaxAge: time.Duration(c.DeleteAfter) * time.Second}
}

// pruneNow applies the limits as they are on disk: Settings can change them while the daemon runs.
func pruneNow(s *store.Store) error {
	c, err := config.Read()
	if err != nil {
		return err
	}
	s.Rules = rules(c)
	return s.Prune()
}

func withStore(f func(*store.Store) error) error {
	s, err := setup()
	if err != nil {
		return err
	}
	defer s.Close()
	return f(s)
}

func runStore() error {
	s, err := setup()
	if err != nil {
		return err
	}
	defer s.Close()
	if config.ReadErr != nil {
		return skipClip(privacy.BadConfig)
	}
	st, err := state.Load()
	if err != nil {
		// Fail closed: an unreadable state file must not silently resume recording.
		utils.LogERROR("state: " + err.Error() + " (treating history as paused)")
		st.Paused = true
	}
	if st.Paused {
		return skipClip(privacy.Paused)
	}
	prefs, _ := settings.Load()
	in := privacy.Input{
		KeepSensitive:  !prefs.SkipPasswordManagers,
		ClipboardState: os.Getenv("CLIPBOARD_STATE"),
		IgnoreApps:     config.ClipseConfig.ExcludedApps,
	}
	if prefs.SkipPasswordManagers && in.ClipboardState != "sensitive" {
		in.MimeTypes = privacy.WaylandMimeTypes()
	}
	class, title := source.Window()
	in.Window = []string{class, title}
	if reason := privacy.Check(in); reason != privacy.Allowed {
		return skipClip(reason)
	}
	s.SourceApp = func() string { return source.Name(class, title) }
	s.ImageName = source.ImageName(class, title)
	handlers.StoreWLData() // clipse: reads stdin, detects text/PNG/JPEG, saves images, calls AddClipboardItem
	ipc.Notify(ipc.SocketPath())
	return nil
}

// skipClip logs why a clip is dropped and consumes stdin so wl-paste doesn't see a broken pipe.
func skipClip(reason privacy.Reason) error {
	utils.LogINFO("skipped clip: " + string(reason))
	_, _ = io.Copy(io.Discard, os.Stdin)
	return nil
}

func runList(args []string) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	n := fs.Int("n", 20, "number of clips")
	asJSON := fs.Bool("json", false, "JSON output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return withStore(func(s *store.Store) error {
		clips, err := s.List(*n)
		if err != nil {
			return err
		}
		if *asJSON {
			return json.NewEncoder(os.Stdout).Encode(clips)
		}
		for _, c := range clips {
			pin := " "
			if c.Pinned {
				pin = "*"
			}
			v := strings.ReplaceAll(c.Value, "\n", "⏎")
			if r := []rune(v); len(r) > 70 {
				v = string(r[:70]) + "…"
			}
			fmt.Printf("%s %-5s %-10s %s  [%s]\n", pin, c.Kind, c.SourceApp, v, c.Recorded)
		}
		return nil
	})
}

func runImport(args []string) error {
	fs := flag.NewFlagSet("import-clipse", flag.ContinueOnError)
	from := fs.String("from", "", "clipse clipboard_history.json (default: clipse's configured path)")
	guiFrom := fs.String("settings-from", settings.ClipseGUIPath(), "clipse-gui settings.ini to import (skipped if missing)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	path := *from
	if path == "" {
		p, err := importer.ClipseHistoryPath()
		if err != nil {
			return err
		}
		path = p
	}
	return withStore(func(s *store.Store) error {
		res, err := importer.Import(s, path, config.ClipseConfig.TempDirPath)
		if err != nil {
			return err
		}
		fmt.Printf("imported %d of %d clips (%d pinned, %d images, %d images missing) from %s\n",
			res.Imported, res.Found, res.Pinned, res.Images, res.MissingImages, path)
		if err := importGUISettings(*guiFrom); err != nil {
			fmt.Fprintln(os.Stderr, "clipse-gui settings:", err)
		}
		ipc.Notify(ipc.SocketPath())
		return nil
	})
}

func runDaemon() error {
	s, err := setup()
	if err != nil {
		return err
	}
	defer s.Close()
	if err := s.PurgeOldDeleted(); err != nil {
		utils.LogERROR("purge deleted clips: " + err.Error())
	}
	srv, err := ipc.Listen(ipc.SocketPath(), func(r ipc.Request) (any, error) {
		switch r.Op {
		case "ping":
			return map[string]string{"version": version}, nil
		case "list":
			clips, err := s.List(r.Limit)
			return map[string]any{"clips": clips}, err
		case "pin":
			pinned, err := s.TogglePin(r.Recorded)
			return map[string]bool{"pinned": !pinned}, err
		case "delete":
			return nil, s.Delete([]string{r.Recorded})
		case "clear":
			return nil, s.Clear(r.Type)
		}
		return nil, fmt.Errorf("unknown op %q", r.Op)
	})
	if err != nil {
		return err
	}
	defer srv.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if prefs, _ := settings.Load(); prefs.MinimizeToTray && os.Getenv("STASHD_NO_TRAY") == "" && os.Getenv("DBUS_SESSION_BUS_ADDRESS") != "" {
		t := startTray(s, stop)
		defer t.Stop()
		go watchChanges(ctx, t.Refresh)
	}

	switch {
	case os.Getenv("WAYLAND_DISPLAY") != "":
		if err := startWaylandWatchers(ctx); err != nil {
			return err
		}
	case os.Getenv("DISPLAY") != "":
		self, err := os.Executable()
		if err != nil {
			return err
		}
		go handlers.RunX11Listener(privacy.PasswordManagerHint, func(data []byte, sensitive bool) {
			storeX11(ctx, self, data, sensitive)
		})
	default:
		return errors.New("no WAYLAND_DISPLAY or DISPLAY; is the graphical session running?")
	}

	t := time.NewTicker(time.Minute)
	defer t.Stop()
	broken := false
	for {
		_, err := config.Read()
		if err != nil && !broken {
			notifyBadConfig(err)
		}
		broken = err != nil
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
			if err := pruneNow(s); err != nil {
				utils.LogERROR("prune: " + err.Error())
			}
		}
	}
}

// notifyBadConfig tells the user why copies stopped being saved.
func notifyBadConfig(err error) {
	msg := "Fix config.json to start again. " + err.Error()
	if err := exec.Command("notify-send", "--app-name=Stashd", "--icon=stashd", "Stashd stopped saving copies", msg).Run(); err != nil {
		utils.LogERROR("notify-send: " + err.Error())
	}
}

// storeX11 passes one copy to `stashd store`, as wl-paste --watch does on Wayland,
// so pause, the password-manager hint and the ignore list are applied in one place.
func storeX11(ctx context.Context, self string, data []byte, sensitive bool) {
	cmd := exec.CommandContext(ctx, self, "store")
	cmd.Env = append(os.Environ(), "CLIPBOARD_STATE=data")
	if sensitive {
		cmd.Env = append(cmd.Env, "CLIPBOARD_STATE=sensitive")
	}
	cmd.Stdin = bytes.NewReader(data)
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil && ctx.Err() == nil {
		utils.LogERROR("store: " + err.Error())
	}
}

// startWaylandWatchers runs one wl-paste --watch per type, like clipse's
// RunWaylandListener, but as children that die with the daemon.
func startWaylandWatchers(ctx context.Context) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	if _, err := exec.LookPath("wl-paste"); err != nil {
		return errors.New("wl-paste not found; install wl-clipboard")
	}
	for _, typ := range []string{"image/png", "text"} {
		go func(typ string) {
			// Pdeathsig fires when the spawning OS thread exits, so pin this goroutine to its thread.
			runtime.LockOSThread()
			for ctx.Err() == nil {
				cmd := exec.CommandContext(ctx, "wl-paste", "--type", typ, "--watch", self, "store")
				cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
				cmd.Stderr = os.Stderr
				if err := cmd.Run(); err != nil && ctx.Err() == nil {
					utils.LogERROR(fmt.Sprintf("wl-paste %s exited: %s; restarting", typ, err))
					time.Sleep(time.Second)
				}
			}
		}(typ)
	}
	return nil
}

// importGUISettings copies clipse-gui's settings.ini into settings.json once.
// An existing settings.json is never overwritten.
func importGUISettings(path string) error {
	if _, err := os.Stat(path); err != nil {
		return nil // no clipse-gui settings, nothing to do
	}
	if _, err := os.Stat(settings.Path()); err == nil {
		fmt.Println("clipse-gui settings: kept your existing", settings.Path())
		return nil
	}
	s := settings.Defaults()
	took, err := settings.ImportClipseGUI(path, &s)
	if err != nil {
		return err
	}
	if err := settings.Save(s); err != nil {
		return err
	}
	fmt.Printf("imported %d clipse-gui settings from %s\n", len(took), path)
	return nil
}

// runSet changes one setting: through the running window when there is one
// (so it updates live), otherwise straight in settings.json.
func runSet(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: stashd set KEY JSON-VALUE")
	}
	if reply, err := sendUI("set " + args[0] + " " + args[1]); err == nil {
		if strings.HasPrefix(reply, "error") {
			return fmt.Errorf("%s", strings.TrimPrefix(reply, "error: "))
		}
		fmt.Println(args[0], "=", reply)
		return nil
	}
	s, err := settings.Load()
	if err != nil {
		return err
	}
	if err := s.Set(args[0], json.RawMessage(args[1])); err != nil {
		return err
	}
	return settings.Save(s)
}

// startTray shows the tray icon with the quick-paste menu.
func startTray(s *store.Store, quit func()) *tray.Tray {
	prefs, _ := settings.Load()
	return tray.Start(tray.Actions{
		Clips: s.List,
		Count: func() int { p, _ := settings.Load(); return p.TrayItemsCount },
		PasteClip: func(c store.Clip) {
			p, _ := settings.Load()
			cmds := p.PasteCommands()
			img := ""
			if c.FilePath != "" && c.FilePath != "null" {
				img = c.FilePath
			}
			if err := cmds.Copy(c.Value, img); err != nil {
				utils.LogERROR("tray copy: " + err.Error())
				return
			}
			if p.TrayPasteOnSelect {
				// The menu closes first, so focus is back on the app by the time this types.
				if err := cmds.SimulatePaste(); err != nil {
					utils.LogERROR("tray paste: " + err.Error())
				}
			}
		},
		OpenWindow:   func() { _ = runUI("show", nil) },
		OpenSettings: func() { _ = runUI("settings", nil) },
		Paused:       func() bool { st, _ := state.Load(); return st.Paused },
		SetPaused:    func(p bool) { _ = state.SetPaused(p) },
		Quit: func() {
			_ = runUI("quit", nil)
			quit()
		},
	}, tray.ParseHex(prefs.AccentColor))
}

// watchChanges calls fn whenever the clip list changes (same feed the window uses).
func watchChanges(ctx context.Context, fn func()) {
	for ctx.Err() == nil {
		c, err := net.Dial("unix", ipc.SocketPath())
		if err != nil {
			time.Sleep(time.Second)
			continue
		}
		stop := context.AfterFunc(ctx, func() { c.Close() })
		fmt.Fprintln(c, `{"op":"subscribe"}`)
		sc := bufio.NewScanner(c)
		for sc.Scan() {
			var ev ipc.Event
			if json.Unmarshal(sc.Bytes(), &ev) == nil && ev.Event == "changed" {
				fn()
			}
		}
		stop()
		c.Close()
	}
}
