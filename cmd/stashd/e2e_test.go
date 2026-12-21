package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"image"
	"image/color"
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

func newEnv(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "stashd")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	home := filepath.Join(dir, "home")
	os.MkdirAll(home, 0o700)
	e := []string{
		"HOME=" + home, "XDG_CONFIG_HOME=" + filepath.Join(home, ".config"), "XDG_DATA_HOME=" + filepath.Join(home, ".local/share"),
		"XDG_RUNTIME_DIR=" + dir, "PATH=" + filepath.Join(dir, "fakebin") + ":" + os.Getenv("PATH"),
	}
	os.MkdirAll(filepath.Join(dir, "fakebin"), 0o700)
	return &env{t: t, bin: bin, env: e, dir: dir}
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
