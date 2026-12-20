package enginedb

// While Engine has a library open no other process may write its m.db
// (CONTRIBUTING.md): Engine 5.3's connection pool and an outside writer have
// produced SQLITE_CORRUPT, after which Engine deletes m.db. Writes asked for
// from the Web Console while the drive is in use are queued in the library
// (pending.go) and applied by engine-guardian before Engine next opens it
// (BH-GC2-1, BH-GC1-3).

import (
	"errors"
	"os"
	"path/filepath"
)

// procRoot is /proc; tests point it at a tree of their own.
var procRoot = "/proc"

// ErrLibraryInUse: another process (Engine) has the library open.
var ErrLibraryInUse = errors.New("Engine has this drive's library open")

type openFileID struct {
	dev uint64
	ino uint64
}

func readDirNames(path string) ([]string, error) {
	d, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	names, err := d.Readdirnames(-1)
	_ = d.Close()
	return names, err
}

// OpenElsewhere returns the pid of a process other than this one that holds one
// of files open, or 0. Files that do not exist are skipped.
func OpenElsewhere(files ...string) int { return openElsewhere(files...) }

// LibraryInUse reports whether a process other than this one has the drive's
// m.db open. root is the folder that holds "Engine Library".
func LibraryInUse(root string) bool {
	return OpenElsewhere(filepath.Join(root, "Engine Library", "Database2", "m.db")) != 0
}
