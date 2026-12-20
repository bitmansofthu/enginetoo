//go:build !windows

package rekordbox

import (
	"os"
	"syscall"
)

func freeBytesForDir(dir string) (uint64, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(dir, &st); err != nil {
		return 0, err
	}
	return st.Bavail * uint64(st.Bsize), nil
}

func fileUID(fi os.FileInfo) (int, bool) {
	s, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return int(s.Uid), true
}

func currentUID() int { return os.Geteuid() }
