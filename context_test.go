package carapace

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func wd(s string) string {
	if wd, _ := os.Getwd(); s != "" {
		return filepath.ToSlash(wd) + "/" + s
	} else {
		return filepath.ToSlash(wd)
	}
}

func home(s string) string {
	if hd, _ := os.UserHomeDir(); s != "" {
		return filepath.ToSlash(hd) + "/" + s
	} else {
		return filepath.ToSlash(hd)
	}
}

// root resolves the home directory of the root user as it differs per os (e.g. `/root` on linux, `/var/root` on darwin)
func root(s string) string {
	if rh, err := expandHome("~root/"); err == nil {
		return strings.TrimSuffix(filepath.ToSlash(rh), "/") + s
	}
	panic("failed to resolve root home directory")
}

func parent(s string) string {
	if s != "" {
		return strings.TrimSuffix(filepath.ToSlash(filepath.Dir(wd(""))), "/") + "/" + s
	}
	return strings.TrimSuffix(filepath.ToSlash(filepath.Dir(wd(""))), "/") + "/"
}

func TestContextAbs(t *testing.T) {
	testCases := []struct {
		Dir      string
		Path     string
		Expected string
	}{
		{"/", "file", "/file"},
		{"", "file", wd("file")},
		{"", "../", parent("")},
		{"", "../file", parent("file")},
		{"", "~/file", home("file")},
		{"", "~root", root("")},
		{"", "~root/", root("") + "/"},
		{"", "~root/file", root("/file")},
		{"/dir", "~root/file", root("/file")},
		{"/", "~/file", home("file")},
		{"/", "file", "/file"},
		{"/dir", "file", "/dir/file"},
		{"/dir", "./.file", "/dir/.file"},
		{"", "/dir/", "/dir/"},
		{"/dir/", "", "/dir/"},
		{"~/", "file", home("file")},
		{"", "/", "/"},
		{"", ".hidden", wd(".hidden")},
		{"", "./", wd("") + "/"},
		{"", "", wd("") + "/"},
		{"", ".", wd("") + "/" + "."},
		{"", "~", home("")},
		{"", "~/file", home("file")},
	}

	for _, tc := range testCases {
		// windows resolves a POSIX root relative to the current drive (e.g. `/dir` -> `D:/dir`)
		// so the UNIX-only expectations don't apply; other users' home directories are not expanded either
		if runtime.GOOS == "windows" && (strings.HasPrefix(tc.Expected, "/") || strings.HasPrefix(tc.Path, "~root")) {
			continue
		}
		actual, err := Context{Dir: tc.Dir}.Abs(tc.Path)
		if err != nil {
			t.Error(err.Error())
		}
		if tc.Expected != actual {
			t.Errorf("context: '%v' arg: '%v' expected: '%v' was: '%v'", tc.Dir, tc.Path, tc.Expected, actual)
		}
	}
}

func TestEnv(t *testing.T) {
	c := Context{}
	if c.Getenv("example") != "" {
		t.Fail()
	}
	if v, exist := c.LookupEnv("example"); v != "" || exist {
		t.Fail()
	}

	c.Setenv("example", "value")
	if c.Getenv("example") != "value" {
		t.Fail()
	}
	if v, exist := c.LookupEnv("example"); v != "value" || !exist {
		t.Fail()
	}

	c.Setenv("example", "newvalue")
	if c.Getenv("example") != "newvalue" {
		t.Fail()
	}
	if v, exist := c.LookupEnv("example"); v != "newvalue" || !exist {
		t.Fail()
	}
}

func TestEnvsubst(t *testing.T) {
	c := Context{}
	c.Setenv("REPLACE", "me")
	for s, expected := range map[string]string{
		"BEFORE${REPLACE}AFTER":  "BEFOREmeAFTER",
		"BEFORE${!REPLACE}AFTER": "BEFORE${REPLACE}AFTER",

		"BEFORE${REPLACE:-default}AFTER":  "BEFOREmeAFTER",
		"BEFORE${!REPLACE:-default}AFTER": "BEFORE${REPLACE:-default}AFTER",

		"BEFORE${REPLACE/me/you}AFTER":  "BEFOREyouAFTER",
		"BEFORE${!REPLACE/me/you}AFTER": "BEFORE${REPLACE/me/you}AFTER",

		// TODO support curly brackets
		// "BEFORE${REPLACE/me/with\\}curly}AFTER":  "BEFOREwith}curlyAFTER",
		// "BEFORE${!REPLACE/me/with\\}curly}AFTER": "BEFORE${REPLACE/me/with\\}curly}AFTER",

		"BEFORE${UNSET:-default}AFTER":  "BEFOREdefaultAFTER",
		"BEFORE${!UNSET:-default}AFTER": "BEFORE${UNSET:-default}AFTER",
	} {
		t.Run(s, func(t *testing.T) {
			actual, err := c.Envsubst(s)
			if err != nil {
				t.Fatal(err)
			}
			if actual != expected {
				t.Fatalf("invalid replacement\nexpected: %#v\nactual  : %#v", expected, actual)
			}
		})
	}
}
func TestLookPath(t *testing.T) {
	binary := "myapp"
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}

	tmpDir := t.TempDir()
	binDir := filepath.Join(tmpDir, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	myapp := filepath.Join(binDir, binary)
	if err := os.WriteFile(myapp, []byte("#!/bin/sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	local := filepath.Join(tmpDir, binary)
	if err := os.WriteFile(local, []byte("#!/bin/sh"), 0o755); err != nil {
		t.Fatal(err)
	}

	cases := map[string]struct {
		dir      string
		env      []string
		file     string
		expected string
	}{
		"absolute":           {file: myapp, expected: myapp},
		"from PATH":          {dir: tmpDir, env: []string{"PATH=" + binDir}, file: binary, expected: myapp},
		"relative PATH":      {dir: tmpDir, env: []string{"PATH=."}, file: binary, expected: local},
		"relative PATH dir":  {dir: tmpDir, env: []string{"PATH=bin"}, file: binary, expected: myapp},
		"relative file":      {dir: tmpDir, file: "./" + binary, expected: local},
		"not found":          {dir: tmpDir, env: []string{"PATH=" + binDir}, file: "doesnotexist"},
		"empty PATH":         {dir: tmpDir, env: []string{"PATH="}, file: binary},
		"PATH outside":       {dir: tmpDir, env: []string{"PATH=/nonexistent"}, file: binary},
		"file in slash form": {file: binDir + "/" + binary, expected: binDir + "/" + binary},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			c := Context{Dir: tc.dir}
			for _, e := range tc.env {
				key, value, _ := strings.Cut(e, "=")
				c.Setenv(key, value)
			}

			actual, err := c.LookPath(tc.file)
			if tc.expected == "" {
				if err == nil {
					t.Fatalf("expected error, got %v", actual)
				}
				if !errors.Is(err, exec.ErrNotFound) {
					t.Fatalf("expected exec.ErrNotFound, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if actual != tc.expected {
				t.Fatalf("expected %v, got %v", tc.expected, actual)
			}
		})
	}
}

func TestLookPathNotExecutable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("regular files are always executable on Windows")
	}
	plain := filepath.Join(t.TempDir(), "plain")
	if err := os.WriteFile(plain, []byte("#!/bin/sh"), 0o644); err != nil {
		t.Fatal(err)
	}

	c := Context{}
	if _, err := c.LookPath(plain); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("expected os.ErrPermission, got %v", err)
	}
}

func TestLookPathWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("windows only")
	}

	tmpDir := t.TempDir()
	binDir := filepath.Join(tmpDir, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	myapp := filepath.Join(binDir, "myapp.foo")
	if err := os.WriteFile(myapp, []byte("rem"), 0o644); err != nil {
		t.Fatal(err)
	}

	vol := filepath.VolumeName(tmpDir)
	if vol == "" {
		t.Skip("no volume name")
	}

	c := Context{Dir: tmpDir}
	c.Setenv("PATH", binDir)
	c.Setenv("PATHEXT", "foo")

	t.Run("PATHEXT", func(t *testing.T) {
		actual, err := c.LookPath("myapp")
		if err != nil {
			t.Fatal(err)
		}
		if actual != myapp {
			t.Fatalf("expected %v, got %v", myapp, actual)
		}
	})

	t.Run("drive-relative explicit path", func(t *testing.T) {
		actual, err := c.LookPath(vol + "bin/myapp.foo")
		if err != nil {
			t.Fatal(err)
		}
		if actual != myapp {
			t.Fatalf("expected %v, got %v", myapp, actual)
		}
	})
}
