//go:build windows

package state

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/carapace-sh/carapace/internal/env"
)

func TestBase(t *testing.T) {
	clean := filepath.ToSlash(t.TempDir())

	t.Run("override", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, `C:\somewhere\over\the\rainbow`)
		for _, name := range []string{"LOCALAPPDATA", "TEMP", "TMP"} {
			t.Setenv(name, "")
		}
		if got := Base(); got != "C:/somewhere/over/the/rainbow" {
			t.Errorf("got %v", got)
		}
	})

	t.Run("override-relative", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, "relative/path")
		for _, name := range []string{"LOCALAPPDATA", "TEMP", "TMP"} {
			t.Setenv(name, "")
		}
		if got := Base(); got != "" {
			t.Errorf("got %v", got)
		}
	})

	t.Run("override-newline", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, "C:/somewhere\nover")
		for _, name := range []string{"LOCALAPPDATA", "TEMP", "TMP"} {
			t.Setenv(name, "")
		}
		if got := Base(); got != "" {
			t.Errorf("got %v", got)
		}
	})

	t.Run("localappdata", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, "")
		t.Setenv("TEMP", "")
		t.Setenv("TMP", "")
		t.Setenv("LOCALAPPDATA", clean)
		if got := Base(); got != clean {
			t.Errorf("got %v", got)
		}
	})

	t.Run("temp-fallback", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, "")
		t.Setenv("LOCALAPPDATA", "")
		fallback := filepath.ToSlash(t.TempDir())
		t.Setenv("TEMP", fallback)
		if got := Base(); got != fallback {
			t.Errorf("got %v", got)
		}
	})

	t.Run("unset", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, "")
		for _, name := range []string{"LOCALAPPDATA", "TEMP", "TMP"} {
			t.Setenv(name, "")
		}
		if got := Base(); got != "" {
			t.Errorf("got %v", got)
		}
	})

	t.Run("missing", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, "")
		t.Setenv("TEMP", "")
		t.Setenv("TMP", "")
		t.Setenv("LOCALAPPDATA", filepath.Join(t.TempDir(), "missing"))
		if got := Base(); got != "" {
			t.Errorf("got %v", got)
		}
	})

	t.Run("relative-candidate", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, "")
		t.Setenv("TEMP", "")
		t.Setenv("TMP", "")
		t.Setenv("LOCALAPPDATA", "relative/path")
		if got := Base(); got != "" {
			t.Errorf("got %v", got)
		}
	})

	t.Run("newline", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_BASE, "")
		t.Setenv("TEMP", "")
		t.Setenv("TMP", "")
		t.Setenv("LOCALAPPDATA", t.TempDir()+"\nX")
		if got := Base(); got != "" {
			t.Errorf("got %v", got)
		}
	})

	t.Run("owned", func(t *testing.T) {
		if !ownedByCurrentUser(clean) {
			t.Errorf("expected the temp dir to be owned by the current user")
		}
	})
}

func TestUid(t *testing.T) {
	t.Run("override", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_UID, "12345")
		if got := Uid(); got != "12345" {
			t.Errorf("got %v", got)
		}
	})

	t.Run("override-numeric-only", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_UID, `1000"; touch C:/pwned; echo "`)
		if got := Uid(); got != uidNumber() {
			t.Errorf("got %v", got)
		}
	})

	t.Run("override-signed", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_UID, "+5")
		if got := Uid(); got != uidNumber() {
			t.Errorf("got %v", got)
		}
	})

	t.Run("unset", func(t *testing.T) {
		t.Setenv(env.CARAPACE_STATE_UID, "")
		uid := uidNumber()
		if uid == "" || !isNumeric(uid) {
			t.Fatalf("expected a numeric uid from the user SID, got %q", uid)
		}
		if got := Uid(); got != uid {
			t.Errorf("expected a stable uid, got %v want %v", got, uid)
		}
	})
}

func TestNushellFragmentHasNoChmod(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE_BASE, "C:/somewhere")
	t.Setenv(env.CARAPACE_STATE_UID, "")
	fragment, err := Snippet("nushell", `'ran' | save -f ($carapace_state | path join "marker")`)
	if err != nil {
		t.Fatal(err)
	}
	if fragment == "" {
		t.Fatal("expected fragment")
	}
	if strings.Contains(fragment, "chmod") {
		t.Errorf("unexpected chmod on windows: %v", fragment)
	}
	if !strings.Contains(fragment, `C:/somewhere`) {
		t.Errorf("expected the slash-normalized base, got %v", fragment)
	}
}

func TestWritableByOthers(t *testing.T) {
	if writableByOthers(t.TempDir()) {
		t.Errorf("expected a per-user temp dir to be writable by the current user only")
	}
	if !trustedSid(systemSid()) || !trustedSid(administratorsSid()) {
		t.Errorf("expected SYSTEM and administrators to be trusted")
	}
	if trustedSid(nil) {
		t.Errorf("expected nil SID to be untrusted")
	}
}
