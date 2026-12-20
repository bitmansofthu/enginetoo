//go:build windows

package enginedb

import "os"

func fileNlink(fi os.FileInfo) (uint64, bool) { return 0, false }
