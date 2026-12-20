//go:build unix

package state

import (
	"slices"
	"strings"
	"testing"

	"github.com/carapace-sh/carapace/internal/env"
)

func TestSelectedUnset(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE, "")
	items, err := Selected("zsh")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 0 {
		t.Fatalf("got %v", items)
	}
}

func TestSelectedAll(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE, "all")
	items, err := Selected("zsh")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{NamedDirectories, Aliases, Builtins, Functions, Jobs, Variables}
	if len(items) != len(want) {
		t.Fatalf("got %v want %v", items, want)
	}
	for i := range want {
		if items[i] != want[i] {
			t.Fatalf("got %v want %v", items, want)
		}
	}
}

func TestSelectedAllElvish(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE, "all")
	items, err := Selected("elvish")
	if err != nil {
		t.Fatal(err)
	}
	// elvish provides everything but named directories; its
	// runtime:context producers degrade to builtins-only upstream.
	want := []string{Aliases, Builtins, Functions, Jobs, Variables}
	if len(items) != len(want) {
		t.Fatalf("got %v want %v", items, want)
	}
	for i := range want {
		if items[i] != want[i] {
			t.Fatalf("got %v want %v", items, want)
		}
	}
}

func TestSelectedAllExcludesExpensive(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE, "all")
	items, err := Selected("fish")
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(items, Aliases) {
		t.Fatalf("expensive item included in all: %v", items)
	}
	if len(items) != 4 {
		t.Fatalf("got %v", items)
	}
}

func TestSelectedExplicitExpensive(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE, "aliases")
	items, err := Selected("fish")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0] != Aliases {
		t.Fatalf("got %v", items)
	}
}

func TestSelectedList(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE, " aliases , jobs ")
	items, err := Selected("bash")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0] != Aliases || items[1] != Jobs {
		t.Fatalf("got %v", items)
	}
}

func TestSelectedUnknownItem(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE, "aliases,hashdirs")
	if _, err := Selected("bash"); err == nil {
		t.Fatal("expected error for item the shell does not provide")
	}
}

func TestSelectedEmptyItem(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE, "aliases,,jobs")
	if _, err := Selected("bash"); err == nil {
		t.Fatal("expected error for empty item")
	}
}

func TestSelectedAllTrimmed(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE, " all ")
	items, err := Selected("bash")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(items, Aliases) {
		t.Fatalf("got %v", items)
	}
}

func TestSelectedDuplicates(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE, "aliases,aliases,jobs")
	items, err := Selected("bash")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("got %v", items)
	}
}

func TestSetupSelectedUnset(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE, "")
	t.Setenv(env.CARAPACE_STATE_BASE, "/run/user/1000")
	fragment, err := SetupSelected("zsh")
	if err != nil {
		t.Fatal(err)
	}
	if fragment != "" {
		t.Fatalf("got %v", fragment)
	}
}

func TestSetupSelectedAll(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE, "all")
	t.Setenv(env.CARAPACE_STATE_BASE, "/run/user/1000")
	fragment, err := SetupSelected("zsh")
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range []string{NamedDirectories, Aliases, Builtins, Functions, Jobs, Variables} {
		if !strings.Contains(fragment, item) {
			t.Errorf("fragment missing %v", item)
		}
	}
}

func TestSetupSelectedNoBase(t *testing.T) {
	t.Setenv(env.CARAPACE_STATE, "all")
	t.Setenv(env.CARAPACE_STATE_BASE, "")
	t.Setenv("XDG_RUNTIME_DIR", "")
	t.Setenv("TMPDIR", "")
	fragment, err := SetupSelected("zsh")
	if err != nil {
		t.Fatal(err)
	}
	if fragment != "" {
		t.Fatalf("got %v", fragment)
	}
}
