//go:build !linux

package enginedb

func openElsewhere(files ...string) int { return 0 }
