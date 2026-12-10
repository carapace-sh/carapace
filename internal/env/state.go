package env

import (
	"io"
	"os"
	"path/filepath"
)

const maxStateBytes = 1 << 20 // 1 MiB per state file

// stateValue returns the content of a state file from the directory
// provided by the calling shell through CARAPACE_SHELL_STATE.
// Only absolute paths pointing to a regular file below the size cap are used,
// so that a tampered value cannot cause arbitrary file reads.
func stateValue(name string) string {
	dir := os.Getenv(CARAPACE_SHELL_STATE)
	if dir == "" || !filepath.IsAbs(dir) {
		return ""
	}

	root, err := os.OpenRoot(filepath.Clean(dir))
	if err != nil {
		return ""
	}
	defer func() { _ = root.Close() }()

	f, err := root.Open(name)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()

	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxStateBytes {
		return ""
	}

	content, err := io.ReadAll(io.LimitReader(f, maxStateBytes))
	if err != nil {
		return ""
	}
	return string(content)
}
