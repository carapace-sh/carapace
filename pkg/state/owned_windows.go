//go:build windows

package state

import (
	"path/filepath"
	"sync"

	"golang.org/x/sys/windows"
)

// ownedByCurrentUser reports whether the file belongs to the current
// user, so that only same-user processes are trusted around it.
// Members of the administrators group create objects owned by the
// administrators group (the Windows default-owner policy), so a group
// owner counts as owned as well: only a process of that member could
// have created it, and other members are trusted anyway.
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
	if current != nil && windows.EqualSid(owner, current) {
		return true
	}
	admins := administratorsSid()
	return admins != nil && windows.EqualSid(owner, admins) && currentUserIsAdministrator()
}

// currentUserIsAdministrator reports whether the process token contains
// the administrators group with any attribute (including the deny-only
// attribute of a filtered token), so that an object owned by that group
// was created by a process of the current user.
var currentUserIsAdministrator = sync.OnceValue(func() bool {
	admins := administratorsSid()
	if admins == nil {
		return false
	}
	groups, err := windows.GetCurrentProcessToken().GetTokenGroups()
	if err != nil {
		return false
	}
	for _, group := range groups.AllGroups() {
		if windows.EqualSid(group.Sid, admins) {
			return true
		}
	}
	return false
})

// currentUserSid resolves the user SID of the current process token once.
var currentUserSid = sync.OnceValue(func() *windows.SID {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil
	}
	return user.User.Sid
})
