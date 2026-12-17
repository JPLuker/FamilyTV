// The Montessori computer app. Double-click it once and it installs itself for
// this user, starts in the background, starts again when the computer does,
// and opens the dashboard in the browser. No Docker, database or terminal
// needed. Settings and the family's data are kept in the user's own app-data
// folder; the program and FFmpeg live beside it.
//
//	Montessori               install or update, start in the background, open the browser
//	Montessori --background  run the server with no window (what start-up uses)
//	Montessori --foreground  run the server in this terminal (for testing)
package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/JPLuker/Montessori/backend/internal/server"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// version is set by scripts/build-desktop.sh.
var version = "dev"

// packaged is set by scripts/build-deb.sh when Montessori is installed by a
// package manager. The program then stays where the package put it, and the
// package adds the app menu entry.
var packaged = ""

type settings struct {
	MediaDir    string `json:"media_dir,omitempty"`
	Port        int    `json:"port,omitempty"`
	TLSPort     int    `json:"tls_port,omitempty"`
	NoAutostart bool   `json:"no_autostart,omitempty"`
	Version     string `json:"version,omitempty"` // of the copy that's running
}

// places are where Montessori keeps things on this computer.
type places struct {
	data     string // settings, the family's data, downloads, certificate, log
	app      string // the installed program and FFmpeg
	program  string // the installed program itself
	settings string
	token    string
	log      string
}

func main() {
	server.AdoptOldSettings()
	mode := ""
	if len(os.Args) > 1 {
		mode = os.Args[1]
	}
	var err error
	switch mode {
	case "--background":
		err = serve(false)
	case "--foreground":
		err = serve(true)
	case "--version":
		fmt.Println("Montessori", version)
	default:
		// No arguments, or something a file manager added.
		err = launch()
	}
	if err != nil {
		showError(err.Error())
		os.Exit(1)
	}
}

func locate() (places, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return places{}, errors.New("Montessori couldn't find a folder to keep its settings in")
	}
	p := places{data: filepath.Join(base, "Montessori")}
	moveOldData(base, p.data)
	p.app = filepath.Join(p.data, "app")
	name := "Montessori"
	if runtime.GOOS == "windows" {
		name += ".exe"
		// Programs belong in the local app-data folder on Windows, so they
		// don't follow the user between computers.
		if local := os.Getenv("LOCALAPPDATA"); local != "" {
			p.app = filepath.Join(local, "Programs", "Montessori")
		}
	}
	p.program = filepath.Join(p.app, name)
	if packaged != "" {
		if self, err := os.Executable(); err == nil {
			if real, err := filepath.EvalSymlinks(self); err == nil {
				self = real
			}
			p.program = self
		}
	}
	p.settings = filepath.Join(p.data, "settings.json")
	p.token = filepath.Join(p.data, "control-token")
	p.log = filepath.Join(p.data, "montessori.log")
	tidyOldName(p)
	if err := os.MkdirAll(p.data, 0o700); err != nil {
		return p, fmt.Errorf("Montessori couldn't make %s: %w", p.data, err)
	}
	return p, nil
}

func (p places) load() settings {
	var saved settings
	if b, err := os.ReadFile(p.settings); err == nil {
		_ = json.Unmarshal(b, &saved)
	}
	return saved
}

func (p places) save(saved settings) error {
	b, _ := json.MarshalIndent(saved, "", "  ")
	tmp := p.settings + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p.settings)
}

// launch is what a double-click does.
func launch() error {
	p, err := locate()
	if err != nil {
		return err
	}
	saved := p.load()
	running := saved.Port != 0 && isMontessori(saved.Port)

	if packaged != "" && running && saved.Version != version {
		// The package was updated while the old copy kept running.
		if !quit(p, saved.Port) {
			return errors.New("an older Montessori is still open. Close its window, then open Montessori again.")
		}
		running = false
	}
	self, err := os.Executable()
	if err == nil {
		self, _ = filepath.EvalSymlinks(self)
	}
	installed, _ := filepath.EvalSymlinks(p.program)
	if packaged == "" && self != "" && !strings.EqualFold(self, installed) && !sameContents(self, p.program) {
		// A new or different copy: stop the running one and put this one in its place.
		if running {
			if !quit(p, saved.Port) {
				return errors.New("an older Montessori is still open. Close its window, then open Montessori again.")
			}
			running = false
		}
		if err := install(self, p.program); err != nil {
			return fmt.Errorf("Montessori couldn't copy itself to %s: %w", p.app, err)
		}
	}
	if !saved.NoAutostart {
		if err := setAutostart(p.program, true); err != nil {
			log.Println("Couldn't set Montessori to start with the computer:", err)
		}
	}
	// A Start menu, Launchpad or app menu entry, so Montessori can be found again.
	if packaged != "" {
		// A copy from a download zip may have been here first. The package
		// has its own menu entry and program, so the zip's are tidied away.
		if _, err := os.Stat(shortcutPath()); err == nil {
			_ = setShortcut(p.program, false)
		}
		_ = os.Remove(filepath.Join(p.data, "app", "Montessori"))
	}
	if packaged == "" && !shortcutOn(p.program) {
		if err := setShortcut(p.program, true); err != nil {
			log.Println("Couldn't add Montessori to the app menu:", err)
		}
	}
	if !running {
		if err := startDetached(p.program, "--background"); err != nil {
			return fmt.Errorf("Montessori couldn't start: %w", err)
		}
		deadline := time.Now().Add(30 * time.Second)
		for !running && time.Now().Before(deadline) {
			time.Sleep(300 * time.Millisecond)
			saved = p.load()
			running = saved.Port != 0 && isMontessori(saved.Port)
		}
		if !running {
			return fmt.Errorf("Montessori didn't start. What went wrong is written in %s", p.log)
		}
	}
	url := "http://localhost:" + strconv.Itoa(saved.Port)
	fmt.Println("Montessori is running in the background, and starts again when this computer does.")
	fmt.Println("Open", url, "to use it. The dashboard has buttons to stop or remove it.")
	openBrowser(url)
	return nil
}

func sameContents(a, b string) bool {
	hash := func(path string) []byte {
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()
		h := sha256.New()
		if _, err := io.Copy(h, f); err != nil {
			return nil
		}
		return h.Sum(nil)
	}
	x, y := hash(a), hash(b)
	return x != nil && string(x) == string(y)
}

// install copies this program into place. Windows keeps a stopped program's
// file locked for a moment, so it tries for a few seconds.
func install(from, to string) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	src, err := os.Open(from)
	if err != nil {
		return err
	}
	defer src.Close()
	tmp := to + ".new"
	dst, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		os.Remove(tmp)
		return err
	}
	if err := dst.Close(); err != nil {
		return err
	}
	for i := 0; ; i++ {
		err = os.Rename(tmp, to)
		if err == nil || i == 40 {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	if err != nil {
		os.Remove(tmp)
	}
	return err
}

// quit asks the Montessori running on this computer to stop, using the token
// it left in a file only this user can read, and waits until it has.
func quit(p places, port int) bool {
	token, err := os.ReadFile(p.token)
	if err != nil {
		return false
	}
	req, _ := http.NewRequest("POST", "http://127.0.0.1:"+strconv.Itoa(port)+"/api/computer/quit", nil)
	req.Header.Set("X-Montessori-Control", strings.TrimSpace(string(token)))
	// A copy from before the rename to Montessori checks the old header.
	req.Header.Set("X-FamilyTV-Control", strings.TrimSpace(string(token)))
	client := http.Client{Timeout: 3 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return false
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		return false
	}
	for i := 0; i < 50; i++ {
		time.Sleep(200 * time.Millisecond)
		if serviceAt(port) == "" {
			time.Sleep(500 * time.Millisecond)
			return true
		}
	}
	return false
}

func isMontessori(port int) bool { return serviceAt(port) == "Montessori" }

// serviceAt says which app answers on a port: "Montessori", "FamilyTV" for a
// copy from before the rename, or "" when nothing of ours is there.
func serviceAt(port int) string {
	client := http.Client{Timeout: time.Second}
	res, err := client.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/api/health")
	if err != nil {
		return ""
	}
	defer res.Body.Close()
	var body struct {
		Service string `json:"service"`
	}
	if json.NewDecoder(res.Body).Decode(&body) != nil || (body.Service != "Montessori" && body.Service != "FamilyTV") {
		return ""
	}
	return body.Service
}

// lanAddress is this computer's address on the home network, found by asking
// the system which interface it would use for the internet. Nothing is sent.
func lanAddress() net.IP {
	conn, err := net.Dial("udp", "192.0.2.1:9")
	if err != nil {
		return nil
	}
	defer conn.Close()
	ip := conn.LocalAddr().(*net.UDPAddr).IP
	if ip.IsLoopback() || !ip.IsPrivate() || ip.To4() == nil {
		return nil
	}
	return ip.To4()
}

func openBrowser(url string) {
	if os.Getenv("MONTESSORI_NO_BROWSER") != "" {
		return
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		fmt.Println("Open", url, "in your browser.")
		return
	}
	go cmd.Wait()
}

func init() { log.SetFlags(log.LstdFlags) }
