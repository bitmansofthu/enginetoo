//go:build windows

package rbstate

import (
	"os"

	"golang.org/x/sys/windows"
)

const noFollowFlag = 0

func diskFree(path string) (int64, error) {
	var free uint64
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	if err := windows.GetDiskFreeSpaceEx(p, &free, nil, nil); err != nil {
		return 0, err
	}
	return int64(free), nil
}

func fsType(mount string) (int64, bool) { return 0, false }

func fileNlink(fi os.FileInfo) (uint64, bool) { return 0, false }
