package state

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/carapace-sh/carapace/internal/env"
)

// basePolicy lists the candidate environment variables for the
// runtime base in order.
var basePolicy = []string{"XDG_RUNTIME_DIR", "TMPDIR"}

// Base returns the runtime base for state directories: the first
// entry of basePolicy that is an absolute path to a real
// (non-symlinked) directory owned by the current user and not
// writable by group or others. CARAPACE_STATE_BASE overrides it
// verbatim for tests. Returns "" when nothing qualifies, so the
// state feature degrades to no state.
func Base() string {
	if override := os.Getenv(env.CARAPACE_STATE_BASE); override != "" {
		return override
	}
	for _, name := range basePolicy {
		dir := os.Getenv(name)
		if dir == "" || !filepath.IsAbs(dir) || strings.ContainsAny(dir, "\n\r") || !baseValid(dir) {
			continue
		}
		return dir
	}
	return ""
}

// baseValid reports whether the given path is a real (non-symlinked)
// directory owned by the current user and not writable by group or
// others, so that no other local user can plant content below it.
func baseValid(dir string) bool {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || !ownedByCurrentUser(info) || info.Mode().Perm()&0o022 != 0 {
		return false
	}
	return true
}
