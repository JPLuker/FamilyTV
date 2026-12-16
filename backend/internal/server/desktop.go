package server

import (
	"io/fs"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// DesktopOptions turn on what the computer app needs: picking the videos
// folder from the browser and showing the address to open on a phone.
type DesktopOptions struct {
	// SaveMediaDir keeps the chosen videos folder for the next start.
	SaveMediaDir func(string) error
	// PhoneAddress is the address a phone on the same Wi-Fi can open, or "".
	PhoneAddress func() string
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
		write(w, 200, map[string]any{"places": computerPlaces(), "current": os.Getenv("FAMILYTV_MEDIA_DIR"), "video_tools": !videoToolsMissing(), "system": runtime.GOOS})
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
func (s *Server) desktopInfo() map[string]any {
	if s.desktop == nil {
		return nil
	}
	phone := ""
	if s.desktop.PhoneAddress != nil {
		phone = s.desktop.PhoneAddress()
	}
	return map[string]any{
		"media_dir":     os.Getenv("FAMILYTV_MEDIA_DIR"),
		"phone_address": phone,
		"video_tools":   !videoToolsMissing(),
		"system":        runtime.GOOS,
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
