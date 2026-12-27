package tcsh

import (
	"testing"

	"github.com/carapace-sh/carapace/internal/common"
)

func TestActionRawValuesPartialCompletionNonASCII(t *testing.T) {
	tests := []struct {
		name     string
		values   []string
		expected string
	}{
		{"shared first byte", []string{"Документы", "Загрузки"}, "Документы\nЗагрузки"},
		{"shared character", []string{"Документы", "Дом"}, "До"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := ActionRawValues("", common.Meta{}, common.RawValuesFrom(test.values...))
			if actual != test.expected {
				t.Errorf("expected %q, got %q", test.expected, actual)
			}
		})
	}
}
