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
	rules, err := Load(project(t,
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
	if r := lookup(rules, "verbose-okonau"); r == nil || !slices.Equal(r.Replace, []string{"<action>をする"}) {
		t.Errorf("not replaced: %+v", r)
	}
	for _, id := range []string{"verbose-jisshi", "shared-off"} {
		if r := lookup(rules, id); r != nil {
			t.Errorf("not removed: %+v", r)
		}
	}
	if lookup(rules, "verbose-dekiru") == nil {
		t.Error("a standard rule is missing")
	}
	if r := lookup(rules, "soon"); r == nil || r.Ask != "いつまでか" {
		t.Errorf("shared file: %+v", r)
	}
	r := lookup(rules, "login")
	if r == nil || len(r.Replace) != 2 || len(r.Except) != 1 || r.Examples[0] != (Example{"サインインした", "ログインした"}) || !strings.HasSuffix(r.Place, File+":8") {
		t.Errorf("got %+v", r)
	}
}

func TestLoadStyle(t *testing.T) {
	rules, err := Load(project(t,
		File, "version: 1\nextends: [standard, shared.yaml]\nstyle:\n  tone: false\n",
		"shared.yaml", "version: 1\nstyle: {max-sentence-length: 80}\n",
	))
	if err != nil {
		t.Fatal(err)
	}
	if r := lookup(rules, "style.tone"); r != nil {
		t.Errorf("not removed: %+v", r)
	}
	if r := lookup(rules, "style.max-sentence-length"); r == nil || r.Style.MaxSentenceLength != 80 || !strings.HasSuffix(r.Place, "shared.yaml:2") {
		t.Errorf("not replaced: %+v", r)
	}
}

func TestLoadWithoutFile(t *testing.T) {
	rules, err := Load(project(t))
	if err != nil || lookup(rules, "verbose-dekiru") == nil {
		t.Errorf("got %v, %v", rules, err)
	}
}

func TestErrors(t *testing.T) {
	for text, want := range map[string]string{
		"":                                      "version: 1",
		"version: 2":                            "version: 1",
		"version: 1":                            "規則がない",
		"version: 1\nrule: {}":                  "line 2",
		"version: 1\nrules: []":                 "line 2",
		"version: 1\nrules: a: b":               "line 2",
		"version: 1\nextends: missing.yaml":     "missing.yaml",
		"version: 1\nextends: " + File:          "循環",
		"version: 1\nrules:\n  a: false":        File + ":3: 外す規則",
		"version: 1\nrules:\n  a: b":            "line 3: a: match",
		"version: 1\nrules:\n  a: {replace: B}": "line 3: a: match",
		"version: 1\nrules:\n  a: {match: A}":   "line 3: a: replace",
		"version: 1\nrules:\n  a: {match: A, replace: B, ask: C}":                       "line 3: a: replace",
		"version: 1\nrules:\n  a: {match: A, replace: ''}":                              "line 3: a: ",
		"version: 1\nrules:\n  a: {match: A, replace: B, exept: C}":                     "line 3: a: 知らない項目: exept",
		"version: 1\nrules:\n  用語: {match: A, replace: B}":                              "line 3: 用語: ID",
		"version: 1\nrules:\n  a: {match: A, replace: B}\n  a: {match: C, replace: D}":  "line 4: a: 同じ ID",
		"version: 1\nrules:\n  a: {match: A, replace: B, examples: [{form: A, to: B}]}": "知らない項目: form",
		"version: 1\nrules:\n  a: {match: A, replace: \"B\\nC\"}":                       "line 3: a: match と replace に改行",
		"version: 1\nstyle: auto":                                                       "line 2: style は",
		"version: 1\nstyle:\n  tone: casual":                                            "line 3: style.tone: auto、polite、plain",
		"version: 1\nstyle:\n  max-sentence-length: 0":                                  "line 3: style.max-sentence-length: 1 以上",
		"version: 1\nstyle:\n  length: 80":                                              "line 3: style に知らない項目: length",
	} {
		rules, err := Load(project(t, File, text))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, %v, want an error with %q", text, rules, err, want)
		}
	}
}
