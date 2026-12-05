//go:build !darwin && !linux

package store

// copyAttributes copies nothing here: on Windows the replace keeps the
// file's streams and attributes itself.
func copyAttributes(from, to string) {}
