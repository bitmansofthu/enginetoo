//go:build windows

package rekordbox

import "errors"

const (
	lockEX       = 0x2
	lockSH       = 0x1
	lockNB       = 0x4
	lockUN       = 0x8
	openNoFollow = 0
)

func flockErrIntr(err error) bool       { return false }
func flockErrWouldBlock(err error) bool { return false }

func lockFile(fd int, op int) error { return nil }

func canKillProbe(pid int) bool { return false }
func killProbe(pid int) error   { return errors.New("unsupported") }
func isESRCH(err error) bool    { return false }
