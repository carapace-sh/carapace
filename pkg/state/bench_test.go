//go:build unix

package state

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/carapace-sh/carapace/internal/env"
)

// benchLayout creates the expected carapace/state/<uid>/<pid> layout
// with a state file of the given size and returns the pid directory.
func benchLayout(b *testing.B, size int) string {
	b.Helper()
	dir := filepath.Join(b.TempDir(), "carapace", "state", "12345", "4321")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		b.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "data"), []byte(strings.Repeat("a", size)), 0o600); err != nil {
		b.Fatal(err)
	}
	return dir
}

// BenchmarkValue measures the guarded state file read for different
// file sizes up to the size cap.
func BenchmarkValue(b *testing.B) {
	for _, size := range []int{0, 1 << 10, 100 << 10, 1 << 20} {
		b.Run(fmt.Sprintf("%dB", size), func(b *testing.B) {
			b.Setenv(env.CARAPACE_STATE_DIR, benchLayout(b, size))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if size > 0 && Value("data") == "" {
					b.Fatal("empty value")
				}
			}
		})
	}
}

// BenchmarkGuards measures the layout and scope checks every read
// performs before touching the file system.
func BenchmarkGuards(b *testing.B) {
	dir := benchLayout(b, 0)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if !matchesLayout(dir) || !scopeReal(dir) {
			b.Fatal("guards rejected")
		}
	}
}

// pruneRoot creates the carapace/state/<uid> scope with the given
// number of per-pid directories and returns the uid directory.
func pruneRoot(b *testing.B, count int, stale bool) (string, string) {
	b.Helper()
	root := filepath.Join(b.TempDir(), "carapace", "state", "12345")
	if err := os.MkdirAll(root, 0o700); err != nil {
		b.Fatal(err)
	}
	own := filepath.Join(root, "4321")
	if err := os.MkdirAll(own, 0o700); err != nil {
		b.Fatal(err)
	}
	for i := 0; i < count; i++ {
		dir := filepath.Join(root, strconv.Itoa(10000+i))
		if err := os.Mkdir(dir, 0o700); err != nil {
			b.Fatal(err)
		}
		if stale {
			old := time.Now().Add(-2 * stateTTL)
			if err := os.Chtimes(dir, old, old); err != nil {
				b.Fatal(err)
			}
		}
	}
	return root, own
}

// BenchmarkPruneScan measures the sibling scan with staleness checks
// on directories that must not be removed.
func BenchmarkPruneScan(b *testing.B) {
	b.Setenv(env.CARAPACE_STATE_UID, "12345")
	for _, count := range []int{20, 100, 1000} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			root, own := pruneRoot(b, count, false)
			entries, err := os.ReadDir(root)
			if err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				pruneStateDirs(own, entries)
			}
		})
	}
}

// BenchmarkPruneRemove measures a full pruning pass removing stale
// per-pid directories. The pass destroys its fixture, so every
// iteration rebuilds it and only the removal is timed.
func BenchmarkPruneRemove(b *testing.B) {
	b.Setenv(env.CARAPACE_STATE_UID, "12345")
	for _, count := range []int{20, 100} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			var elapsed time.Duration
			for i := 0; i < b.N; i++ {
				root, own := pruneRoot(b, count, true)
				entries, err := os.ReadDir(root)
				if err != nil {
					b.Fatal(err)
				}
				start := time.Now()
				pruneStateDirs(own, entries)
				elapsed += time.Since(start)
			}
			b.ReportMetric(float64(elapsed.Nanoseconds())/float64(b.N*count), "ns/dir")
		})
	}
}
