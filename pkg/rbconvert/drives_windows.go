//go:build windows

package rbconvert

import (
	"path/filepath"
	"strings"
)

func driveCandidates() []string {
	var roots []string
	for c := 'C'; c <= 'Z'; c++ {
		roots = append(roots, string(c)+`:\`)
	}
	return roots
}

func driveLabel(root string) string {
	return strings.TrimSuffix(filepath.Clean(root), "\\")
}
