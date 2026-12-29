package engine

import (
	"slices"
	"strings"
	"testing"

	"github.com/kiki-ki/katanuki/internal/rule"
)

func passageEngine(t *testing.T) *Engine {
	t.Helper()
	e := newEngine(t)
	e, err := New(e.analyzer, []rule.Rule{
		{ID: "okonau", Match: []string{"<action>を行う"}, Replace: []string{"<action>する"}},
		{ID: "soon", Match: []string{"早めに"}, Ask: "いつまでか"},
		{ID: "style.tone", Style: rule.Style{Tone: rule.Auto}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestPassages(t *testing.T) {
	e := passageEngine(t)
	for name, tt := range map[string]struct {
		source string
		want   []string
	}{
		"all rules":                {"<!-- katanuki-disable -->\n\n早めに調査を行う。\n\n<!-- katanuki-enable -->\n\n早めに書く。\n", []string{"早めに"}},
		"right after a line":       {"早めに書く。\n<!-- katanuki-disable -->\n調査を行う。\n<!-- katanuki-enable -->\n", []string{"早めに"}},
		"one rule":                 {"<!-- katanuki-disable okonau -->\n\n早めに調査を行う。\n\n<!-- katanuki-enable -->\n", []string{"早めに"}},
		"two rules":                {"<!-- katanuki-disable okonau, soon -->\n\n早めに調査を行う。\n\n<!-- katanuki-enable -->\n", nil},
		"in a sentence":            {"まず、<!-- katanuki-disable -->早めに<!-- katanuki-enable -->調査を行う。\n", []string{"調査を行う"}},
		"in a table":               {"| 例 |\n| --- |\n| <!-- katanuki-disable -->早めに<!-- katanuki-enable --> |\n| 早めに |\n", []string{"早めに"}},
		"after front matter":       {"---\ntitle: a\n---\n<!-- katanuki-disable -->\n早めに書く。\n<!-- katanuki-enable -->\n", nil},
		"the tone of a sentence":   {"書く。読む。\n\n<!-- katanuki-disable style.tone -->\n\n書きます。\n\n<!-- katanuki-enable -->\n", nil},
		"the tone of the document": {"書く。\n\n<!-- katanuki-disable -->\n\n書きます。読みます。\n\n<!-- katanuki-enable -->\n", nil},
		"a comment in code":        {"```\n<!-- katanuki-disable -->\n```\n\n`<!-- katanuki-disable -->` と早めに書く。\n", []string{"早めに"}},
		"another comment":          {"<!-- 早めに直す -->\n\n早めに書く。\n", []string{"早めに"}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := texts(check(t, e, tt.source)); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPassageErrors(t *testing.T) {
	e := passageEngine(t)
	for source, want := range map[string]string{
		"書く。\n\n<!-- katanuki-disable -->\n":                            "3: katanuki-disable needs katanuki-enable",
		"<!-- katanuki-enable -->\n":                                    "1: there is no katanuki-disable",
		"<!-- katanuki-disable none -->\n\n<!-- katanuki-enable -->\n":  `1: katanuki-disable names "none"`,
		"<!-- katanuki-disable -->\n\n<!-- katanuki-disable soon -->\n": "3: write katanuki-enable before",
		"<!-- katanuki-disable -->\n\n<!-- katanuki-enable soon -->\n":  "3: write katanuki-enable without a rule",
		"<!-- katanuki-ignore -->\n":                                    "1: unknown comment katanuki-ignore",
	} {
		_, err := e.Check(source, true)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want %s", source, err, want)
		}
	}
}

func TestPassageOfARuleWithoutID(t *testing.T) {
	e := newEngine(t, "早めに: すぐ")
	source := "<!-- katanuki-disable okonau -->\n\n早めに書く。\n\n<!-- katanuki-enable -->\n"
	if got := texts(check(t, e, source)); !slices.Equal(got, []string{"早めに"}) {
		t.Errorf("got %q", got)
	}
}
