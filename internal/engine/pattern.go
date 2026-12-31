package engine

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/kiki-ki/katanuki/internal/doc"
	"github.com/kiki-ki/katanuki/internal/morph"
	"github.com/kiki-ki/katanuki/internal/rule"
)

const (
	action = "action"
	noun   = "noun"
	number = "number"
)

type element struct {
	kind string
	name string
	word morph.Token
	text string
}

type target struct {
	template string
	last     morph.Token
}

type pattern struct {
	rule         rule.Rule
	from         []element
	to           []target
	spellingOnly bool
	kanaOnly     bool
}

var (
	variable = regexp.MustCompile(`<(([^<>]*?)\d*)>`)
	samples  = map[string][]string{action: {"調査", "検討"}, noun: {"部署", "都市"}, number: {"20", "30"}}
)

func kinds() []string { return slices.Sorted(maps.Keys(samples)) }

func (e *Engine) compile(r rule.Rule, wording string) (pattern, error) {
	p := pattern{rule: r, spellingOnly: changesOnlySpelling(r, wording)}
	used := map[string]string{}
	count := map[string]int{}
	var filled strings.Builder
	at, variables := 0, map[int]element{}
	for _, m := range variable.FindAllStringSubmatchIndex(wording, -1) {
		name, kind := wording[m[2]:m[3]], wording[m[4]:m[5]]
		if samples[kind] == nil {
			return p, fmt.Errorf("<%s> is not a variable; use <%s>, or a name such as <action2> for a second one", name, strings.Join(kinds(), ">, <"))
		}
		if count[kind] == len(samples[kind]) || used[name] != "" {
			return p, fmt.Errorf("a variable is repeated, or there are too many of one kind: %s", rule.Quote(wording))
		}
		used[name] = samples[kind][count[kind]]
		count[kind]++
		filled.WriteString(wording[at:m[0]])
		variables[filled.Len()] = element{kind: kind, name: name}
		filled.WriteString(used[name])
		at = m[1]
	}
	filled.WriteString(wording[at:])
	words, err := e.analyzer.Analyze(filled.String())
	if err != nil {
		return p, err
	}
	if len(words) == 0 {
		return p, fmt.Errorf("no words in %s", rule.Quote(wording))
	}
	if last := &words[len(words)-1]; last.InflectsAsAdjective() && last.Form == morph.Continuative {
		last.Class = morph.Adverb
	}
	seen := 0
	for _, w := range words {
		el := element{word: w}
		if h, ok := variables[w.Start]; ok && slices.Contains(samples[h.kind], w.Surface) {
			w.Surface, w.Base, w.Lemma = doc.Object, doc.Object, doc.Object
			h.word = w
			el = h
			seen++
		}
		p.from = append(p.from, el)
	}
	if seen != len(variables) {
		return p, fmt.Errorf("cannot tell where the variables end: %s", rule.Quote(wording))
	}
	for i, el := range slices.Backward(p.from) {
		if el.kind == "" && (i < len(p.from)-1 || !el.word.Inflects()) {
			p.from[i].text = el.word.Surface
			if i < len(p.from)-1 {
				p.from[i].text += p.from[i+1].text
			}
		}
	}
	for _, to := range r.Candidates() {
		t, err := e.target(to, used)
		if err != nil {
			return p, err
		}
		p.to = append(p.to, t)
	}
	p.kanaOnly = p.respellsInKana()
	return p, nil
}

func (p *pattern) words() (ts []morph.Token) {
	for _, el := range p.from {
		ts = append(ts, el.word)
	}
	return ts
}

func (e *Engine) target(text string, used map[string]string) (target, error) {
	unknown := ""
	sample := variable.ReplaceAllStringFunc(text, func(s string) string {
		name := variable.FindStringSubmatch(s)[1]
		if used[name] == "" {
			unknown = s
		}
		return used[name]
	})
	if unknown != "" {
		return target{}, fmt.Errorf("%s is not in match", unknown)
	}
	words, err := e.analyzer.Analyze(sample)
	if err != nil {
		return target{}, err
	}
	if len(words) == 0 {
		return target{}, fmt.Errorf("no words in %s", rule.Quote(text))
	}
	return target{text, words[len(words)-1]}, nil
}

// UniDic gives 見る and 診る one lemma, so the lemma alone does not tell whether the two are one word.
func (p *pattern) spelledDifferently(e int, t *morph.Token) bool {
	w := &p.from[e].word
	atStart := e == 0 && w.Lemma != "出来る" && !w.IsFormalNoun()
	if atStart || w.Class != t.Class || w.Conjugation != t.Conjugation || w.Lemma != t.Lemma || w.Reading != t.Reading {
		return false
	}
	mine, theirs := kanji(w.Base), kanji(t.Base)
	if mine != "" && theirs != "" {
		return mine == theirs
	}
	helped := p.from[:e]
	if e > 0 && helped[e-1].word.Surface == "も" {
		helped = helped[:e-1]
	}
	afterTe := len(helped) > 0 && slices.Contains([]string{"て", "で"}, helped[len(helped)-1].word.Surface)
	reason := e > 0 && w.Surface == "わけ" && t.Surface == "訳"
	return afterTe || reason || w.Lemma == "出来る" || w.IsFormalNoun() && t.IsFormalNoun()
}

func negatesPredicate(ts []morph.Token, i int) bool {
	if i > 0 && ts[i-1].IsNoun() && ts[i-1].End == ts[i].Start {
		return true
	}
	if i > 0 && slices.Contains([]string{"は", "も"}, ts[i-1].Surface) {
		i--
	}
	if i == 0 {
		return false
	}
	prev := ts[i-1]
	return prev.InflectsAsAdjective() || prev.Class == morph.Auxiliary || prev.Surface == "て" || prev.Surface == "で"
}

func kanji(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Han, r) {
			return r
		}
		return -1
	}, s)
}

type match struct {
	pattern   *pattern
	start     int
	end       int
	captures  map[string][2]int
	potential bool
}

func (p *pattern) match(ts []morph.Token, i int) (match, bool) {
	m := match{pattern: p, start: i}
	if p.kanaOnly && (ts[i].Lemma != p.from[0].word.Lemma || !mayWriteInKana(ts, i)) {
		return m, false
	}
	if only := p.from[0].word; len(p.from) == 1 && !p.kanaOnly && only.Class == morph.Adjective && only.IsNegative() && negatesPredicate(ts, i) {
		return m, false
	}
	var walk func(e, i int) bool
	walk = func(e, i int) bool {
		if e == len(p.from) {
			m.end = i
			return true
		}
		if i >= len(ts) {
			return false
		}
		el, t := &p.from[e], &ts[i]
		if el.kind != "" {
			end := i
			for end < len(ts) && fits(el.kind, &ts[end], end == i) {
				end++
			}
			for ; end > i; end-- {
				last := &ts[end-1]
				verbalBySuru := last.IsNoun() && e+1 < len(p.from) && p.from[e+1].word.Base == "する"
				if el.kind == action && !last.TakesSuru() && !verbalBySuru || el.kind == noun && !last.IsNoun() {
					continue
				}
				if walk(e+1, end) {
					if m.captures == nil {
						m.captures = map[string][2]int{}
					}
					m.captures[el.name] = [2]int{i, end}
					return true
				}
			}
			return false
		}
		if e == len(p.from)-1 && el.word.Inflects() {
			if t.Class == el.word.Class && t.Base == el.word.Base || p.spelledDifferently(e, t) ||
				e > 0 && el.word.Base == "ない" && t.Base == "ない" {
				return walk(e+1, i+1)
			}
			if e > 0 && el.word.Base == "する" && t.Class == morph.Verb && (t.Base == "できる" || t.Base == "出来る") {
				m.potential = true
				return walk(e+1, i+1)
			}
			return false
		}
		if (el.word.Surface == t.Surface || el.word.Form == t.Form && p.spelledDifferently(e, t)) && walk(e+1, i+1) {
			return true
		}
		// The dictionary may split an unknown word such as サインイン differently in
		// each sentence, so compare the text up to a border that both sides share.
		want, got := 0, 0
		for k := e; k < len(p.from) && p.from[k].text != ""; k++ {
			want += len(p.from[k].word.Surface)
			for got < want && i < len(ts) && (got == 0 || ts[i-1].End == ts[i].Start) {
				if !strings.HasPrefix(el.text[got:], ts[i].Surface) {
					return false
				}
				got += len(ts[i].Surface)
				i++
			}
			if got == want && walk(k+1, i) {
				return true
			}
		}
		return false
	}
	ok := walk(0, i)
	return m, ok
}

func fits(kind string, t *morph.Token, first bool) bool {
	switch kind {
	case number:
		return t.IsNumeral() && t.Lemma != "幾"
	default:
		return t.IsNoun() && !t.IsFormalNoun() || first && t.IsPrefix() && t.Surface != "各"
	}
}
