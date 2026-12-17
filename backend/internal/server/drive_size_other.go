//go:build !linux && !darwin

package server

// driveSize is unknown here, so the picker just leaves the size out.
func driveSize(string) uint64 { return 0 }
