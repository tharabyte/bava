package space

import (
	"path/filepath"
	"syscall"
)

// longBase is the last name of abs as the disk holds it: a short 8.3 name
// (`BAVA~1`) given for it reads as the long one (`.bava`).
func longBase(abs string) string {
	p, err := syscall.UTF16PtrFromString(abs)
	if err != nil {
		return filepath.Base(abs)
	}
	buf := make([]uint16, syscall.MAX_PATH)
	for {
		n, err := syscall.GetLongPathName(p, &buf[0], uint32(len(buf)))
		if err != nil || n == 0 {
			return filepath.Base(abs)
		}
		if n < uint32(len(buf)) {
			return filepath.Base(syscall.UTF16ToString(buf[:n]))
		}
		buf = make([]uint16, n)
	}
}
