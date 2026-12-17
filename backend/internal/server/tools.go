package server

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// toolPath finds ffmpeg or ffprobe: in MONTESSORI_FFMPEG_DIR, next to the
// Montessori program (so a computer download can carry its own copy), then on
// the PATH. It returns the bare name when none is found, so the command
// fails the usual way.
func toolPath(name string) string {
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	var dirs []string
	if dir := os.Getenv("MONTESSORI_FFMPEG_DIR"); dir != "" {
		dirs = append(dirs, dir)
	}
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Dir(exe), filepath.Join(filepath.Dir(exe), "ffmpeg"))
	}
	for _, dir := range dirs {
		candidate := filepath.Join(dir, name)
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
			return candidate
		}
	}
	if found, err := exec.LookPath(name); err == nil {
		return found
	}
	return name
}

// videoToolsMissing reports whether ffprobe or ffmpeg can't be found.
func videoToolsMissing() bool {
	for _, name := range []string{"ffprobe", "ffmpeg"} {
		if _, err := exec.LookPath(toolPath(name)); err != nil {
			return true
		}
	}
	return false
}
