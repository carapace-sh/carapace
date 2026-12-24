package state

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/carapace-sh/carapace/internal/env"
)

// Base returns the runtime base for state directories: the first
// entry of the platform base candidates that is an absolute path to a
// real (non-symlinked) directory owned by the current user and not
// writable by other users. CARAPACE_STATE_BASE overrides it for
// tests, but must still be an absolute, newline-free path — anything
// else disables state, so a broken override cannot end up in the
// generated snippets. The returned path uses forward slashes. Returns
// "" when nothing qualifies, so the state feature degrades to no state.
func Base() string {
	if override := os.Getenv(env.CARAPACE_STATE_BASE); override != "" {
		if filepath.IsAbs(override) && !strings.ContainsAny(override, "\n\r") {
			return filepath.ToSlash(override)
		}
		return ""
	}
	for _, name := range baseCandidates() {
		dir := os.Getenv(name)
		if dir == "" || !filepath.IsAbs(dir) || strings.ContainsAny(dir, "\n\r") || !baseValid(dir) {
			continue
		}
		return filepath.ToSlash(dir)
	}
	return ""
}

// Uid returns the uid baked into the per-user scope of the state
// directory: CARAPACE_STATE_UID overrides it for tests, but must be
// numeric — anything else is ignored, so a crafted override cannot
// end up in the generated snippets.
// Resolving it at generation time (like Base) keeps the value out of
// the fragments' hot path and avoids platform-specific uid lookups
// inside the shell; when it is stale the fragments' mkdir guard fails
// and state degrades, like a stale base.
// An empty value is returned on platforms without a per-user scope,
// so that the state feature degrades to no state.
func Uid() string {
	if override := os.Getenv(env.CARAPACE_STATE_UID); isNumeric(override) {
		return override
	}
	return uidNumber()
}
