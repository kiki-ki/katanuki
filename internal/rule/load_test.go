package rule

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func project(t *testing.T, files ...string) string {
	t.Helper()
	dir := t.TempDir()
	docs := filepath.Join(dir, "docs", "deep")
	if err := os.MkdirAll(docs, 0o755); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(files); i += 2 {
		if err := os.WriteFile(filepath.Join(dir, files[i]), []byte(files[i+1]), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return docs
}

func lookup(rules []Rule, id string) *Rule {
	for _, r := range rules {
		if r.ID == id {
			return &r
		}
	}
	return nil
}

func TestLoad(t *testing.T) {
	config, err := Load(project(t,
		File, `
version: 2
extends: [standard, shared.yaml]
rules:
  verbose-okonau: {match: <action>を行う, replace: <action>をする}
  verbose-jisshi: false
  shared-off: false
  login:
    match: サインインする
    suggest: [ログインする, 入る]
    except: シングルサインインする
    examples:
      - {from: サインインした, to: ログインした}
`,
		"shared.yaml", `
version: 2
rules:
  soon: {match: 早めに, ask: いつまでか}
  shared-off: {match: 右, replace: 左}
`))
	if err != nil {
		t.Fatal(err)
	}
	if r := lookup(config.Rules, "rules.verbose-okonau"); r == nil || r.Replace != "<action>をする" {
		t.Errorf("not replaced: %+v", r)
	}
	for _, id := range []string{"rules.verbose-jisshi", "rules.shared-off"} {
		if r := lookup(config.Rules, id); r != nil {
			t.Errorf("not removed: %+v", r)
		}
	}
	if lookup(config.Rules, "rules.verbose-dekiru") == nil {
		t.Error("a standard rule is missing")
	}
	if r := lookup(config.Rules, "rules.soon"); r == nil || r.Ask != "いつまでか" {
		t.Errorf("shared file: %+v", r)
	}
	r := lookup(config.Rules, "rules.login")
	if r == nil || len(r.Suggest) != 2 || len(r.Except) != 1 || r.Examples[0] != (Example{"サインインした", "ログインした"}) || !strings.HasSuffix(r.Place.String(), File+":8") {
		t.Errorf("got %+v", r)
	}
}

func TestLoadPresetsTogether(t *testing.T) {
	config, err := Load(project(t, File, "version: 2\nextends: [standard, vague]\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"rules.verbose-dekiru", "rules.vague-soon"} {
		if lookup(config.Rules, id) == nil {
			t.Errorf("%s is missing", id)
		}
	}
}

func TestLoadStyle(t *testing.T) {
	config, err := Load(project(t,
		File, "version: 2\nextends: [standard, shared.yaml]\nstyle:\n  tone: false\n",
		"shared.yaml", "version: 2\nstyle: {max-sentence-length: 80}\n",
	))
	if err != nil {
		t.Fatal(err)
	}
	if r := lookup(config.Rules, "style.tone"); r != nil {
		t.Errorf("not removed: %+v", r)
	}
	if r := lookup(config.Rules, "style.max-sentence-length"); r == nil || r.Style.MaxSentenceLength != 80 || !strings.HasSuffix(r.Place.String(), "shared.yaml:2") {
		t.Errorf("not replaced: %+v", r)
	}
}

func TestLoadWithoutFile(t *testing.T) {
	config, err := Load(project(t))
	if err != nil || lookup(config.Rules, "rules.verbose-dekiru") == nil {
		t.Errorf("got %v, %v", config.Rules, err)
	}
}

func TestErrors(t *testing.T) {
	const a = "version: 2\nrules:\n  a: "
	for text, want := range map[string]Error{
		"":                                                 {Message: "write version: 2"},
		"rules: {}":                                        {Message: "write version: 2 at the top"},
		"\nversion: 3":                                     {Place: Place{Line: 2}, Message: "write version: 2"},
		"rule: {}\nversion: 1":                             {Place: Place{Line: 2}, Message: "version 1 is no longer read; write a list in replace as suggest"},
		"version: 2\nrule:\n  a: b":                        {Place: Place{Line: 2}, Message: `unknown field "rule"`},
		"version: 2\nstyle:\n  length:\n    80":            {Place: Place{Line: 3}, Message: `unknown field "length" in style`},
		"version: 2\nextends:":                             {Place: Place{Line: 2}, Message: "write a string"},
		"version: 2":                                       {Message: "no rules"},
		"version: 2\nignore: '['":                          {Place: Place{Line: 2}, Message: "cannot read the pattern"},
		"- version: 2":                                     {Place: Place{Line: 1}, Message: "write fields"},
		"version: 2\nrule: {}":                             {Place: Place{Line: 2}, Message: `unknown field "rule"`},
		"version: 2\nversion: 2":                           {Place: Place{Line: 2}, Message: `duplicate field "version"`},
		"version: 2\nrules: []":                            {Place: Place{Line: 2}, Message: "write rules as"},
		"version: 2\nrules: a: b":                          {Place: Place{Line: 2}, Message: "mapping values"},
		"version: 2\nextends: " + File:                     {Message: "extends refers back"},
		"version: 2\nstyle: auto":                          {Place: Place{Line: 2}, Message: "write style as"},
		"version: 2\nstyle:\n  length: 80":                 {Place: Place{Line: 3}, Message: `unknown field "length" in style`},
		"version: 2\nstyle:\n  tone: other":                {Place: Place{Line: 3}, Rule: "style.tone", Message: "write auto, polite or plain"},
		"version: 2\nstyle:\n  spelling: true":             {Place: Place{Line: 3}, Rule: "style.spelling", Message: "write auto"},
		"version: 2\nstyle:\n  repeat-tari: False":         {Place: Place{Line: 3}, Rule: "style.repeat-tari", Message: "write true"},
		"version: 2\nstyle:\n  max-sentence-length: 0":     {Place: Place{Line: 3}, Rule: "style.max-sentence-length", Message: "write an integer"},
		"version: 2\nrules:\n  用語: {match: A, replace: B}": {Place: Place{Line: 3}, Rule: "rules.用語", Message: "write the ID"},

		a + "false":                                                {Place: Place{Line: 3}, Rule: "rules.a", Message: "there is no such rule"},
		a + "b":                                                    {Place: Place{Line: 3}, Rule: "rules.a", Message: "write match and replace"},
		a + "{replace: B}":                                         {Place: Place{Line: 3}, Rule: "rules.a", Message: "match is missing"},
		a + "{match: A}":                                           {Place: Place{Line: 3}, Rule: "rules.a", Message: "write one of replace, suggest or ask"},
		a + "{match: A, replace: B, ask: C}":                       {Place: Place{Line: 3}, Rule: "rules.a", Message: "write one of replace, suggest or ask"},
		a + "{match: A, suggest: B, ask: C}":                       {Place: Place{Line: 3}, Rule: "rules.a", Message: "write one of replace, suggest or ask"},
		a + "{match: A, replace: [B]}":                             {Place: Place{Line: 3}, Rule: "rules.a", Message: "write one wording in replace; use suggest"},
		a + "\n    match: A\n    replace: ''":                      {Place: Place{Line: 5}, Rule: "rules.a", Message: "write a string"},
		a + "\n    match: A\n    exept: C":                         {Place: Place{Line: 5}, Rule: "rules.a", Message: `unknown field "exept"`},
		a + "{match: A, replace: \"B\\nC\"}":                       {Place: Place{Line: 3}, Rule: "rules.a", Message: "match, replace, suggest and except cannot"},
		a + "{match: A, replace: B, examples: [{form: A, to: B}]}": {Place: Place{Line: 3}, Rule: "rules.a", Message: `unknown field "form"`},
		a + "{match: A, replace: B}\n  a: {match: C, replace: D}":  {Place: Place{Line: 4}, Rule: "rules.a", Message: "another rule has the same ID"},
	} {
		dir := project(t, File, text)
		_, err := Load(dir)
		got, ok := err.(*Error)
		if !ok {
			t.Errorf("%q: got %v", text, err)
			continue
		}
		if filepath.Base(got.File) != File || got.Line != want.Line || got.Rule != want.Rule || !strings.HasPrefix(got.Message, want.Message) {
			t.Errorf("%q: got %+v, want %+v", text, *got, want)
		}
	}
}

func TestMissingFile(t *testing.T) {
	_, err := Load(project(t, File, "version: 2\nextends: missing.yaml"))
	if err == nil || filepath.Base(AsError(err).File) != "missing.yaml" {
		t.Errorf("got %v", err)
	}
}
