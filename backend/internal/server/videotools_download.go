package server

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

// FFmpeg isn't bundled with Montessori. On a computer without it, the computer
// app offers to download one pinned build from the ffmpeg-static project's
// GitHub release b6.1.1, and starts only when the parent confirms. It checks
// each file against the SHA-256 recorded here before using it. A file that
// doesn't match is deleted, and the parent sees the manual steps instead.
//
// The release tag isn't the FFmpeg version: each system's files come from a
// different builder (see videoToolsBuilds). Every build offered is GPL
// version 3. The Apple silicon files in that release are built with
// --enable-nonfree, which FFmpeg itself marks "nonfree and unredistributable",
// so Apple silicon Macs get the Intel Mac build, which runs through Rosetta.
const videoToolsRelease = "https://github.com/eugeneware/ffmpeg-static/releases/download/b6.1.1/"

var videoToolsChecksums = map[string]string{
	"ffmpeg-darwin-x64.gz":   "929b375c1182d956c51f7ac25e0b2b0411fb01f6f407aa15c9758efeb4242106",
	"ffprobe-darwin-x64.gz":  "d4da574d6e2e197bd259b47d69cf262df9e312af24ad960444f6d806d3d4c186",
	"ffmpeg-linux-x64.gz":    "bfe8a8fc511530457b528c48d77b5737527b504a3797a9bc4866aeca69c2dffa",
	"ffprobe-linux-x64.gz":   "25d9b6ccb05e3d9de9e04e31e2506d8dd7f9f0418981965ac6df12e8d3afd067",
	"ffmpeg-linux-arm64.gz":  "754a678672298bc68156adff58aa7385a592c2b30b1d0ae8750c45c915c4bac0",
	"ffprobe-linux-arm64.gz": "2ab6aba60ee84412dff9188720703376cb4e7aaf7e0b5e43aa8249f2acae5bf8",
	"ffmpeg-win32-x64.gz":    "8883a3dffbd0a16cf4ef95206ea05283f78908dbfb118f73c83f4951dcc06d77",
	"ffprobe-win32-x64.gz":   "f309e6223ad89d2fe54bccd420a7709b66fd27540674e92309578ed491a43c8d",
}

// VideoToolsBuild is what the parent is told before confirming the download.
type VideoToolsBuild struct {
	Version    string `json:"version"`
	BuiltBy    string `json:"built_by"`
	License    string `json:"license"`
	LicenseURL string `json:"license_url"`
	SourceURL  string `json:"source_url"`
	ReleaseURL string `json:"release_url"`
	SizeMB     int    `json:"size_mb"`
	Rosetta    bool   `json:"rosetta"`
}

// Checked by reading each file's version and build settings (ffmpeg -version
// on Linux; the strings inside the files for Windows and Mac).
var videoToolsBuilds = map[string]VideoToolsBuild{
	"linux-x64":   {Version: "7.0.2", BuiltBy: "John Van Sickle", SizeMB: 60},
	"linux-arm64": {Version: "7.0.2", BuiltBy: "John Van Sickle", SizeMB: 50},
	"win32-x64":   {Version: "6.1.1", BuiltBy: "Gyan Doshi (gyan.dev)", SizeMB: 60},
	"darwin-x64":  {Version: "6.1.1", BuiltBy: "Helmut K. C. Tessarek (evermeet.cx)", SizeMB: 50},
}

// Offer describes the build this computer would download, or nil when there
// is none for this system.
func (v *VideoTools) Offer() *VideoToolsBuild {
	platform := videoToolsPlatform()
	build, ok := videoToolsBuilds[platform]
	if !ok {
		return nil
	}
	build.License = "GNU General Public License, version 3"
	build.LicenseURL = "https://www.gnu.org/licenses/gpl-3.0.html"
	build.SourceURL = "https://github.com/FFmpeg/FFmpeg/tree/n" + build.Version
	build.ReleaseURL = "https://github.com/eugeneware/ffmpeg-static/releases/tag/b6.1.1"
	build.Rosetta = runtime.GOOS == "darwin" && runtime.GOARCH == "arm64"
	return &build
}

// The largest download accepted, so a wrong server can't fill the disk.
const videoToolMaxBytes = 64 << 20

// VideoTools downloads FFmpeg for the computer app and reports how it went.
type VideoTools struct {
	Dir     string // where ffmpeg and ffprobe go; MONTESSORI_FFMPEG_DIR points here
	BaseURL string // the release folder; tests point it elsewhere
	Client  *http.Client
	Done    func() // called after a successful download, to start a scan

	mu      sync.Mutex
	running bool
	failed  string
}

// Status is "ready", "downloading", "failed" or "unsupported".
func (v *VideoTools) Status() (string, string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	switch {
	case !videoToolsMissing():
		return "ready", ""
	case v.running:
		return "downloading", ""
	case videoToolsPlatform() == "":
		return "unsupported", ""
	case v.failed != "":
		return "failed", v.failed
	}
	return "missing", ""
}

// Start downloads FFmpeg in the background if it's missing and no download
// is running. Only the parent's confirmation in the dashboard calls it.
func (v *VideoTools) Start(ctx context.Context) {
	v.mu.Lock()
	if v.running || !videoToolsMissing() || videoToolsPlatform() == "" {
		v.mu.Unlock()
		return
	}
	v.running, v.failed = true, ""
	v.mu.Unlock()
	go func() {
		err := v.download(ctx)
		v.mu.Lock()
		v.running = false
		if err != nil {
			v.failed = err.Error()
		}
		v.mu.Unlock()
		if err == nil && v.Done != nil {
			v.Done()
		}
	}()
}

func videoToolsPlatform() string {
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "windows/amd64":
		return "win32-x64"
	case "darwin/arm64", "darwin/amd64":
		return "darwin-x64"
	case "linux/amd64":
		return "linux-x64"
	case "linux/arm64":
		return "linux-arm64"
	}
	return ""
}

func (v *VideoTools) download(ctx context.Context) error {
	platform := videoToolsPlatform()
	if err := os.MkdirAll(v.Dir, 0o755); err != nil {
		return errors.New("Montessori couldn't make a folder for FFmpeg.")
	}
	client := v.Client
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Minute}
	}
	base := v.BaseURL
	if base == "" {
		base = videoToolsRelease
	}
	for _, tool := range []string{"ffprobe", "ffmpeg"} {
		asset := tool + "-" + platform + ".gz"
		name := tool
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		if err := fetchTool(ctx, client, base+asset, videoToolsChecksums[asset], filepath.Join(v.Dir, name)); err != nil {
			return err
		}
	}
	return checkRuns(ctx, v.Dir)
}

// checkRuns makes sure an Apple silicon Mac can run the Intel build. Without
// Rosetta it can't, and the parent is told how to add it. Rosetta translates a
// program the first time it runs, which can take longer than a scan allows for
// one video, so both tools run once here, while the parent is already waiting.
func checkRuns(ctx context.Context, dir string) error {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if err := exec.CommandContext(ctx, filepath.Join(dir, tool), "-version").Run(); err != nil {
			if ctx.Err() != nil {
				return errors.New("FFmpeg downloaded, but this Mac took too long to start it. Choose Try again.")
			}
			return errors.New("FFmpeg downloaded, but this Mac needs Apple's Rosetta to run it. Open Terminal, type softwareupdate --install-rosetta and press Return, then choose Try again.")
		}
	}
	return nil
}

func fetchTool(ctx context.Context, client *http.Client, url, checksum, target string) error {
	if checksum == "" {
		return errors.New("Montessori has no checksum for this FFmpeg file.")
	}
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}
	res, err := client.Do(req)
	if err != nil {
		return errors.New("Montessori couldn't download FFmpeg. Check that this computer is online, then try again.")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("Montessori couldn't download FFmpeg (the download site answered %d). Try again later.", res.StatusCode)
	}
	packed, err := os.CreateTemp(filepath.Dir(target), ".download-*")
	if err != nil {
		return err
	}
	defer os.Remove(packed.Name())
	defer packed.Close()
	sum := sha256.New()
	n, err := io.Copy(io.MultiWriter(packed, sum), io.LimitReader(res.Body, videoToolMaxBytes+1))
	if err != nil {
		return errors.New("The FFmpeg download stopped partway. Try again.")
	}
	if n > videoToolMaxBytes || hex.EncodeToString(sum.Sum(nil)) != checksum {
		return errors.New("The FFmpeg download didn't match the copy Montessori expects, so Montessori deleted it.")
	}
	if _, err := packed.Seek(0, io.SeekStart); err != nil {
		return err
	}
	unpacked, err := gzip.NewReader(packed)
	if err != nil {
		return err
	}
	out, err := os.CreateTemp(filepath.Dir(target), ".unpack-*")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	if _, err := io.Copy(out, io.LimitReader(unpacked, 4*videoToolMaxBytes)); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	if err := os.Chmod(out.Name(), 0o755); err != nil {
		return err
	}
	return os.Rename(out.Name(), target)
}
