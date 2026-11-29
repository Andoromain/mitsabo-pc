//go:build !windows

package bench

import (
	"os"
	"syscall"
)

func openDirect(path string, create bool) (*os.File, bool, error) {
	flag := os.O_RDWR | os.O_SYNC
	if create {
		flag |= os.O_CREATE
	}
	f, err := os.OpenFile(path, flag, 0o600)
	return f, false, err
}

func freeBytes(dir string) (uint64, bool) {
	var st syscall.Statfs_t
	if syscall.Statfs(dir, &st) != nil {
		return 0, false
	}
	return st.Bavail * uint64(st.Bsize), true
}
