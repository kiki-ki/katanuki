package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/kiki-ki/katanuki/internal/engine"
)

type result struct {
	File        string        `json:"file"`
	Line        int           `json:"line"`
	Column      int           `json:"column"`
	Action      engine.Action `json:"action"`
	Text        string        `json:"text"`
	Suggestions []string      `json:"suggestions,omitempty"`
	Ask         string        `json:"ask,omitempty"`
	Note        string        `json:"note,omitempty"`
	Rule        string        `json:"rule,omitempty"`
}

func print(w io.Writer, results []result, asJSON bool) error {
	if asJSON {
		enc := json.NewEncoder(w)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		return enc.Encode(results)
	}
	for _, r := range results {
		fmt.Fprintln(w, r)
	}
	return nil
}

func (r result) String() string {
	s := fmt.Sprintf("%s:%d:%d: %s: ", r.File, r.Line, r.Column, r.Action)
	text := strings.ReplaceAll(r.Text, "\n", "")
	switch {
	case r.Action == engine.Revise:
		return s + fmt.Sprintf("「%s」: %s [%s]", shorten(text), r.Note, r.Rule)
	case r.Ask != "":
		s += fmt.Sprintf("「%s」: %s", text, r.Ask)
	case len(r.Suggestions) > 0:
		s += fmt.Sprintf("「%s」→「%s」", text, strings.Join(r.Suggestions, "」か「"))
	default:
		s += text
	}
	if r.Note != "" {
		s += "。" + r.Note
	}
	if r.Rule != "" {
		s += " [" + r.Rule + "]"
	}
	return s
}

const shownLength = 30

func shorten(text string) string {
	if r := []rune(text); len(r) > shownLength {
		return string(r[:shownLength]) + "…"
	}
	return text
}

var nextSteps = []struct {
	action engine.Action
	step   string
}{
	{engine.Fix, "katanuki fix で直る"},
	{engine.Suggest, "前後を読んで候補から選ぶ。どれも合わなければ直さない"},
	{engine.Revise, "意味を変えずに書き直す。かえって読みにくくなるなら、そのままにする"},
	{engine.Ask, "問いに答える形に書き直す。答えが文書になければ、推測で書かずに書き手へ聞く"},
}
