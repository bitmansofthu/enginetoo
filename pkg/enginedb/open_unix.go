//go:build !windows

package enginedb

import "syscall"

const openNoFollow = syscall.O_NOFOLLOW
