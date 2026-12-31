package rule

import (
	"os"
	"path/filepath"
	"slices"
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
version: 1
extends: [standard, shared.yaml]
rules:
  verbose-okonau: {match: <action>を行う, replace: <action>をする}
  verbose-jisshi: false
  shared-off: false
  login:
    match: サインインする
    replace: [ログインする, 入る]
    except: シングルサインインする
    examples:
      - {from: サインインした, to: ログインした}
`,
		"shared.yaml", `
version: 1
rules:
  soon: {match: 早めに, ask: いつまでか}
  shared-off: {match: 右, replace: 左}
`))
	if err != nil {
		t.Fatal(err)
	}
	if r := lookup(config.Rules, "verbose-okonau"); r == nil || !slices.Equal(r.Replace, []string{"<action>をする"}) {
		t.Errorf("not replaced: %+v", r)
	}
	for _, id := range []string{"verbose-jisshi", "shared-off"} {
		if r := lookup(config.Rules, id); r != nil {
			t.Errorf("not removed: %+v", r)
		}
	}
	if lookup(config.Rules, "verbose-dekiru") == nil {
		t.Error("a standard rule is missing")
	}
	if r := lookup(config.Rules, "soon"); r == nil || r.Ask != "いつまでか" {
		t.Errorf("shared file: %+v", r)
	}
	r := lookup(config.Rules, "login")
	if r == nil || len(r.Replace) != 2 || len(r.Except) != 1 || r.Examples[0] != (Example{"サインインした", "ログインした"}) || !strings.HasSuffix(r.Place.String(), File+":8") {
		t.Errorf("got %+v", r)
	}
}

func TestLoadPresetsTogether(t *testing.T) {
	config, err := Load(project(t, File, "version: 1\nextends: [standard, vague]\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"verbose-dekiru", "vague-soon"} {
		if lookup(config.Rules, id) == nil {
			t.Errorf("%s is missing", id)
		}
	}
}

func TestLoadStyle(t *testing.T) {
	config, err := Load(project(t,
		File, "version: 1\nextends: [standard, shared.yaml]\nstyle:\n  tone: false\n",
		"shared.yaml", "version: 1\nstyle: {max-sentence-length: 80}\n",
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
	if err != nil || lookup(config.Rules, "verbose-dekiru") == nil {
		t.Errorf("got %v, %v", config.Rules, err)
	}
}

func TestErrors(t *testing.T) {
	const a = "version: 1\nrules:\n  a: "
	for text, want := range map[string]Error{
		"":                                                 {Message: "write version: 1"},
		"rules: {}":                                        {Message: "write version: 1 at the top"},
		"\nversion: 2":                                     {Place: Place{Line: 2}, Message: "write version: 1"},
		"version: 1\nrule:\n  a: b":                        {Place: Place{Line: 2}, Message: `unknown field "rule"`},
		"version: 1\nstyle:\n  length:\n    80":            {Place: Place{Line: 3}, Message: `unknown field "length" in style`},
		"version: 1\nextends:":                             {Place: Place{Line: 2}, Message: "write a string"},
		"version: 1":                                       {Message: "no rules"},
		"version: 1\nignore: '['":                          {Place: Place{Line: 2}, Message: "cannot read the pattern"},
		"- version: 1":                                     {Place: Place{Line: 1}, Message: "write fields"},
		"version: 1\nrule: {}":                             {Place: Place{Line: 2}, Message: `unknown field "rule"`},
		"version: 1\nversion: 1":                           {Place: Place{Line: 2}, Message: `duplicate field "version"`},
		"version: 1\nrules: []":                            {Place: Place{Line: 2}, Message: "write rules as"},
		"version: 1\nrules: a: b":                          {Place: Place{Line: 2}, Message: "mapping values"},
		"version: 1\nextends: " + File:                     {Message: "extends refers back"},
		"version: 1\nstyle: auto":                          {Place: Place{Line: 2}, Message: "write style as"},
		"version: 1\nstyle:\n  length: 80":                 {Place: Place{Line: 3}, Message: `unknown field "length" in style`},
		"version: 1\nstyle:\n  tone: other":                {Place: Place{Line: 3}, Rule: "style.tone", Message: "write auto, polite or plain"},
		"version: 1\nstyle:\n  spelling: true":             {Place: Place{Line: 3}, Rule: "style.spelling", Message: "write auto"},
		"version: 1\nstyle:\n  repeat-tari: False":         {Place: Place{Line: 3}, Rule: "style.repeat-tari", Message: "write true"},
		"version: 1\nstyle:\n  max-sentence-length: 0":     {Place: Place{Line: 3}, Rule: "style.max-sentence-length", Message: "write an integer"},
		"version: 1\nrules:\n  用語: {match: A, replace: B}": {Place: Place{Line: 3}, Rule: "用語", Message: "write the ID"},

		a + "false":                           {Place: Place{Line: 3}, Rule: "a", Message: "there is no such rule"},
		a + "b":                               {Place: Place{Line: 3}, Rule: "a", Message: "write match and replace"},
		a + "{replace: B}":                    {Place: Place{Line: 3}, Rule: "a", Message: "match is missing"},
		a + "{match: A}":                      {Place: Place{Line: 3}, Rule: "a", Message: "write either replace or ask"},
		a + "{match: A, replace: B, ask: C}":  {Place: Place{Line: 3}, Rule: "a", Message: "write either replace or ask"},
		a + "\n    match: A\n    replace: ''": {Place: Place{Line: 5}, Rule: "a", Message: "write a string"},
		a + "\n    match: A\n    exept: C":    {Place: Place{Line: 5}, Rule: "a", Message: `unknown field "exept"`},
		a + "{match: A, replace: \"B\\nC\"}":  {Place: Place{Line: 3}, Rule: "a", Message: "match, replace and except cannot"},
		a + "{match: A, replace: B, examples: [{form: A, to: B}]}": {Place: Place{Line: 3}, Rule: "a", Message: `unknown field "form"`},
		a + "{match: A, replace: B}\n  a: {match: C, replace: D}":  {Place: Place{Line: 4}, Rule: "a", Message: "another rule has the same ID"},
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
	_, err := Load(project(t, File, "version: 1\nextends: missing.yaml"))
	if err == nil || filepath.Base(AsError(err).File) != "missing.yaml" {
		t.Errorf("got %v", err)
	}
}
