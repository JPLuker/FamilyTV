package server

import (
	"bytes"
	"context"
	"crypto/subtle"
	"fmt"
	"io/fs"
	"mime"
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
	// Autostart reports and changes whether Montessori starts with the computer.
	Autostart    func() bool
	SetAutostart func(bool) error
	// Stop ends Montessori until it's opened again or the computer restarts.
	// Remove also takes the program off this computer; the family's data
	// goes too only when deleteData is true.
	Stop   func()
	Remove func(deleteData bool) error
	// ControlToken lets a newer copy of Montessori on this computer stop this
	// one before replacing it. It's kept in a file only this user can read.
	ControlToken string
	// Packaged names the package manager that installed Montessori ("deb"),
	// or is "" for the double-click app that installs itself.
	Packaged string
	// Firewall reports whether this computer's firewall may block phones and TVs.
	Firewall func() Firewall
}

// Firewall is what the dashboard says about the computer's firewall.
type Firewall struct {
	// Name is "ufw" or "firewalld" when one is on, or "".
	Name string `json:"name,omitempty"`
	// Opened is true when Montessori's installer let the local network in.
	Opened bool `json:"opened,omitempty"`
	// Command lets phones and TVs in, typed in a terminal.
	Command string `json:"command,omitempty"`
}

// EnableDesktop turns on the computer app's setup endpoints.
func (s *Server) EnableDesktop(options DesktopOptions) { s.desktop = &options }

// SetWebFiles serves the parent and viewer pages from files built into the program.
func (s *Server) SetWebFiles(files fs.FS) { s.webFiles = files }

type place struct {
	Name string `json:"name"`
	Path string `json:"path"`
	// Kind is "folder" for the user's own folders and "drive" for disks.
	Kind string `json:"kind"`
	// Size is the drive's size in bytes, or 0 when unknown.
	Size uint64 `json:"size,omitempty"`
}

// Places where a family's videos usually are: the user's own folders and
// any other drives or external disks, named the way the computer names them.
func computerPlaces() []place {
	var places []place
	add := func(name, path, kind string) {
		if info, err := os.Stat(path); err == nil && info.IsDir() && !slices.ContainsFunc(places, func(p place) bool { return p.Path == path }) {
			p := place{Name: name, Path: path, Kind: kind}
			if kind == "drive" {
				p.Size = driveSize(path)
			}
			places = append(places, p)
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		add("Videos", filepath.Join(home, "Videos"), "folder")
		add("Movies", filepath.Join(home, "Movies"), "folder")
		add("Downloads", filepath.Join(home, "Downloads"), "folder")
		add("Desktop", filepath.Join(home, "Desktop"), "folder")
		add("Your user folder", home, "folder")
	}
	switch runtime.GOOS {
	case "windows":
		for letter := 'C'; letter <= 'Z'; letter++ {
			drive := string(letter) + `:\`
			add("Drive "+string(letter)+":", drive, "drive")
		}
	case "darwin":
		volumes, _ := os.ReadDir("/Volumes")
		for _, v := range volumes {
			if !strings.HasPrefix(v.Name(), ".") {
				add(v.Name(), filepath.Join("/Volumes", v.Name()), "drive")
			}
		}
	default:
		labels := linuxDriveLabels()
		for _, parent := range []string{filepath.Join("/media", os.Getenv("USER")), "/media", "/mnt", "/run/media/" + os.Getenv("USER")} {
			entries, _ := os.ReadDir(parent)
			for _, e := range entries {
				if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
					path := filepath.Join(parent, e.Name())
					add(driveName(e.Name(), labels[path]), path, "drive")
				}
			}
		}
	}
	return places
}

// driveName gives a drive a name a parent recognizes: its label when it has
// one, else its folder name unless that is a machine id like wwn-0x5000….
func driveName(folder, label string) string {
	if label != "" {
		return label
	}
	lower := strings.ToLower(folder)
	for _, prefix := range []string{"wwn-", "usb-", "ata-", "nvme-", "scsi-", "disk-", "uuid-"} {
		if strings.HasPrefix(lower, prefix) {
			return "Drive without a name"
		}
	}
	if len(folder) >= 8 && strings.Trim(lower, "0123456789abcdef-") == "" {
		return "Drive without a name"
	}
	return folder
}

// linuxDriveLabels maps each mounted folder to its disk's label, from
// /proc/self/mounts and /dev/disk/by-label. A missing file just means no labels.
func linuxDriveLabels() map[string]string {
	byDevice := map[string]string{}
	entries, _ := os.ReadDir("/dev/disk/by-label")
	for _, e := range entries {
		device, err := filepath.EvalSymlinks(filepath.Join("/dev/disk/by-label", e.Name()))
		if err == nil {
			byDevice[device] = unescapeMount(e.Name())
		}
	}
	labels := map[string]string{}
	mounts, err := os.ReadFile("/proc/self/mounts")
	if err != nil {
		return labels
	}
	for _, line := range strings.Split(string(mounts), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.HasPrefix(fields[0], "/dev/") {
			continue
		}
		device, err := filepath.EvalSymlinks(fields[0])
		if err != nil {
			device = fields[0]
		}
		if label := byDevice[device]; label != "" {
			labels[unescapeMount(fields[1])] = label
		}
	}
	return labels
}

// unescapeMount turns the \040 and \x20 escapes Linux uses in mount points
// and labels back into the characters they stand for.
func unescapeMount(s string) string {
	if !strings.Contains(s, "\\") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) && s[i+1] == 'x' {
			var v byte
			if _, err := fmt.Sscanf(s[i+2:i+4], "%02x", &v); err == nil {
				b.WriteByte(v)
				i += 3
				continue
			}
		}
		if s[i] == '\\' && i+3 < len(s) && s[i+1] >= '0' && s[i+1] <= '3' {
			var v byte
			if _, err := fmt.Sscanf(s[i+1:i+4], "%03o", &v); err == nil {
				b.WriteByte(v)
				i += 3
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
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
		write(w, 404, map[string]string{"error": "Your Montessori server's videos folder is set where it was installed."})
		return
	}
	if r.Method == "GET" {
		status, problem := s.videoToolsStatus()
		write(w, 200, map[string]any{"places": computerPlaces(), "current": os.Getenv("MONTESSORI_MEDIA_DIR"), "video_tools": status == "ready", "video_tools_status": status, "video_tools_error": problem, "video_tools_dir": os.Getenv("MONTESSORI_FFMPEG_DIR"), "video_tools_offer": s.videoToolsOffer(), "system": runtime.GOOS})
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
		write(w, 400, map[string]string{"error": "Montessori can't open that place. Check the drive is plugged in."})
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
	os.Setenv("MONTESSORI_MEDIA_DIR", path)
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
	var firewall Firewall
	if s.desktop.Firewall != nil {
		firewall = s.desktop.Firewall()
	}
	return map[string]any{
		"firewall":      firewall,
		"media_dir":     os.Getenv("MONTESSORI_MEDIA_DIR"),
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
// and removing Montessori. All but the FFmpeg download work only from the
// computer itself.
func (s *Server) computerControl(w http.ResponseWriter, r *http.Request) {
	if s.desktop == nil {
		http.NotFound(w, r)
		return
	}
	action := strings.TrimPrefix(r.URL.Path, "/api/computer/")
	if action == "quit" {
		token := r.Header.Get("X-Montessori-Control")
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
		write(w, 403, map[string]string{"error": "Do this on the computer running Montessori."})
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
			write(w, 500, map[string]string{"error": "Montessori couldn't change that setting."})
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
				write(w, 500, map[string]string{"error": "Montessori couldn't remove itself. Try again, or delete it by hand."})
				return
			}
		}
		write(w, 200, map[string]bool{"stopping": true})
		go func() { time.Sleep(300 * time.Millisecond); s.desktop.Stop() }()
	default:
		http.NotFound(w, r)
	}
}

func init() {
	// Browsers read an app's manifest more reliably with its own type.
	_ = mime.AddExtensionType(".webmanifest", "application/manifest+json")
}

func serveIndex(w http.ResponseWriter, r *http.Request, files fs.FS) {
	page, err := fs.ReadFile(files, "index.html")
	if err != nil {
		http.Error(w, "Montessori's pages are missing from this build.", 500)
		return
	}
	// The child's screen is its own installable app, separate from the parent dashboard.
	if r.URL.Path == "/watch" {
		page = bytes.Replace(page, []byte(`href="/manifest.webmanifest"`), []byte(`href="/watch.webmanifest"`), 1)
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
