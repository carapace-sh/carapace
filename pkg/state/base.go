package state

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/carapace-sh/carapace/internal/env"
)

// basePolicy lists the candidate environment variables for the
// runtime base in order.
var basePolicy = []string{"XDG_RUNTIME_DIR", "TMPDIR"}

// Base returns the runtime base for state directories: the first
// entry of basePolicy that is an absolute path to a real
// (non-symlinked) directory owned by the current user and not
// writable by group or others. CARAPACE_STATE_BASE overrides it for
// tests, but must still be an absolute, newline-free path — anything
// else disables state, so a broken override cannot end up in the
// generated snippets. Returns "" when nothing qualifies, so the
// state feature degrades to no state.
func Base() string {
	if override := os.Getenv(env.CARAPACE_STATE_BASE); override != "" {
		if filepath.IsAbs(override) && !strings.ContainsAny(override, "\n\r") {
			return override
		}
		return ""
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

// Uid returns the uid baked into the per-user scope of the state
// directory: CARAPACE_STATE_UID overrides it for tests, but must be
// numeric — anything else is ignored, so a crafted override cannot
// end up in the generated snippets.
// Resolving it at generation time (like Base) keeps the value out of
// the fragments' hot path and avoids platform-specific uid lookups
// inside the shell; when it is stale the fragments' mkdir guard fails
// and state degrades, like a stale base.
func Uid() string {
	if override := os.Getenv(env.CARAPACE_STATE_UID); isNumeric(override) {
		return override
	}
	return strconv.Itoa(os.Getuid())
}
