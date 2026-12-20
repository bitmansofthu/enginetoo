//go:build windows

package rekordbox

import (
	"os"

	"golang.org/x/sys/windows"
)

func freeBytesForDir(dir string) (uint64, error) {
	var free uint64
	p, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return 0, err
	}
	if err := windows.GetDiskFreeSpaceEx(p, &free, nil, nil); err != nil {
		return 0, err
	}
	return free, nil
}

func fileUID(fi os.FileInfo) (int, bool) { return 0, false }
func currentUID() int                     { return -1 }
