package powershell

import (
	"encoding/json"
	"testing"

	"github.com/carapace-sh/carapace/internal/common"
)

func TestActionRawValuesQuoting(t *testing.T) {
	var meta common.Meta
	meta.Nospace.Add('/')

	for value, expected := range map[string]string{
		`dir/`:             `dir/`,
		`..\dir/`:          `..\dir/`,
		`..\with space/`:   `'..\with space/'`,
		`..\with"quote/`:   `'..\with"quote/'`,
		`C:\$Recycle.Bin/`: `'C:\$Recycle.Bin/'`,
	} {
		var results []completionResult
		if err := json.Unmarshal([]byte(ActionRawValues("", meta, common.RawValues{{Value: value, Display: value}})), &results); err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].CompletionText != expected {
			t.Errorf("%v: got %+v, want %v", value, results, expected)
		}
	}
}
