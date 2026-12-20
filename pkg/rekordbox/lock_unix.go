//go:build !windows

package rekordbox

import (
	"errors"
	"os"
	"syscall"
)

const (
	lockEX       = syscall.LOCK_EX
	lockSH       = syscall.LOCK_SH
	lockNB       = syscall.LOCK_NB
	lockUN       = syscall.LOCK_UN
	openNoFollow = syscall.O_NOFOLLOW
)

func flockErrIntr(err error) bool      { return errors.Is(err, syscall.EINTR) }
func flockErrWouldBlock(err error) bool { return errors.Is(err, syscall.EAGAIN) || errors.Is(err, syscall.EWOULDBLOCK) }

func lockFile(fd int, op int) error { return syscall.Flock(fd, op) }

func sameFileErrNoLink() error { return syscall.ENOENT }

func isErrNoLink(err error) bool { return errors.Is(err, syscall.ENOENT) }

func canKillProbe(pid int) bool { return pid > 0 && pid != os.Getpid() }
func killProbe(pid int) error   { return syscall.Kill(pid, 0) }
func isESRCH(err error) bool    { return errors.Is(err, syscall.ESRCH) }
