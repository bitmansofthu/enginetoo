//go:build linux

package enginedb

import (
	"os"
	"path/filepath"
	"strconv"

	"golang.org/x/sys/unix"
)

func openElsewhere(files ...string) int {
	var want []openFileID
	for _, f := range files {
		var st unix.Stat_t
		if err := unix.Stat(f, &st); err == nil {
			want = append(want, openFileID{dev: uint64(st.Dev), ino: uint64(st.Ino)})
		}
	}
	if len(want) == 0 {
		return 0
	}
	entries, err := readDirNames(procRoot)
	if err != nil {
		return 0
	}
	self := os.Getpid()
	for _, name := range entries {
		if name == "" || name[0] < '1' || name[0] > '9' {
			continue
		}
		pid, err := strconv.Atoi(name)
		if err != nil || pid <= 0 || pid == self {
			continue
		}
		fdDir, err := os.Open(filepath.Join(procRoot, name, "fd"))
		if err != nil {
			continue
		}
		fds, err := fdDir.Readdirnames(-1)
		if err != nil {
			_ = fdDir.Close()
			continue
		}
		dirFD := int(fdDir.Fd())
		for _, fd := range fds {
			var st unix.Stat_t
			if unix.Fstatat(dirFD, fd, &st, 0) != nil {
				continue
			}
			dev, ino := uint64(st.Dev), uint64(st.Ino)
			for _, w := range want {
				if dev == w.dev && ino == w.ino {
					_ = fdDir.Close()
					return pid
				}
			}
		}
		_ = fdDir.Close()
	}
	return 0
}
