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
