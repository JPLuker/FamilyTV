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
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

// FFmpeg isn't bundled with FamilyTV. On a computer without it, the computer
// app downloads one pinned build from the ffmpeg-static project's GitHub
// releases (b6.1.1, FFmpeg 6.1.1, GPL-3.0) and checks each file against the
// SHA-256 recorded here before using it. A file that doesn't match is
// deleted, and the parent sees the manual steps instead.
const videoToolsRelease = "https://github.com/eugeneware/ffmpeg-static/releases/download/b6.1.1/"

var videoToolsChecksums = map[string]string{
	"ffmpeg-darwin-arm64.gz":  "8923876afa8db5585022d7860ec7e589af192f441c56793971276d450ed3bbfa",
	"ffprobe-darwin-arm64.gz": "d986a8ec7b030899fe66a8a288ed809a3543338705a3ce178cfb85869c5d80be",
	"ffmpeg-darwin-x64.gz":    "929b375c1182d956c51f7ac25e0b2b0411fb01f6f407aa15c9758efeb4242106",
	"ffprobe-darwin-x64.gz":   "d4da574d6e2e197bd259b47d69cf262df9e312af24ad960444f6d806d3d4c186",
	"ffmpeg-linux-x64.gz":     "bfe8a8fc511530457b528c48d77b5737527b504a3797a9bc4866aeca69c2dffa",
	"ffprobe-linux-x64.gz":    "25d9b6ccb05e3d9de9e04e31e2506d8dd7f9f0418981965ac6df12e8d3afd067",
	"ffmpeg-linux-arm64.gz":   "754a678672298bc68156adff58aa7385a592c2b30b1d0ae8750c45c915c4bac0",
	"ffprobe-linux-arm64.gz":  "2ab6aba60ee84412dff9188720703376cb4e7aaf7e0b5e43aa8249f2acae5bf8",
	"ffmpeg-win32-x64.gz":     "8883a3dffbd0a16cf4ef95206ea05283f78908dbfb118f73c83f4951dcc06d77",
	"ffprobe-win32-x64.gz":    "f309e6223ad89d2fe54bccd420a7709b66fd27540674e92309578ed491a43c8d",
}

// The largest download accepted, so a wrong server can't fill the disk.
const videoToolMaxBytes = 64 << 20

// VideoTools downloads FFmpeg for the computer app and reports how it went.
type VideoTools struct {
	Dir     string // where ffmpeg and ffprobe go; FAMILYTV_FFMPEG_DIR points here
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
// is running.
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
	case "darwin/arm64":
		return "darwin-arm64"
	case "darwin/amd64":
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
		return errors.New("FamilyTV couldn't make a folder for FFmpeg")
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
	return nil
}

func fetchTool(ctx context.Context, client *http.Client, url, checksum, target string) error {
	if checksum == "" {
		return errors.New("FamilyTV has no checksum for this FFmpeg file")
	}
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}
	res, err := client.Do(req)
	if err != nil {
		return errors.New("FamilyTV couldn't download FFmpeg. Check this computer is online")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("FamilyTV couldn't download FFmpeg (the download site answered %d)", res.StatusCode)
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
		return errors.New("the FFmpeg download stopped partway. Try again")
	}
	if n > videoToolMaxBytes || hex.EncodeToString(sum.Sum(nil)) != checksum {
		return errors.New("the FFmpeg download didn't match the copy FamilyTV expects, so FamilyTV deleted it")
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
