package rule

import (
	"path/filepath"
	"testing"
)

func TestIgnores(t *testing.T) {
	docs := project(t,
		File, "version: 1\nextends: [standard, docs/shared.yaml]\nignore: [CHANGELOG.md, ./docs/deep/old/, 'api/*.md', '**/NOTES.md']\n",
		"docs/shared.yaml", "version: 1\nignore: generated\nrules: {a: {match: A, ask: B}}\n",
	)
	root := filepath.Dir(filepath.Dir(docs))
	config, err := Load(docs)
	if err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]bool{
		"CHANGELOG.md":              true,
		"docs/CHANGELOG.md":         false,
		"docs/deep/old/a.md":        true,
		"docs/deep/old/deeper/a.md": true,
		"docs/deep/older.md":        false,
		"api/a.md":                  true,
		"api/v1/a.md":               false,
		"docs/generated/a.md":       true,
		"NOTES.md":                  true,
		"docs/a/NOTES.md":           true,
		"docs/a/OLD-NOTES.md":       false,
		"generated/a.md":            false,
	} {
		if got, err := config.Ignores(filepath.Join(root, file)); err != nil || got != want {
			t.Errorf("%s: got %v, %v", file, got, err)
		}
	}
}
