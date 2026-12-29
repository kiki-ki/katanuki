package engine

import (
	"encoding/json"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestSchemaListsEveryVariable(t *testing.T) {
	source, err := os.ReadFile("../../katanuki.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var schema struct {
		Defs struct {
			Wording struct{ Description, Pattern string }
		} `json:"$defs"`
	}
	if err := json.Unmarshal(source, &schema); err != nil {
		t.Fatal(err)
	}
	wording := schema.Defs.Wording
	var described []string
	for _, m := range variable.FindAllStringSubmatch(wording.Description, -1) {
		described = append(described, m[2])
	}
	slices.Sort(described)
	if got := slices.Compact(described); !slices.Equal(got, kinds()) {
		t.Errorf("the description lists %v, want %v", got, kinds())
	}
	alternatives := regexp.MustCompile(`<\(([^)]*)\)`).FindStringSubmatch(wording.Pattern)
	if alternatives == nil {
		t.Fatalf("no variables in the pattern: %s", wording.Pattern)
	}
	if got := slices.Sorted(strings.SplitSeq(alternatives[1], "|")); !slices.Equal(got, kinds()) {
		t.Errorf("the pattern lists %v, want %v", got, kinds())
	}
}
