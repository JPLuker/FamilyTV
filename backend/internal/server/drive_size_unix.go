//go:build linux || darwin

package server

import "syscall"

// driveSize is the size of the disk that holds path, in bytes, or 0.
func driveSize(path string) uint64 {
	var st syscall.Statfs_t
	if syscall.Statfs(path, &st) != nil {
		return 0
	}
	return st.Blocks * uint64(st.Bsize)
}
