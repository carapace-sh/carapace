//go:build windows

package state

import (
	"path/filepath"
	"sync"

	"golang.org/x/sys/windows"
)

// ownedByCurrentUser reports whether the file belongs to the current
// user, so that only same-user processes are trusted around it.
func ownedByCurrentUser(path string) bool {
	sd, err := windows.GetNamedSecurityInfo(filepath.Clean(path), windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		return false
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil {
		return false
	}
	current := currentUserSid()
	if current == nil {
		return false
	}
	return windows.EqualSid(owner, current)
}

// currentUserSid resolves the user SID of the current process token once.
var currentUserSid = sync.OnceValue(func() *windows.SID {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil
	}
	return user.User.Sid
})
