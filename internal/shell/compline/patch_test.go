package compline

import (
	"reflect"
	"testing"

	"github.com/carapace-sh/carapace/internal/env"
)

func TestPatch(t *testing.T) {
	tests := []struct {
		shell    string
		compline string
		args     []string
		expected []string
	}{
		{shell: "zsh", compline: `example a`, args: []string{"zsh"}, expected: []string{"zsh", "example", "a"}},
		{shell: "zsh", compline: `example "a b"`, args: []string{"zsh"}, expected: []string{"zsh", "example", "a b"}},
		{shell: "zsh", compline: `example "a`, args: []string{"zsh"}, expected: []string{"zsh", "example", "a"}},    // open quote
		{shell: "fish", compline: `example "a`, args: []string{"fish"}, expected: []string{"fish", "example", "a"}}, // open quote
		{shell: "bash-ble", compline: `example a`, args: []string{"bash-ble"}, expected: []string{"bash-ble", "example", "a"}},
		{shell: "bash", compline: `example a`, args: []string{"fish"}, expected: []string{"fish", "example", "a"}}, // calling shell differs from output format
		{shell: "elvish", compline: `example a`, args: []string{"elvish"}, expected: []string{"elvish"}},           // shell doesn't pass compline
		{shell: "zsh", compline: "", args: []string{"zsh"}, expected: []string{"zsh"}},                             // no compline passed
		{shell: "zsh", compline: "  ", args: []string{"zsh"}, expected: []string{"zsh", ""}},                       // compline without words yields empty word
		{shell: "zsh", compline: `example a`, args: []string{}, expected: []string{}},                              // args empty
	}

	for _, test := range tests {
		t.Run(test.shell+" "+test.compline, func(t *testing.T) {
			t.Setenv(env.CARAPACE_COMPLINE, test.compline)
			if got := Patch(test.args, test.shell); !reflect.DeepEqual(got, test.expected) {
				t.Errorf("got %#v, want %#v", got, test.expected)
			}
		})
	}
}
