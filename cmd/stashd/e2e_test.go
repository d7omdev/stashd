package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// These tests run the real binary the way wl-paste --watch does, in an isolated HOME.

type env struct {
	t   *testing.T
	bin string
	env []string
	dir string
}

var testBin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "stashd-test")
	if err != nil {
		panic(err)
	}
	testBin = filepath.Join(dir, "stashd")
	if out, err := exec.Command("go", "build", "-o", testBin, ".").CombinedOutput(); err != nil {
		panic(string(out))
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func newEnv(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	home := filepath.Join(dir, "home")
	os.MkdirAll(home, 0o700)
	e := []string{
		"HOME=" + home, "XDG_CONFIG_HOME=" + filepath.Join(home, ".config"), "XDG_DATA_HOME=" + filepath.Join(home, ".local/share"),
		"XDG_RUNTIME_DIR=" + dir, "PATH=" + filepath.Join(dir, "fakebin") + ":" + os.Getenv("PATH"),
	}
	os.MkdirAll(filepath.Join(dir, "fakebin"), 0o700)
	return &env{t: t, bin: testBin, env: e, dir: dir}
}

func (e *env) run(stdin []byte, extra []string, args ...string) string {
	e.t.Helper()
	cmd := exec.Command(e.bin, args...)
	cmd.Env = append(append([]string{}, e.env...), extra...)
	cmd.Stdin = bytes.NewReader(stdin)
	out, err := cmd.CombinedOutput()
	if err != nil {
		e.t.Fatalf("stashd %v: %v\n%s", args, err, out)
	}
	return string(out)
}

type clip struct {
	Value, FilePath, Kind string
	Pinned                bool
}

func (e *env) list() []clip {
	var c []clip
	if err := json.Unmarshal([]byte(e.run(nil, nil, "list", "--json", "-n", "100")), &c); err != nil {
		e.t.Fatal(err)
	}
	return c
}

func TestStoreSkipsPasswordManagerCopies(t *testing.T) {
	e := newEnv(t)
	e.run([]byte("hunter2-secret"), []string{"CLIPBOARD_STATE=sensitive"}, "store")
	// Older wl-clipboard: no CLIPBOARD_STATE, but the hint MIME type is offered.
	os.WriteFile(filepath.Join(e.dir, "fakebin", "wl-paste"), []byte("#!/bin/sh\n[ \"$1\" = --list-types ] && printf 'text/plain\\nx-kde-passwordManagerHint\\n'\n"), 0o755)
	e.run([]byte("another-secret"), []string{"CLIPBOARD_STATE=data"}, "store")
	os.Remove(filepath.Join(e.dir, "fakebin", "wl-paste"))
	e.run([]byte("normal text"), []string{"CLIPBOARD_STATE=data"}, "store")
	got := e.list()
	if len(got) != 1 || got[0].Value != "normal text" {
		t.Fatalf("secrets leaked into history: %+v", got)
	}
}

func TestStoreTextAndImageThroughClipseHandler(t *testing.T) {
	e := newEnv(t)
	e.run([]byte("https://github.com/d7omdev/stashd"), nil, "store")
	var buf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 4, 4))
	img.Set(1, 1, color.RGBA{139, 92, 246, 255})
	png.Encode(&buf, img)
	e.run(buf.Bytes(), nil, "store")
	got := e.list()
	if len(got) != 2 || got[0].Kind != "image" || got[1].Kind != "url" {
		t.Fatalf("got %+v", got)
	}
	if _, err := os.Stat(got[0].FilePath); err != nil {
		t.Fatalf("image file missing: %v", err)
	}
}

func TestPauseAndResume(t *testing.T) {
	e := newEnv(t)
	e.run(nil, nil, "pause")
	e.run([]byte("while paused"), nil, "store")
	e.run(nil, nil, "resume")
	e.run([]byte("after resume"), nil, "store")
	if got := e.list(); len(got) != 1 || got[0].Value != "after resume" {
		t.Fatalf("got %+v", got)
	}
}

func TestImportClipseCLI(t *testing.T) {
	e := newEnv(t)
	cdir := filepath.Join(e.dir, "home", ".config", "clipse")
	os.MkdirAll(cdir, 0o700)
	os.WriteFile(filepath.Join(cdir, "clipboard_history.json"), []byte(`{"clipboardHistory":[
	 {"value":"b","recorded":"2026-12-02 10:00:00.2","filePath":"null","pinned":false},
	 {"value":"a","recorded":"2026-12-01 10:00:00.1","filePath":"null","pinned":true}]}`), 0o600)
	out := e.run(nil, nil, "import-clipse")
	if !strings.Contains(out, "imported 2 of 2 clips (1 pinned") {
		t.Fatalf("output: %s", out)
	}
	got := e.list()
	if len(got) != 2 || got[0].Value != "b" || !got[1].Pinned {
		t.Fatalf("got %+v", got)
	}
}

// TestDaemonWaylandFlow fakes wl-paste --watch: it runs the command once with a clip
// on stdin. A UI subscriber must get a "changed" event and see the clip via the socket.
func TestDaemonWaylandFlow(t *testing.T) {
	e := newEnv(t)
	fake := `#!/bin/sh
[ "$1" = --list-types ] && exit 0
# called as: wl-paste --type TYPE --watch BIN store
if [ "$2" = text ]; then sleep 0.5; printf 'from daemon' | CLIPBOARD_STATE=data "$4" "$5"; fi
sleep 30
`
	os.WriteFile(filepath.Join(e.dir, "fakebin", "wl-paste"), []byte(fake), 0o755)
	d := exec.Command(e.bin, "daemon")
	d.Env = append(append([]string{}, e.env...), "WAYLAND_DISPLAY=wayland-test")
	if err := d.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { d.Process.Signal(os.Interrupt); d.Wait() }()

	sock := filepath.Join(e.dir, "stashd.sock")
	var c net.Conn
	var err error
	for i := 0; i < 50; i++ {
		if c, err = net.Dial("unix", sock); err == nil {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("daemon socket: %v", err)
	}
	defer c.Close()
	c.Write([]byte(`{"op":"subscribe"}` + "\n"))
	sc := bufio.NewScanner(c)
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	sc.Scan() // subscribed
	if !sc.Scan() || !strings.Contains(sc.Text(), "changed") {
		t.Fatalf("no change event, got %q", sc.Text())
	}
	l, _ := net.Dial("unix", sock)
	defer l.Close()
	l.Write([]byte(`{"op":"list","limit":5}` + "\n"))
	var reply struct{ Clips []clip }
	json.NewDecoder(l).Decode(&reply)
	if len(reply.Clips) != 1 || reply.Clips[0].Value != "from daemon" {
		t.Fatalf("list via socket: %+v", reply)
	}
}

// Without a readable ignore list nothing may be recorded, but the history stays usable.
func TestBrokenConfigPausesRecordingAndKeepsHistory(t *testing.T) {
	e := newEnv(t)
	path := filepath.Join(e.dir, "home", ".config", "stashd", "config.json")
	e.run([]byte("before"), nil, "store")
	good, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(path, []byte(`{"maxHistory": 100,}`), 0o600)
	e.run([]byte("while broken"), nil, "store")
	if out := e.run(nil, nil, "list"); !strings.Contains(out, "before") || strings.Contains(out, "while broken") || !strings.Contains(out, "config.json") {
		t.Fatalf("list with a broken config:\n%s", out)
	}
	os.WriteFile(path, good, 0o600)
	e.run([]byte("after"), nil, "store")
	if got := e.list(); len(got) != 2 || got[0].Value != "after" || got[1].Value != "before" {
		t.Fatalf("after fixing it: %+v", got)
	}
}

func TestDaemonNotifiesAboutBrokenConfig(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.dir, "home", ".config", "stashd")
	os.MkdirAll(dir, 0o700)
	os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{`), 0o600)
	shown := filepath.Join(e.dir, "shown")
	os.WriteFile(filepath.Join(e.dir, "fakebin", "notify-send"), []byte("#!/bin/sh\necho \"$@\" > '"+shown+"'\n"), 0o755)
	os.WriteFile(filepath.Join(e.dir, "fakebin", "wl-paste"), []byte("#!/bin/sh\nexec sleep 30\n"), 0o755)
	d := exec.Command(e.bin, "daemon")
	d.Env = append(append([]string{}, e.env...), "WAYLAND_DISPLAY=wayland-test", "STASHD_NO_TRAY=1")
	if err := d.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { d.Process.Signal(os.Interrupt); d.Wait() }()
	for range 100 {
		if b, _ := os.ReadFile(shown); strings.Contains(string(b), "stopped saving copies") {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("no notification")
}

func TestFilterOffKeepsPasswordManagerCopies(t *testing.T) {
	e := newEnv(t)
	e.run(nil, nil, "set", "skip_password_managers", "false")
	e.run([]byte("kept on purpose"), []string{"CLIPBOARD_STATE=sensitive"}, "store")
	if got := e.list(); len(got) != 1 {
		t.Fatalf("got %+v", got)
	}
}

func TestIgnoreListMatchesFullWindowClass(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.dir, "home", ".config", "stashd")
	os.MkdirAll(dir, 0o700)
	os.WriteFile(filepath.Join(dir, "config.json"), []byte(`{"excludedApps": ["org.example.Vault"]}`), 0o600)
	os.WriteFile(filepath.Join(e.dir, "fakebin", "hyprctl"), []byte("#!/bin/sh\necho '{\"class\":\"org.example.Vault\",\"title\":\"x\"}'\n"), 0o755)
	e.run([]byte("secret"), []string{"HYPRLAND_INSTANCE_SIGNATURE=x"}, "store")
	if got := e.list(); len(got) != 0 {
		t.Fatalf("ignored app was recorded: %+v", got)
	}
}

func TestLogAndImagesArePrivate(t *testing.T) {
	e := newEnv(t)
	dir := filepath.Join(e.dir, "home", ".config", "stashd")
	os.MkdirAll(filepath.Join(dir, "tmp_files"), 0o755) // as created by older versions
	os.WriteFile(filepath.Join(dir, "stashd.log"), nil, 0o644)
	var buf bytes.Buffer
	png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 4)))
	e.run(buf.Bytes(), nil, "store")
	want := map[string]os.FileMode{filepath.Join(dir, "tmp_files"): 0o700, filepath.Join(dir, "stashd.log"): 0o600, e.list()[0].FilePath: 0o600}
	for p, mode := range want {
		if st, err := os.Stat(p); err != nil || st.Mode().Perm() != mode {
			t.Errorf("%s: %v %v, want %v", p, st, err, mode)
		}
	}
}

func TestStoreJPEGWithoutJFIFHeader(t *testing.T) {
	e := newEnv(t)
	var buf bytes.Buffer
	jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 4)), nil) // Go writes no JFIF marker
	e.run(buf.Bytes(), nil, "store")
	if got := e.list(); len(got) != 1 || got[0].Kind != "image" {
		t.Fatalf("got %+v", got)
	}
}

func TestImageIsNamedAfterItsWindow(t *testing.T) {
	e := newEnv(t)
	os.WriteFile(filepath.Join(e.dir, "fakebin", "hyprctl"), []byte("#!/bin/sh\necho '{\"class\":\"zen\",\"title\":\"Pull requests — Zen Browser\"}'\n"), 0o755)
	var buf bytes.Buffer
	png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 4)))
	e.run(buf.Bytes(), []string{"HYPRLAND_INSTANCE_SIGNATURE=x"}, "store")
	if got := e.list(); len(got) != 1 || got[0].Value != "Pull requests" || got[0].Kind != "image" {
		t.Fatalf("got %+v", got)
	}
}
