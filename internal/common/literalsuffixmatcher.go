package common

import (
	"encoding/json"
	"sort"
	"strings"
	"unicode/utf8"
)

// LiteralSuffixMatcher matches values ending in one of the declared runes.
// Unlike SuffixMatcher it has no wildcard semantics: every rune is literal.
type LiteralSuffixMatcher struct {
	string
}

func (rm *LiteralSuffixMatcher) Add(runes ...rune) {
	unique := []rune(rm.string)
	for _, r := range runes {
		if !strings.Contains(rm.string, string(r)) {
			unique = append(unique, r)
		}
	}
	sort.Sort(ByRune(unique))
	rm.string = string(unique)
}

func (rm *LiteralSuffixMatcher) Merge(other LiteralSuffixMatcher) {
	rm.Add([]rune(other.string)...)
}

// Empty reports whether no runes are declared.
func (rm LiteralSuffixMatcher) Empty() bool {
	return rm.string == ""
}

func (rm LiteralSuffixMatcher) Matches(s string) bool {
	last, size := utf8.DecodeLastRuneInString(s)
	if size == 0 {
		return false
	}
	return strings.ContainsRune(rm.string, last)
}

func (rm LiteralSuffixMatcher) MarshalJSON() ([]byte, error) {
	return json.Marshal(rm.string)
}

func (rm *LiteralSuffixMatcher) UnmarshalJSON(data []byte) (err error) {
	if err = json.Unmarshal(data, &rm.string); err != nil {
		return err
	}
	return
}
