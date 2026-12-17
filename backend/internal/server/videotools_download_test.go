package server

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func gzipped(t *testing.T, text string) []byte {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	if _, err := z.Write([]byte(text)); err != nil {
		t.Fatal(err)
	}
	z.Close()
	return b.Bytes()
}

// fakeRelease serves gzipped stand-ins for ffmpeg and ffprobe and records
// their checksums, so the download runs without touching the internet.
func fakeRelease(t *testing.T, tamper bool) *httptest.Server {
	platform := videoToolsPlatform()
	if platform == "" {
		t.Skip("Montessori doesn't download FFmpeg on " + runtime.GOOS + "/" + runtime.GOARCH)
	}
	files := map[string][]byte{}
	saved := map[string]string{}
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		asset := tool + "-" + platform + ".gz"
		files[asset] = gzipped(t, "#!/bin/sh\necho "+tool+"\n")
		sum := sha256.Sum256(files[asset])
		saved[asset] = videoToolsChecksums[asset]
		videoToolsChecksums[asset] = hex.EncodeToString(sum[:])
		if tamper {
			files[asset] = gzipped(t, "something else")
		}
	}
	t.Cleanup(func() {
		for k, v := range saved {
			videoToolsChecksums[k] = v
		}
	})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, ok := files[strings.TrimPrefix(r.URL.Path, "/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write(b)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func waitForVideoTools(t *testing.T, v *VideoTools) (string, string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if status, problem := v.Status(); status != "downloading" {
			return status, problem
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("the FFmpeg download never finished")
	return "", ""
}

func TestComputerAppDownloadsCheckedFFmpeg(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ffmpeg")
	t.Setenv("MONTESSORI_FFMPEG_DIR", dir)
	t.Setenv("PATH", "")
	srv := fakeRelease(t, false)
	done := make(chan struct{})
	v := &VideoTools{Dir: dir, BaseURL: srv.URL + "/", Done: func() { close(done) }}
	if status, _ := v.Status(); status != "missing" {
		t.Fatal("expected FFmpeg to be missing, got", status)
	}
	v.Start(context.Background())
	if status, problem := waitForVideoTools(t, v); status != "ready" {
		t.Fatal(status, problem)
	}
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Montessori didn't start a scan after FFmpeg arrived")
	}
	name := "ffmpeg"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil || !strings.Contains(string(b), "echo ffmpeg") {
		t.Fatal("ffmpeg wasn't unpacked", err, string(b))
	}
	leftovers, _ := filepath.Glob(filepath.Join(dir, ".*"))
	if len(leftovers) != 0 {
		t.Fatal("temporary files were left behind", leftovers)
	}
}

func TestComputerAppRefusesAnFFmpegThatDoesntMatch(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "ffmpeg")
	t.Setenv("MONTESSORI_FFMPEG_DIR", dir)
	t.Setenv("PATH", "")
	srv := fakeRelease(t, true)
	v := &VideoTools{Dir: dir, BaseURL: srv.URL + "/", Done: func() { t.Error("a scan started after a bad download") }}
	v.Start(context.Background())
	status, problem := waitForVideoTools(t, v)
	if status != "failed" || !strings.Contains(problem, "didn't match") {
		t.Fatal(status, problem)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Fatal("a file that didn't match was kept", entries)
	}

	// A broken link is reported as a failed download, not a crash.
	v.BaseURL = srv.URL + "/missing/"
	v.Start(context.Background())
	if status, problem := waitForVideoTools(t, v); status != "failed" || !strings.Contains(problem, "404") {
		t.Fatal(status, problem)
	}
}

func TestComputerButtonsStayOnTheComputer(t *testing.T) {
	f := newFactHarness(t)
	stopped, removed, autostart := make(chan bool, 1), false, false
	f.s.EnableDesktop(DesktopOptions{
		Autostart:    func() bool { return autostart },
		SetAutostart: func(on bool) error { autostart = on; return nil },
		Stop:         func() { stopped <- true },
		Remove:       func(all bool) error { removed = !all; return nil },
		ControlToken: "secret-token",
	})
	h := f.s.Routes()
	call := func(path, body, remote string, signedIn bool, token string) int {
		r := httptest.NewRequest("POST", path, strings.NewReader(body))
		r.RemoteAddr = remote
		if signedIn {
			r.AddCookie(f.admin)
		}
		if token != "" {
			r.Header.Set("X-Montessori-Control", token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	phone, here := "192.168.1.20:5000", "127.0.0.1:5000"
	if code := call("/api/computer/autostart", `{"on":true}`, here, false, ""); code != 401 {
		t.Fatal("changed start-up without signing in", code)
	}
	if code := call("/api/computer/autostart", `{"on":true}`, phone, true, ""); code != 403 {
		t.Fatal("a phone changed start-up", code)
	}
	if code := call("/api/computer/autostart", `{"on":true}`, here, true, ""); code != 200 || !autostart {
		t.Fatal("the computer couldn't turn on start-up", code)
	}
	if code := call("/api/computer/remove", "", phone, true, ""); code != 403 || removed {
		t.Fatal("a phone removed Montessori", code)
	}
	if code := call("/api/computer/quit", "", here, false, "wrong"); code != 403 {
		t.Fatal("quit without the right token", code)
	}
	if code := call("/api/computer/quit", "", phone, false, "secret-token"); code != 403 {
		t.Fatal("quit from another device", code)
	}
	if code := call("/api/computer/remove", "", here, true, ""); code != 200 || !removed {
		t.Fatal("the computer couldn't remove Montessori", code)
	}
	select {
	case <-stopped:
	case <-time.After(3 * time.Second):
		t.Fatal("Montessori didn't stop after being removed")
	}
	if code := call("/api/computer/quit", "", here, false, "secret-token"); code != 200 {
		t.Fatal("a newer copy couldn't stop this one", code)
	}
	<-stopped
}

// The parent is told which build, which license and where its source is,
// and nothing downloads until the parent confirms.
func TestFFmpegWaitsForTheParentAndNamesItsLicense(t *testing.T) {
	if videoToolsPlatform() == "" {
		t.Skip("no FFmpeg download on " + runtime.GOOS + "/" + runtime.GOARCH)
	}
	t.Setenv("PATH", t.TempDir())
	dir := t.TempDir()
	t.Setenv("MONTESSORI_FFMPEG_DIR", dir)
	srv := fakeRelease(t, false)
	f := newFactHarness(t)
	tools := &VideoTools{Dir: dir, BaseURL: srv.URL + "/"}
	f.s.EnableDesktop(DesktopOptions{VideoTools: tools})
	h := f.s.Routes()
	places := func() map[string]any {
		r := httptest.NewRequest("GET", "/api/media/places", nil)
		r.AddCookie(f.admin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		var out map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(w.Code, w.Body.String())
		}
		return out
	}
	got := places()
	if got["video_tools_status"] != "missing" {
		t.Fatal("FFmpeg should wait for the parent, got", got["video_tools_status"])
	}
	offer, _ := got["video_tools_offer"].(map[string]any)
	if offer == nil || !strings.Contains(offer["license"].(string), "version 3") ||
		!strings.Contains(offer["source_url"].(string), "/FFmpeg/FFmpeg/tree/n"+offer["version"].(string)) ||
		!strings.HasPrefix(offer["license_url"].(string), "https://www.gnu.org/licenses/gpl-3.0") {
		t.Fatal("the offer doesn't name its license and source:", offer)
	}
	time.Sleep(200 * time.Millisecond)
	if entries, _ := os.ReadDir(dir); len(entries) > 0 {
		t.Fatal("FFmpeg downloaded before the parent confirmed")
	}
	r := httptest.NewRequest("POST", "/api/computer/video-tools", nil)
	r.RemoteAddr = "192.168.1.20:5000"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatal("downloaded without a parent signed in", w.Code)
	}
	r = httptest.NewRequest("POST", "/api/computer/video-tools", nil)
	r.AddCookie(f.admin)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 202 {
		t.Fatal(w.Code, w.Body.String())
	}
	if status, problem := waitForVideoTools(t, tools); status != "ready" {
		t.Fatal(status, problem)
	}
}

// FFmpeg's own Apple silicon files in the pinned release are built as
// "nonfree and unredistributable", so Montessori never fetches them.
func TestNoNonfreeFFmpegBuild(t *testing.T) {
	for asset := range videoToolsChecksums {
		if strings.Contains(asset, "darwin-arm64") {
			t.Fatal("Montessori would download", asset)
		}
	}
	for platform, build := range videoToolsBuilds {
		for _, tool := range []string{"ffmpeg", "ffprobe"} {
			if videoToolsChecksums[tool+"-"+platform+".gz"] == "" {
				t.Fatal("no checksum for", tool, platform)
			}
		}
		if build.Version == "" || build.BuiltBy == "" || build.SizeMB == 0 {
			t.Fatal("incomplete build notes for", platform)
		}
	}
}
