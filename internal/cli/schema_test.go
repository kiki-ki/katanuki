package cli

import (
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"

	"github.com/kiki-ki/katanuki/presets"
)

func TestSchemaAgreesWithLoader(t *testing.T) {
	schema, err := jsonschema.NewCompiler().Compile("../../katanuki.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	const rules = "version: 2\nrules:\n  a: "
	texts := map[string]bool{
		yamlExample(readDoc(t, "README.md")):     true,
		yamlExample(readDoc(t, "docs/rules.md")): true,

		"version: 2\nextends: standard":                    true,
		"version: 2\nextends: [standard]\nrules: {}":       true,
		rules + "{match: A, replace: B}":                   true,
		rules + "{match: [A, B], suggest: [C, D]}":         true,
		rules + "{match: A, suggest: B}":                   true,
		rules + "{match: A, replace: [B]}":                 false,
		rules + "{match: A, replace: B, suggest: C}":       false,
		rules + "{match: A, suggest: B, ask: C}":           false,
		rules + "{match: A, suggest: []}":                  false,
		rules + "{match: A, suggest: \"B\\nC\"}":           false,
		rules + "{match: A, suggest: <verb>}":              false,
		rules + "{match: A, ask: B, except: [C]}":          true,
		rules + "{match: <noun>と<noun2>, replace: <noun>}": true,
		rules + "{match: A, replace: B, examples: []}":     true,

		"":                                false,
		"version: 2":                      false,
		"version: 1\nextends: standard":   false,
		"version: '2'\nextends: standard": false,
		"version: 3\nextends: standard":   false,
		"extends: standard":               false,
		"version: 2\nextends: []":         false,
		"version: 2\nextends: standard\nrule: {}":                            false,
		"version: 2\nextends: standard\nignore: a.md":                        true,
		"version: 2\nextends: standard\nignore: [a.md, docs/*]":              true,
		"version: 2\nextends: standard\nignore: []":                          false,
		"version: 2\nignore: a.md":                                           false,
		"version: 2\nrules: []":                                              false,
		rules + "true":                                                       false,
		rules + "B":                                                          false,
		rules + "[A, B]":                                                     false,
		rules + "{replace: B}":                                               false,
		rules + "{match: A}":                                                 false,
		rules + "{match: A, replace: B, ask: C}":                             false,
		rules + "{match: A, replace: ''}":                                    false,
		rules + "{match: ' ', replace: B}":                                   false,
		rules + "{match: A, replace: []}":                                    false,
		rules + "{match: A, replace: [B, [C]]}":                              false,
		rules + "{match: A, replace: 20}":                                    false,
		rules + "{match: 20, replace: A}":                                    false,
		rules + "{match: A, replace: \"B\\nC\"}":                             false,
		rules + "{match: \"A\\nB\", replace: C}":                             false,
		rules + "{match: A, ask: B, except: \"C\\nD\"}":                      false,
		rules + "{match: A, ask: B, except: <verb>}":                         false,
		rules + "{match: A, ask: 20}":                                        false,
		rules + "{match: A, ask: ' '}":                                       false,
		rules + "{match: A, replace: B, exept: C}":                           false,
		rules + "{match: A, replace: B, except: []}":                         false,
		rules + "{match: A, replace: B, examples: C}":                        false,
		rules + "{match: A, replace: B, examples: [{from: A}]}":              false,
		rules + "{match: A, replace: B, examples: [{from: A, to: B, x: C}]}": false,
		rules + "{match: A, replace: B, examples: [{from: 1, to: B}]}":       false,
		rules + "{match: <verb>する, replace: B}":                              false,
		rules + "{match: A, replace: <verb>}":                                false,
		"version: 2\nrules:\n  用語: {match: A, replace: B}":                   false,
		"version: 2\nrules:\n  a_b: {match: A, replace: B}":                  false,

		"version: 2\nstyle: {tone: auto}":                                                 true,
		"version: 2\nstyle: {tone: polite}":                                               true,
		"version: 2\nstyle: {tone: plain, max-sentence-length: 1}":                        true,
		"version: 2\nextends: standard\nstyle: {tone: false, max-sentence-length: false}": true,
		"version: 2\nstyle: {}":                                                           false,
		"version: 2\nextends:\nrules: {a: {match: A, replace: B}}":                        false,
		"version: 2\nextends: standard\nrules:":                                           false,
		"version: 2\nextends: standard\nstyle:":                                           false,
		"version: 2\nextends: standard\nstyle: {}":                                        false,
		"version: 2\nstyle: []":                                                           false,
		"version: 2\nstyle: auto":                                                         false,
		"version: 2\nstyle: {tone: casual}":                                               false,
		"version: 2\nstyle: {tone: true}":                                                 false,
		"version: 2\nstyle: {tone: [auto]}":                                               false,
		"version: 2\nstyle: {max-sentence-length: 0}":                                     false,
		"version: 2\nstyle: {max-sentence-length: 1.5}":                                   false,
		"version: 2\nstyle: {max-sentence-length: '80'}":                                  false,
		"version: 2\nstyle: {max-sentence-length: true}":                                  false,
		"version: 2\nstyle: {spacing: auto}":                                              true,
		"version: 2\nstyle: {spacing: never}":                                             true,
		"version: 2\nextends: standard\nstyle: {spacing: true}":                           false,
		"version: 2\nstyle: {spelling: auto}":                                             true,
		"version: 2\nextends: standard\nstyle: {spelling: true}":                          false,
		"version: 2\nstyle: {repeat-tari: true}":                                          true,
		"version: 2\nextends: standard\nstyle: {repeat-tari: 1}":                          false,
		"version: 2\nstyle: {keep-ra: true}":                                              true,
		"version: 2\nextends: standard\nstyle: {keep-ra: auto}":                           false,
		"version: 2\nstyle: {full-width-kana: true}":                                      true,
		"version: 2\nextends: standard\nstyle: {full-width-kana: auto}":                   false,
		"version: 2\nstyle: {length: 80}":                                                 false,
		"version: 2\nrules:\n  style.tone: false":                                         false,
	}
	for _, source := range presets.Sources {
		texts[string(source)] = true
	}
	for text, valid := range texts {
		var value any
		if err := yaml.Unmarshal([]byte(text), &value); err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		if err := schema.Validate(value); (err == nil) != valid {
			t.Errorf("schema: %q: valid should be %v: %v", text, valid, err)
		}
		useRules(t, text)
		if code, _, errOut := run(t, "", "test"); (code == 0) != valid {
			t.Errorf("loader: %q: valid should be %v: exit %d: %s", text, valid, code, errOut)
		}
	}
}

func yamlExample(markdown string) string {
	_, example, _ := strings.Cut(markdown, "```yaml\n")
	example, _, _ = strings.Cut(example, "```")
	return example
}
