//go:build !windows

package rbconvert

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

var removableFS = map[string]bool{
	"vfat":       true,
	"fat":        true,
	"msdos":      true,
	"exfat":      true,
	"ntfs":       true,
	"ntfs3":      true,
	"hfs":        true,
	"hfsplus":    true,
	"apfs":       true,
	"iso9660":    true,
	"udf":        true,
	"fuseblk":    true,
	"fuse.vfat":  true,
	"fuse.exfat": true,
}

func driveCandidates() []string {
	var roots []string
	add := func(p string) {
		if p != "" && p != "/" {
			roots = append(roots, p)
		}
	}

	// /proc/mounts lists actual mounted removable media on Linux.
	if f, err := os.Open("/proc/mounts"); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			fields := strings.Fields(sc.Text())
			if len(fields) < 3 {
				continue
			}
			mount, fstype := unescapeMount(fields[1]), fields[2]
			if !removableFS[fstype] || !underMediaDir(mount) {
				continue
			}
			add(mount)
		}
		_ = f.Close()
	}

	for _, pattern := range []string{
		"/Volumes/*",
		"/media/*/*",
		"/run/media/*/*",
		"/mnt/*",
	} {
		matches, _ := filepath.Glob(pattern)
		for _, m := range matches {
			add(m)
		}
	}
	return roots
}

func underMediaDir(p string) bool {
	for _, prefix := range []string{"/media/", "/run/media/", "/mnt/", "/Volumes/"} {
		if strings.HasPrefix(p, prefix) {
			return true
		}
	}
	return false
}

func unescapeMount(s string) string {
	s = strings.ReplaceAll(s, `\040`, " ")
	s = strings.ReplaceAll(s, `\011`, "\t")
	s = strings.ReplaceAll(s, `\012`, "\n")
	s = strings.ReplaceAll(s, `\134`, `\`)
	return s
}

func driveLabel(root string) string {
	return filepath.Base(filepath.Clean(root))
}
