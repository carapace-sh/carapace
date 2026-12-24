//go:build !unix && !windows

package state

// baseCandidates returns no candidate environment variables, so that
// the state feature degrades to no state on unsupported platforms.
func baseCandidates() []string { return nil }

// baseValid never accepts a base on unsupported platforms.
func baseValid(string) bool { return false }

// uidNumber returns no per-user scope on unsupported platforms.
func uidNumber() string { return "" }
