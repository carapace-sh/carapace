//go:build !unix

package state

import "os"

// ownedByCurrentUser reports whether the file belongs to the current user.
// As state directories only exist on unix, other platforms are skipped.
func ownedByCurrentUser(os.FileInfo) bool { return false }
