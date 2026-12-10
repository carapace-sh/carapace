package zsh

import (
	"strings"
	"testing"

	"github.com/carapace-sh/carapace/internal/common"
	"github.com/carapace-sh/carapace/internal/env"
)

func TestActionRawValuesQuoting(t *testing.T) {
	for _, tc := range []struct {
		compline string
		expected string
	}{
		{`example "ac"`, `ac`},              // FULL_QUOTING_ESCAPING: no escape, no appended quote
		{`example "ac`, `ac" `},             // QUOTING_ESCAPING: closes quote
		{`example "embeddedP2 w"i`, `ac" `}, // QUOTING_ESCAPING despite closed quote within word
		{`example 'ac'`, `ac`},              // FULL_QUOTING
		{`example 'ac`, `ac' `},             // QUOTING
		{`example 'embeddedP2 w'i`, `ac' `},
		{`example ac`, `ac `}, // DEFAULT: space suffix
	} {
		t.Setenv(env.CARAPACE_COMPLINE, tc.compline)
		out := ActionRawValues("", common.Meta{}, common.RawValues{{Value: "ac", Display: "ac"}})
		val := strings.Split(strings.Split(out, "\002")[0], "\003")[2]
		if val != tc.expected {
			t.Errorf("%q: got %q, want %q", tc.compline, val, tc.expected)
		}
	}
}

func TestActionRawValuesQuotingNospace(t *testing.T) {
	for _, tc := range []struct {
		compline string
		value    string
		nospace  rune
		expected string
	}{
		{`example "ac"`, "ac", '*', `ac`},
		{`example "ac`, "ac", '*', `ac`}, // QUOTING_ESCAPING: quote stays open
		{`example 'ac'`, "ac", '*', `ac`},
		{`example 'ac`, "ac", '*', `ac`}, // QUOTING: quote stays open
		{`example ac`, "ac", '*', `ac`},
		{`example "two/`, "two/", '/', `two/`},   // QUOTING_ESCAPING: suffix-matched nospace keeps the quote open
		{`example "th`, "three", '/', `three" `}, // QUOTING_ESCAPING: suffix not matched closes the quote
	} {
		t.Setenv(env.CARAPACE_COMPLINE, tc.compline)
		meta := common.Meta{}
		meta.Nospace.Add(tc.nospace)
		out := ActionRawValues("", meta, common.RawValues{{Value: tc.value, Display: tc.value}})
		val := strings.Split(strings.Split(out, "\002")[0], "\003")[2]
		if val != tc.expected {
			t.Errorf("%q: got %q, want %q", tc.compline, val, tc.expected)
		}
	}
}
