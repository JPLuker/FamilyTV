//go:build !linux

package server

import (
	"os"
	"os/exec"
)

// On Windows and macOS there is no /proc, so ffmpeg opens the same file by
// its full path. Montessori still opened and checked the file first.
func ffFiles(_ *exec.Cmd, files ...*os.File) []string {
	args := make([]string, len(files))
	for i, f := range files {
		args[i] = f.Name()
	}
	return args
}

// A compatibility copy keeps its temporary name so it can be opened again,
// and is deleted when a newer copy replaces it.
func newConversionFile() (*os.File, error) {
	return os.CreateTemp("", "montessori-play-*.mp4")
}

func reopenConversion(f *os.File) (*os.File, error) { return os.Open(f.Name()) }

func dropConversion(f *os.File) {
	f.Close()
	os.Remove(f.Name())
}
