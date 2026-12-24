//go:build !unix && !windows

package state

// ownedByCurrentUser reports whether the file belongs to the current
// user. As the state feature is only supported on unix and windows,
// other platforms are skipped.
func ownedByCurrentUser(string) bool { return false }
