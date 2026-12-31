//go:build !windows

package enginedb

import (
	"os"
	"syscall"
)

func fileNlink(fi os.FileInfo) (uint64, bool) {
	s, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return uint64(s.Nlink), true
}

// readOnlyMount reports whether the filesystem holding path is mounted read-only (ST_RDONLY).
func readOnlyMount(path string) (bool, error) {
	var fs syscall.Statfs_t
	if err := syscall.Statfs(path, &fs); err != nil {
		return false, err
	}
	return fs.Flags&1 != 0, nil
}
