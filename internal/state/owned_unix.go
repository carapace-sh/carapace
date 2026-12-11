//go:build unix

package state

import (
	"os"
	"syscall"
)

// ownedByCurrentUser reports whether the file belongs to the current user.
func ownedByCurrentUser(info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return false
	}
	return stat.Uid == uint32(os.Getuid())
}
