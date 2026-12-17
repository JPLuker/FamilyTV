package server

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestComputerAppSetupStaysOnTheComputer(t *testing.T) {
	s, err := New(filepath.Join(t.TempDir(), "state.json"), false)
	if err != nil {
		t.Fatal(err)
	}
	s.EnableDesktop(DesktopOptions{})
	h := s.Routes()
	setup := func(remote string) int {
		r := httptest.NewRequest("POST", "/api/setup", strings.NewReader(`{"password":"correct horse battery staple","pin":"246810"}`))
		r.RemoteAddr = remote
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if code := setup("192.168.1.20:5000"); code != 403 {
		t.Fatal("a phone on the Wi-Fi made the parent account", code)
	}
	if code := setup("127.0.0.1:5000"); code != 201 {
		t.Fatal("the computer couldn't make the parent account", code)
	}
}

func TestComputerAppChoosesTheVideosFolder(t *testing.T) {
	t.Setenv("MONTESSORI_MEDIA_DIR", "")
	f := newFactHarness(t)
	os.Setenv("MONTESSORI_MEDIA_DIR", "")
	f.ok(f.call("GET", "/api/media/places", nil, f.admin), 404, nil)

	var saved string
	f.s.EnableDesktop(DesktopOptions{
		SaveMediaDir: func(path string) error { saved = path; return nil },
		PhoneAddress: func() string { return "http://192.168.1.5:8080" },
	})
	f.h = f.s.Routes()
	f.ok(f.call("GET", "/api/media/places", nil, nil), 401, nil)
	var places struct {
		Places  []place
		Current string
	}
	f.ok(f.call("GET", "/api/media/places", nil, f.admin), 200, &places)
	if places.Current != "" {
		t.Fatal(places)
	}
	f.ok(f.call("PUT", "/api/media/places", map[string]string{"path": "relative/videos"}, f.admin), 400, nil)
	f.ok(f.call("PUT", "/api/media/places", map[string]string{"path": filepath.Join(t.TempDir(), "missing")}, f.admin), 400, nil)

	videos := t.TempDir()
	os.Mkdir(filepath.Join(videos, "Cartoons"), 0o700)
	f.s.data.LibraryFolder = "old"
	f.ok(f.call("PUT", "/api/media/places", map[string]string{"path": videos}, f.admin), 200, nil)
	if saved != videos || os.Getenv("MONTESSORI_MEDIA_DIR") != videos || f.s.data.LibraryFolder != "" {
		t.Fatal(saved, os.Getenv("MONTESSORI_MEDIA_DIR"), f.s.data.LibraryFolder)
	}
	var folder struct{ Folders []string }
	f.ok(f.call("GET", "/api/media/library-folder", nil, f.admin), 200, &folder)
	if len(folder.Folders) != 1 || folder.Folders[0] != "Cartoons" {
		t.Fatal(folder)
	}
	var admin struct {
		Computer struct {
			MediaDir     string `json:"media_dir"`
			PhoneAddress string `json:"phone_address"`
			System       string
		}
	}
	f.ok(f.call("GET", "/api/admin", nil, f.admin), 200, &admin)
	if admin.Computer.MediaDir != videos || admin.Computer.PhoneAddress != "http://192.168.1.5:8080" || admin.Computer.System != runtime.GOOS {
		t.Fatal(admin)
	}
}

func TestComputerAppServesItsOwnPages(t *testing.T) {
	t.Setenv("MONTESSORI_WEB_DIR", "")
	s, err := New(filepath.Join(t.TempDir(), "state.json"), false)
	if err != nil {
		t.Fatal(err)
	}
	s.SetWebFiles(fstest.MapFS{
		"index.html":       {Data: []byte("<title>Montessori</title>")},
		"assets/app.js":    {Data: []byte("console.log(1)")},
		"assets/style.css": {Data: []byte("body{}")},
	})
	h := s.Routes()
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w
	}
	for _, path := range []string{"/", "/watch/abc", "/index.html"} {
		if w := get(path); w.Code != 200 || !strings.Contains(w.Body.String(), "Montessori") {
			t.Fatal(path, w.Code, w.Body.String())
		}
	}
	if w := get("/assets/app.js"); w.Code != 200 || w.Body.String() != "console.log(1)" {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := get("/api/nothing"); w.Code != 404 {
		t.Fatal(w.Code)
	}
}

func TestVideoToolsCanSitInTheirOwnFolder(t *testing.T) {
	dir := t.TempDir()
	name := "ffprobe"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MONTESSORI_FFMPEG_DIR", dir)
	if got := toolPath("ffprobe"); got != filepath.Join(dir, name) {
		t.Fatal(got)
	}
}

func TestScanAsksForTheFolderFirst(t *testing.T) {
	t.Setenv("MONTESSORI_MEDIA_DIR", "")
	s, err := New(filepath.Join(t.TempDir(), "state.json"), false)
	if err != nil {
		t.Fatal(err)
	}
	s.StartLibraryScanner(t.Context())
	s.scanner.mu.Lock()
	s.scanner.startLocked()
	s.scanner.mu.Unlock()
	deadline := time.Now().Add(5 * time.Second)
	for {
		s.scanner.mu.Lock()
		status := s.scanner.status
		s.scanner.mu.Unlock()
		if !status.Running && status.LastError != "" {
			if !strings.Contains(status.LastError, "Choose the folder") {
				t.Fatal(status.LastError)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("scan never finished", status)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestAutomaticScanWaitsForAFolder(t *testing.T) {
	t.Setenv("MONTESSORI_MEDIA_DIR", "")
	s, err := New(filepath.Join(t.TempDir(), "state.json"), false)
	if err != nil {
		t.Fatal(err)
	}
	s.StartLibraryScanner(t.Context())
	s.scanner.automatic()
	time.Sleep(100 * time.Millisecond)
	s.scanner.mu.Lock()
	status := s.scanner.status
	s.scanner.mu.Unlock()
	if status.Running || status.Failed != 0 || status.Finished != 0 {
		t.Fatalf("a fresh install shouldn't report a scan before a folder is chosen: %+v", status)
	}
}
