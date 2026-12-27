package condition

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/carapace-sh/carapace"
)

func TestExecutable(t *testing.T) {
	binary := "myapp"
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}

	binDir := filepath.Join(t.TempDir(), "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(binDir, binary), []byte("#!/bin/sh"), 0o755); err != nil {
		t.Fatal(err)
	}

	c := carapace.Context{Env: []string{"PATH=" + binDir}}

	if !Executable("myapp")(c) {
		t.Fatal("expected myapp to be found in PATH")
	}
	if Executable("doesnotexist")(c) {
		t.Fatal("expected doesnotexist to not be found in PATH")
	}
}
