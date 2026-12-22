//go:build unix

package state

import (
	"os"
	"strconv"
)

// baseCandidates lists the candidate environment variables for the
// runtime base in order: the XDG runtime directory first, the temp
// directory as fallback.
func baseCandidates() []string {
	return []string{"XDG_RUNTIME_DIR", "TMPDIR"}
}

// baseValid reports whether the given path is a real (non-symlinked)
// directory owned by the current user and not writable by group or
// others, so that no other local user can plant content below it.
func baseValid(dir string) bool {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || !ownedByCurrentUser(dir) || info.Mode().Perm()&0o022 != 0 {
		return false
	}
	return true
}

// uidNumber resolves the per-user scope: the real uid.
func uidNumber() string {
	return strconv.Itoa(os.Getuid())
}
