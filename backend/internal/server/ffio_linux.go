package server

import (
	"os"
	"os/exec"
	"strconv"
)

// ffFiles hands already-open files to ffmpeg as /proc/self/fd paths, so the
// tool reads exactly the file Montessori checked.
func ffFiles(cmd *exec.Cmd, files ...*os.File) []string {
	cmd.ExtraFiles = files
	args := make([]string, len(files))
	for i := range files {
		args[i] = "/proc/self/fd/" + strconv.Itoa(3+i)
	}
	return args
}

// A compatibility copy is an unnamed file that disappears with its last handle.
func newConversionFile() (*os.File, error) {
	f, err := os.CreateTemp("", "montessori-play-*.mp4")
	if err != nil {
		return nil, err
	}
	if err = os.Remove(f.Name()); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func reopenConversion(f *os.File) (*os.File, error) {
	return os.Open("/proc/self/fd/" + strconv.Itoa(int(f.Fd())))
}

func dropConversion(f *os.File) { f.Close() }
