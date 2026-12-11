package zsh

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/carapace-sh/carapace/internal/common"
	"github.com/carapace-sh/carapace/internal/env"
)

// block mirrors one `tag\003suffix\003displays\003values` entry of the payload.
type block struct {
	tag     string
	suffix  string
	display []string
	values  []string
}

// parsePayload decodes the delimited string produced by ActionRawValues.
func parsePayload(t *testing.T, payload string) []block {
	t.Helper()
	fields := strings.SplitN(payload, "\001", 4)
	if len(fields) != 4 {
		t.Fatalf("expected 4 top-level fields, got %d in %q", len(fields), payload)
	}
	data := strings.TrimSuffix(fields[3], "\001")
	blocks := make([]block, 0)
	for raw := range strings.SplitSeq(data, "\002") {
		if raw == "" {
			continue
		}
		parts := strings.SplitN(raw, "\003", 4)
		if len(parts) != 4 {
			t.Fatalf("expected 4 block parts, got %d in %q", len(parts), raw)
		}
		blocks = append(blocks, block{
			tag:     parts[0],
			suffix:  parts[1],
			display: strings.Split(parts[2], "\n"),
			values:  strings.Split(parts[3], "\n"),
		})
	}
	return blocks
}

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
		val := parsePayload(t, out)[0].values[0]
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
		val := parsePayload(t, out)[0].values[0]
		if val != tc.expected {
			t.Errorf("%q: got %q, want %q", tc.compline, val, tc.expected)
		}
	}
}

func TestActionRawValuesRemovable(t *testing.T) {
	t.Setenv(env.CARAPACE_COMPLINE, "example ")

	meta := common.Meta{}
	meta.Nospace.Add('/')
	meta.Removable.Add('/')

	values := common.RawValues{
		{Value: "src/", Display: "src/", Tag: "files"},
		{Value: "pkg/", Display: "pkg/", Tag: "files"},
		{Value: "main.go", Display: "main.go", Tag: "files"},
	}
	blocks := parsePayload(t, ActionRawValues("", meta, values))

	var slash, empty *block
	for index := range blocks {
		switch blocks[index].suffix {
		case "/":
			slash = &blocks[index]
		case "":
			empty = &blocks[index]
		}
	}
	if slash == nil || empty == nil {
		t.Fatalf("expected '/' and '' suffix groups, got %+v", blocks)
	}

	for _, v := range slash.values {
		if strings.HasSuffix(v, "/") {
			t.Errorf("removable suffix not stripped from value %q", v)
		}
	}
	if !slices.Contains(slash.values, "src") || !slices.Contains(slash.values, "pkg") {
		t.Errorf("unexpected '/' group values: %q", slash.values)
	}
	if !slices.Contains(empty.values, "main.go ") {
		t.Errorf("main.go (with trailing space) missing from empty-suffix group: %+v", empty.values)
	}
	if !slices.Equal(slash.display, []string{"src/", "pkg/"}) {
		t.Errorf("unexpected '/' group displays: %q", slash.display)
	}
}

func TestActionRawValuesRemovableQuoted(t *testing.T) {
	t.Setenv(env.CARAPACE_COMPLINE, "example 'src")

	meta := common.Meta{}
	meta.Nospace.Add('/')
	meta.Removable.Add('/')

	blocks := parsePayload(t, ActionRawValues("", meta, common.RawValues{{Value: "src/", Display: "src/"}}))
	if len(blocks) != 1 || blocks[0].suffix != "" {
		t.Fatalf("quoted state must not produce a '/' suffix group: %+v", blocks)
	}
	if val := blocks[0].values[0]; val != "src/" {
		t.Errorf("quoted value keeps suffix and open quote, got %q", val)
	}
}

func TestActionRawValuesRemovableNotDeclared(t *testing.T) {
	t.Setenv(env.CARAPACE_COMPLINE, "example ")

	meta := common.Meta{}
	meta.Nospace.Add('/')

	blocks := parsePayload(t, ActionRawValues("", meta, common.RawValues{{Value: "src/", Display: "src/"}}))
	if len(blocks) != 1 || blocks[0].suffix != "" {
		t.Fatalf("nospace without Removable must not produce a '/' suffix group: %+v", blocks)
	}
	if val := blocks[0].values[0]; val != "src/" {
		t.Errorf("value keeps internally handled suffix, got %q", val)
	}
}

func TestActionRawValuesRemovableNoprefixUnstripped(t *testing.T) {
	t.Setenv(env.CARAPACE_COMPLINE, "example ")

	meta := common.Meta{}
	meta.NoPrefix.Add('/')
	meta.Nospace.Add('/')
	meta.Removable.Add('/')

	payload := ActionRawValues("src", meta, common.RawValues{{Value: "src/", Display: "src/"}})
	blocks := parsePayload(t, payload)
	if len(blocks) != 1 || blocks[0].suffix != "/" {
		t.Fatalf("expected a '/' suffix group: %+v", blocks)
	}
	if val := blocks[0].values[0]; val != "src" {
		t.Errorf("value should be stripped of the structural suffix, got %q", val)
	}

	fields := strings.SplitN(payload, "\001", 4)
	if fields[2] != "true" {
		t.Errorf("noprefix should be computed from the unstripped value (`/` remainder matches NoPrefix('/')), got %q", fields[2])
	}
}

// pins that NoPrefix is matched against the unescaped value: the previous
// behavior matched the quoting-transformed value, which made NoPrefix dead for
// characters the zsh formatters escape (e.g. a space).
func TestActionRawValuesNoprefixUnescaped(t *testing.T) {
	t.Setenv(env.CARAPACE_COMPLINE, "example ")

	meta := common.Meta{}
	meta.NoPrefix.Add(' ')

	out := ActionRawValues("a", meta, common.RawValues{{Value: "a b", Display: "a b"}})
	fields := strings.SplitN(out, "\001", 4)
	if fields[2] != "true" {
		t.Errorf("NoPrefix(' ') should match the unescaped remainder (` b`), got %q", fields[2])
	}
}

// BenchmarkActionRawValues measures rendering cost on a large mixed set of
// files, directories and optarg flags (the worst case for suffix grouping).
func BenchmarkActionRawValues(b *testing.B) {
	b.Setenv(env.CARAPACE_COMPLINE, "example ")

	meta := common.Meta{}
	meta.Nospace.Add('/', '=')
	meta.Removable.Add('/', '=')

	const n = 5000
	values := make(common.RawValues, 0, n)
	for i := range n {
		switch i % 3 {
		case 0:
			values = append(values, common.RawValue{Value: fmt.Sprintf("file%d.go", i), Display: fmt.Sprintf("file%d.go", i), Tag: "files"})
		case 1:
			values = append(values, common.RawValue{Value: fmt.Sprintf("dir%d/", i), Display: fmt.Sprintf("dir%d/", i), Tag: "files"})
		case 2:
			values = append(values, common.RawValue{Value: fmt.Sprintf("--flag%d=", i), Display: fmt.Sprintf("--flag%d=", i), Tag: "flags"})
		}
	}

	b.ReportAllocs()
	for b.Loop() {
		_ = ActionRawValues("", meta, values)
	}
}
