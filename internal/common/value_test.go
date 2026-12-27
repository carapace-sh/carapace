package common

import (
	"sort"
	"testing"
)

func TestTrimmedDescription(t *testing.T) {
	r := RawValue{
		Description: "123456789012345678901234567890123456789012345678901234567890123456789012345678901",
	}
	if r.TrimmedDescription() != "12345678901234567890123456789012345678901234567890123456789012345678901234567..." {
		t.Error("description should be trimmed to 80 characters")
	}
}

func TestTrimmedDescriptionLength(t *testing.T) {
	t.Setenv("CARAPACE_DESCRIPTION_LENGTH", "20")

	r := RawValue{
		Description: "1234567890123456789012345",
	}
	if r.TrimmedDescription() != "12345678901234567..." {
		t.Error("description should use CARAPACE_DESCRIPTION_LENGTH")
	}
}

func TestTrimmedDescriptionLengthInvalid(t *testing.T) {
	t.Setenv("CARAPACE_DESCRIPTION_LENGTH", "invalid")

	r := RawValue{
		Description: "123456789012345678901234567890123456789012345678901234567890123456789012345678901",
	}
	if r.TrimmedDescription() != "12345678901234567890123456789012345678901234567890123456789012345678901234567..." {
		t.Error("invalid CARAPACE_DESCRIPTION_LENGTH should keep default length")
	}
}

func TestTrimmedDescriptionShortLength(t *testing.T) {
	t.Setenv("CARAPACE_DESCRIPTION_LENGTH", "3")

	r := RawValue{
		Description: "1234567890",
	}
	if r.TrimmedDescription() != "123" {
		t.Error("short CARAPACE_DESCRIPTION_LENGTH should not exceed configured length")
	}
}

func TestRawValuesFrom(t *testing.T) {
	v := RawValuesFrom("first", "second")
	if !equalRawValues(v[0], RawValue{
		Value:       "first",
		Display:     "first",
		Description: "",
	}) {
		t.Fail()
	}

	if !equalRawValues(v[1], RawValue{
		Value:       "second",
		Display:     "second",
		Description: "",
	}) {
		t.Fail()
	}
}

func TestFilterPrefix(t *testing.T) {
	v := RawValuesFrom("first", "second").FilterPrefix("sec")
	if len(v) != 1 && !equalRawValues(v[0], RawValue{
		Value:       "second",
		Display:     "second",
		Description: "",
	}) {
		t.Fail()
	}
}

func TestCommonValuePrefix(t *testing.T) {
	tests := []struct {
		name     string
		values   RawValues
		expected string
	}{
		{"none", RawValues{}, ""},
		{"single", RawValuesFrom("abc"), "abc"},
		{"ascii", RawValuesFrom("abcdef", "abcdxy"), "abcd"},
		{"one value is the prefix", RawValuesFrom("ab", "abc"), "ab"},
		{"shared first byte", RawValuesFrom("Документы", "Загрузки"), ""},
		{"shared character", RawValuesFrom("Документы", "Дом"), "До"},
		{"one multibyte value is the prefix", RawValuesFrom("Д", "Документы"), "Д"},
		{"shorter multibyte value", RawValuesFrom("Дом", "До"), "До"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if actual := test.values.CommonValuePrefix(); actual != test.expected {
				t.Errorf("expected %q, got %q", test.expected, actual)
			}
		})
	}
}

func TestCommonDisplayPrefix(t *testing.T) {
	values := RawValues{
		{Value: "Документы", Display: "Документы"},
		{Value: "doc", Display: "Дом"},
	}
	if actual := values.CommonDisplayPrefix(); actual != "До" {
		t.Errorf("expected %q, got %q", "До", actual)
	}
}

func equalRawValues(a, b RawValue) bool {
	return a.Value == b.Value && a.Display == b.Display && a.Description == b.Description
}

func TestSort(t *testing.T) {
	r := RawValuesFrom("3", "2", "1")
	sort.Sort(ByValue(r))
	if r[0].Value != "1" {
		t.Fail()
	}

	r = RawValuesFrom("3", "2", "1")
	sort.Sort(ByDisplay(r))
	if r[0].Value != "1" {
		t.Fail()
	}
}
