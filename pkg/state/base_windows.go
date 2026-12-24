//go:build windows

package state

import (
	"hash/fnv"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// baseCandidates lists the candidate environment variables for the
// runtime base in order: the per-user application data directory
// first, the per-user temp directories as fallback.
func baseCandidates() []string {
	return []string{"LOCALAPPDATA", "TEMP", "TMP"}
}

// baseValid reports whether the given path is a real (non-symlinked)
// directory owned by the current user and not writable by other
// users, so that no other local user can plant content below it.
func baseValid(dir string) bool {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || !ownedByCurrentUser(dir) || writableByOthers(dir) {
		return false
	}
	return true
}

// writableByOthers reports whether the DACL of the given path grants
// write access to a user other than the current user, SYSTEM, or the
// administrators. Access-denied entries and CREATOR_OWNER entries
// (they only apply to child creation) are ignored; when the DACL
// cannot be read, the path is treated as writable, as the validation
// must not accept what it cannot verify.
func writableByOthers(path string) bool {
	sd, err := windows.GetNamedSecurityInfo(filepath.Clean(path), windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return true
	}
	dacl, _, err := sd.DACL()
	if err != nil {
		return true
	}
	if dacl == nil {
		return true // no DACL means everyone has full access
	}
	writeMask := uint32(windows.FILE_WRITE_DATA | windows.FILE_APPEND_DATA | windows.WRITE_DAC | windows.WRITE_OWNER | windows.DELETE | windows.GENERIC_WRITE)
	for _, ace := range allowedAces(dacl) {
		if ace.mask&writeMask == 0 {
			continue
		}
		if trustedSid(ace.sid) {
			continue
		}
		return true
	}
	return false
}

// trustedSid reports whether the SID belongs to the current user, to
// SYSTEM, or to the administrators, the counterparts of the current
// user and root on unix.
func trustedSid(sid *windows.SID) bool {
	if sid == nil {
		return false
	}
	current := currentUserSid()
	if current != nil && windows.EqualSid(sid, current) {
		return true
	}
	for _, wellKnown := range []*windows.SID{systemSid(), administratorsSid()} {
		if wellKnown != nil && windows.EqualSid(sid, wellKnown) {
			return true
		}
	}
	return false
}

var systemSid = sync.OnceValue(func() *windows.SID {
	sid, err := windows.StringToSid("S-1-5-18")
	if err != nil {
		return nil
	}
	return sid
})

var administratorsSid = sync.OnceValue(func() *windows.SID {
	sid, err := windows.StringToSid("S-1-5-32-544")
	if err != nil {
		return nil
	}
	return sid
})

// ace is a flattened ACCESS_ALLOWED_ACE: the granted mask and the SID
// it grants it to.
type ace struct {
	mask uint32
	sid  *windows.SID
}

// allowedAces returns the access-allowed entries of the ACL. The ACEs
// follow the fixed-size ACL header and are walked raw, as the
// ACL record is only exposed as an opaque structure.
func allowedAces(dacl *windows.ACL) []ace {
	result := make([]ace, 0, dacl.AceCount)
	header := (*windows.ACE_HEADER)(unsafe.Add(unsafe.Pointer(dacl), unsafe.Sizeof(*dacl)))
	for i := 0; i < int(dacl.AceCount); i++ {
		if uintptr(header.AceSize) < unsafe.Sizeof(*header) {
			break // malformed entry: stop the walk instead of looping
		}
		if header.AceType == windows.ACCESS_ALLOWED_ACE_TYPE {
			allowed := (*windows.ACCESS_ALLOWED_ACE)(unsafe.Pointer(header))
			result = append(result, ace{
				mask: uint32(allowed.Mask),
				sid:  (*windows.SID)(unsafe.Pointer(&allowed.SidStart)),
			})
		}
		header = (*windows.ACE_HEADER)(unsafe.Add(unsafe.Pointer(header), uintptr(header.AceSize)))
	}
	return result
}

// uidNumber resolves the per-user scope: a stable numeric hash of the
// user SID, so that users are unlikely to collide with each other (the
// base
// itself is per-user, so this is a second fence rather than the
// primary one). A per-user scope is required to be numeric, as the
// layout and pruning checks match digits only.
func uidNumber() string {
	sid := currentUserSid()
	if sid == nil {
		return ""
	}
	h := fnv.New64a()
	if _, err := h.Write([]byte(sid.String())); err != nil {
		return ""
	}
	return strconv.FormatUint(h.Sum64(), 10)
}
