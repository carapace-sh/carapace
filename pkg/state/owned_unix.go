//go:build unix

package state

import (
	"os"
	"syscall"
)

// ownedByCurrentUser reports whether the file belongs to the current
// user, so that only same-user processes are trusted around it.
func ownedByCurrentUser(path string) bool {
	info, err := os.Lstat(path)
	if err != nil {
		return false
	}
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return false
	}
	return stat.Uid == uint32(os.Getuid())
}
