package common

import "testing"

func TestLiteralSuffixMatcherAdd(t *testing.T) {
	rm := LiteralSuffixMatcher{""}

	rm.Add('/')
	rm.Add('/')
	rm.Add('=')
	if rm.string != "/=" {
		t.Errorf(`should be "/=" [was: "%v"]`, rm.string)
	}
}

func TestLiteralSuffixMatcherWildcardIsLiteral(t *testing.T) {
	rm := LiteralSuffixMatcher{""}

	rm.Add('*')
	if rm.string != "*" {
		t.Errorf(`should be "*" [was: "%v"]`, rm.string)
	}
	if rm.Matches("foo") {
		t.Errorf(`"foo" should not match a literal "*" matcher`)
	}
	if !rm.Matches("foo*") {
		t.Errorf(`"foo*" should match a literal "*" matcher`)
	}
}

func TestLiteralSuffixMatcherMerge(t *testing.T) {
	rm := LiteralSuffixMatcher{""}
	other := LiteralSuffixMatcher{"="}

	rm.Add('/')
	rm.Merge(other)
	if rm.string != "/=" {
		t.Errorf(`should be "/=" [was: "%v"]`, rm.string)
	}
}

func TestLiteralSuffixMatcherJSON(t *testing.T) {
	rm := LiteralSuffixMatcher{""}
	if err := rm.UnmarshalJSON([]byte(`"*"`)); err != nil {
		t.Fatal(err.Error())
	}
	if rm.Matches("foo") {
		t.Errorf(`a wildcard round-trip must stay literal and not match "foo"`)
	}
	if !rm.Matches("foo*") {
		t.Errorf(`a wildcard round-trip must stay literal and match "foo*"`)
	}
}
