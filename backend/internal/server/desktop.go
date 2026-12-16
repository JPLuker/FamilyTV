package server

import (
	"context"
	"crypto/subtle"
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

// DesktopOptions turn on what the computer app needs: picking the videos
// folder from the browser and showing the address to open on a phone.
type DesktopOptions struct {
	// SaveMediaDir keeps the chosen videos folder for the next start.
	SaveMediaDir func(string) error
	// PhoneAddress is the address a phone on the same Wi-Fi can open, or "".
	PhoneAddress func() string
	// CertFingerprint is the SHA-256 of the certificate TVs connect with.
	CertFingerprint string
	// VideoTools downloads FFmpeg when it's missing.
	VideoTools *VideoTools
	// Autostart reports and changes whether FamilyTV starts with the computer.
	Autostart    func() bool
	SetAutostart func(bool) error
	// Stop ends FamilyTV until it's opened again or the computer restarts.
	// Remove also takes the program off this computer; the family's data
	// goes too only when deleteData is true.
	Stop   func()
	Remove func(deleteData bool) error
	// ControlToken lets a newer copy of FamilyTV on this computer stop this
	// one before replacing it. It's kept in a file only this user can read.
	ControlToken string
	// Packaged names the package manager that installed FamilyTV ("deb"),
	// or is "" for the double-click app that installs itself.
	Packaged string
}

// EnableDesktop turns on the computer app's setup endpoints.
func (s *Server) EnableDesktop(options DesktopOptions) { s.desktop = &options }

// SetWebFiles serves the parent and viewer pages from files built into the program.
func (s *Server) SetWebFiles(files fs.FS) { s.webFiles = files }

type place struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// Places where a family's videos usually are: the user's own folders and
// any other drives or external disks.
func computerPlaces() []place {
	var places []place
	add := func(name, path string) {
		if info, err := os.Stat(path); err == nil && info.IsDir() && !slices.ContainsFunc(places, func(p place) bool { return p.Path == path }) {
			places = append(places, place{name, path})
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		add("Videos", filepath.Join(home, "Videos"))
		add("Movies", filepath.Join(home, "Movies"))
		add("Downloads", filepath.Join(home, "Downloads"))
		add("Desktop", filepath.Join(home, "Desktop"))
		add("Your user folder", home)
	}
	switch runtime.GOOS {
	case "windows":
		for letter := 'C'; letter <= 'Z'; letter++ {
			drive := string(letter) + `:\`
			add("Drive "+string(letter)+":", drive)
		}
	case "darwin":
		volumes, _ := os.ReadDir("/Volumes")
		for _, v := range volumes {
			if !strings.HasPrefix(v.Name(), ".") {
				add(v.Name(), filepath.Join("/Volumes", v.Name()))
			}
		}
	default:
		for _, parent := range []string{filepath.Join("/media", os.Getenv("USER")), "/media", "/mnt", "/run/media/" + os.Getenv("USER")} {
			entries, _ := os.ReadDir(parent)
			for _, e := range entries {
				if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
					add(e.Name(), filepath.Join(parent, e.Name()))
				}
			}
		}
	}
	return places
}

// GET lists places on this computer; PUT makes one the videos folder.
func (s *Server) mediaPlaces(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.authorized(r) {
		write(w, 401, map[string]string{"error": "Sign in as a parent."})
		return
	}
	if s.desktop == nil {
		write(w, 404, map[string]string{"error": "Your FamilyTV server's videos folder is set where it was installed."})
		return
	}
	if r.Method == "GET" {
		status, problem := s.videoToolsStatus()
		write(w, 200, map[string]any{"places": computerPlaces(), "current": os.Getenv("FAMILYTV_MEDIA_DIR"), "video_tools": status == "ready", "video_tools_status": status, "video_tools_error": problem, "video_tools_dir": os.Getenv("FAMILYTV_FFMPEG_DIR"), "video_tools_offer": s.videoToolsOffer(), "system": runtime.GOOS})
		return
	}
	var input struct {
		Path string `json:"path"`
	}
	if !readInput(w, r, &input) {
		return
	}
	path := filepath.Clean(input.Path)
	if !filepath.IsAbs(path) {
		write(w, 400, map[string]string{"error": "Choose one of the places listed."})
		return
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		write(w, 400, map[string]string{"error": "FamilyTV can't open that place. Check the drive is plugged in."})
		return
	}
	if s.scanner != nil {
		s.scanner.mu.Lock()
		defer s.scanner.mu.Unlock()
		if s.scanner.status.Running {
			write(w, 409, map[string]string{"error": "A scan is running. Try again when it finishes."})
			return
		}
	}
	if s.desktop.SaveMediaDir != nil {
		if err := s.desktop.SaveMediaDir(path); err != nil {
			write(w, 500, map[string]string{"error": "Could not save the videos folder."})
			return
		}
	}
	os.Setenv("FAMILYTV_MEDIA_DIR", path)
	previous := s.data.LibraryFolder
	s.data.LibraryFolder = ""
	if err := s.persist(); err != nil {
		s.data.LibraryFolder = previous
		write(w, 500, map[string]string{"error": "Could not save the videos folder."})
		return
	}
	write(w, 200, map[string]any{"current": path})
}

// desktopInfo tells the dashboard what the computer app can do.
func (s *Server) desktopInfo(r *http.Request) map[string]any {
	if s.desktop == nil {
		return nil
	}
	phone := ""
	if s.desktop.PhoneAddress != nil {
		phone = s.desktop.PhoneAddress()
	}
	autostart := false
	if s.desktop.Autostart != nil {
		autostart = s.desktop.Autostart()
	}
	return map[string]any{
		"media_dir":     os.Getenv("FAMILYTV_MEDIA_DIR"),
		"phone_address": phone,
		"video_tools":   !videoToolsMissing(),
		"system":        runtime.GOOS,
		"autostart":     autostart,
		"can_manage":    s.desktop.Stop != nil,
		"packaged":      s.desktop.Packaged,
		// Starting, stopping and removing work only on the computer itself.
		"on_this_computer": fromThisComputer(r),
	}
}

func (s *Server) videoToolsStatus() (string, string) {
	if s.desktop == nil || s.desktop.VideoTools == nil {
		if videoToolsMissing() {
			return "missing", ""
		}
		return "ready", ""
	}
	return s.desktop.VideoTools.Status()
}

// videoToolsOffer is the FFmpeg build the parent can choose to download.
func (s *Server) videoToolsOffer() *VideoToolsBuild {
	if s.desktop == nil || s.desktop.VideoTools == nil {
		return nil
	}
	return s.desktop.VideoTools.Offer()
}

// computerControl handles the computer app's own buttons: downloading FFmpeg
// (only when the parent confirms it), starting with the computer, stopping
// and removing FamilyTV. All but the FFmpeg download work only from the
// computer itself.
func (s *Server) computerControl(w http.ResponseWriter, r *http.Request) {
	if s.desktop == nil {
		http.NotFound(w, r)
		return
	}
	action := strings.TrimPrefix(r.URL.Path, "/api/computer/")
	if action == "quit" {
		token := r.Header.Get("X-FamilyTV-Control")
		if !fromThisComputer(r) || s.desktop.ControlToken == "" || subtle.ConstantTimeCompare([]byte(token), []byte(s.desktop.ControlToken)) != 1 || s.desktop.Stop == nil {
			write(w, 403, map[string]string{"error": "Not allowed."})
			return
		}
		write(w, 200, map[string]bool{"stopping": true})
		go func() { time.Sleep(200 * time.Millisecond); s.desktop.Stop() }()
		return
	}
	s.mu.Lock()
	signedIn := s.authorized(r)
	s.mu.Unlock()
	if !signedIn {
		write(w, 401, map[string]string{"error": "Sign in as a parent."})
		return
	}
	if action == "video-tools" {
		if s.desktop.VideoTools == nil {
			http.NotFound(w, r)
			return
		}
		s.desktop.VideoTools.Start(context.Background())
		status, problem := s.desktop.VideoTools.Status()
		write(w, 202, map[string]string{"status": status, "error": problem})
		return
	}
	if !fromThisComputer(r) {
		write(w, 403, map[string]string{"error": "Do this on the computer running FamilyTV."})
		return
	}
	switch action {
	case "autostart":
		var input struct {
			On bool `json:"on"`
		}
		if !readInput(w, r, &input) {
			return
		}
		if s.desktop.SetAutostart == nil || s.desktop.SetAutostart(input.On) != nil {
			write(w, 500, map[string]string{"error": "FamilyTV couldn't change that setting."})
			return
		}
		write(w, 200, map[string]bool{"autostart": input.On})
	case "stop", "remove":
		if s.desktop.Stop == nil {
			http.NotFound(w, r)
			return
		}
		if action == "remove" {
			var input struct {
				DeleteData bool `json:"delete_data"`
			}
			if r.ContentLength > 0 && !readInput(w, r, &input) {
				return
			}
			if s.desktop.Remove == nil || s.desktop.Remove(input.DeleteData) != nil {
				write(w, 500, map[string]string{"error": "FamilyTV couldn't remove itself. Try again, or delete it by hand."})
				return
			}
		}
		write(w, 200, map[string]bool{"stopping": true})
		go func() { time.Sleep(300 * time.Millisecond); s.desktop.Stop() }()
	default:
		http.NotFound(w, r)
	}
}

func serveIndex(w http.ResponseWriter, r *http.Request, files fs.FS) {
	page, err := fs.ReadFile(files, "index.html")
	if err != nil {
		http.Error(w, "FamilyTV's pages are missing from this build.", 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(page)
}

func fromThisComputer(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// ScanSoon starts a library scan if a videos folder is chosen, for example
// right after FFmpeg finishes downloading.
func (s *Server) ScanSoon() {
	if s.scanner != nil {
		s.scanner.automatic()
	}
}
