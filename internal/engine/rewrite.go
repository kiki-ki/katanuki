package engine

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/kiki-ki/katanuki/internal/doc"
	"github.com/kiki-ki/katanuki/internal/morph"
)

const (
	partOfPreceding = "may be part of a compound with the preceding word"
	partOfFollowing = "may be part of a compound with the following word"
	linkMayBreak    = "a link to this text may break"
	interrupted     = "a line break or markup is in the middle"
)

type rewriting struct {
	candidates []string
	end        int
	inflected  bool
	word       inflectedWord
}

type inflectedWord struct {
	class morph.Class
	at    int
}

func (m match) rewrite(text string, ts []morph.Token) rewriting {
	return m.rewriteWith(func(start, end int) string { return text[start:end] }, ts)
}

func (m match) rewriteWith(captured func(start, end int) string, ts []morph.Token) rewriting {
	last := ts[m.end-1]
	var next morph.Token
	if m.end < len(ts) && ts[m.end].Start == last.End {
		next = ts[m.end]
	}
	final := m.pattern.from[len(m.pattern.from)-1]
	word := final.word
	plainNegative := word.Class == morph.Auxiliary && last.EndsClause() && next.Surface != "で"
	inflects := word.Inflects() && !plainNegative
	sameClass := final.kind != "" || word.Inflects() == last.Inflects() || word.Form == last.Form
	predicate := !word.Inflects() && last.InflectsAsAdjective() && (next.Base == "なる" || next.Surface == "て" || next.IsNegative())
	splitHere := (word.Class == morph.Conjunction || word.Class == morph.Particle) && len(m.captures) == 0 && m.end-m.start > len(m.pattern.from)
	r := rewriting{end: last.End, inflected: sameClass && !predicate && !splitHere}
	var tails []string
	for _, to := range m.pattern.to {
		output := to.template
		if len(m.captures) > 0 {
			output = variable.ReplaceAllStringFunc(output, func(s string) string {
				c := m.captures[strings.Trim(s, "<>")]
				return captured(ts[c[0]].Start, ts[c[1]-1].End)
			})
		}
		tail := next.Surface
		if inflects {
			output = strings.TrimSuffix(output, to.last.Surface)
			word, ok := to.last, to.last.Inflects() && to.last.Form != morph.Volitional
			if ok && m.potential {
				word, ok = morph.Potential(word)
			}
			head := to.last.Surface
			if ok {
				var h, t string
				if h, t, ok = morph.Inflect(word, last, next); ok {
					head, tail = h, t
					r.word = inflectedWord{word.Class, len(output)}
				}
			}
			r.inflected = r.inflected && ok
			output += head
		}
		if tail != next.Surface {
			r.end = next.End
		}
		r.candidates, tails = append(r.candidates, output), append(tails, tail)
	}
	if r.end > last.End {
		for i := range r.candidates {
			r.candidates[i] += tails[i]
		}
	}
	return r
}

func (m match) alreadyRight(text string, ts []morph.Token) bool {
	if len(m.pattern.to) != 1 {
		return false
	}
	r := m.rewrite(text, ts)
	return r.candidates[0] == text[ts[m.start].Start:r.end]
}

func (e *Engine) doubt(b doc.Block, ts []morph.Token, m match, text string, r rewriting) (string, error) {
	start, output := ts[m.start].Start, r.candidates[0]
	switch {
	case !r.inflected:
		return "cannot inflect the replacement to match", nil
	case text != b.Text[start:r.end]:
		return interrupted, nil
	case b.IsReferenced(start, r.end):
		return linkMayBreak, nil
	case m.pattern.spellingOnly:
		return spellingRisk(b.Text, start, ts[m.end-1].End, output), nil
	}
	borders := []int{m.start, m.end}
	for _, c := range m.captures {
		borders = append(borders, c[0], c[1])
	}
	if slices.ContainsFunc(borders, func(i int) bool { return i < len(ts) && ts[i].GuessedStart }) {
		return "the dictionary does not know the whole word", nil
	}
	if reason := risk(ts, m, output); reason != "" {
		return reason, nil
	}
	after, err := e.analyze(b.Text[:start] + output + b.Text[r.end:])
	switch {
	case err != nil:
		return "", err
	case !splitsAlike(ts, after, start, r.end, output):
		return "would change how the words around it are split", nil
	case !r.word.readIn(after, start):
		return "the inflected replacement reads as another word", nil
	}
	return "", nil
}

func risk(ts []morph.Token, m match, output string) string {
	i := m.start
	first, last := ts[i], ts[m.end-1]
	noun := func(k int) bool { return k >= 0 && k < len(ts) && (ts[k].IsNoun() || ts[k].Class == morph.Pronoun) }
	nominal := takesAdnominal(ts[i:m.end])
	startsNoun := first.IsNoun() || first.IsPrefix() && noun(i+1)
	if first.IsPrefix() && (first.Surface == "ご" || first.Surface == "お") {
		return "would break an honorific form"
	}
	if i > 0 {
		prev := ts[i-1]
		countsTimes := last.Inflects() && slices.Contains([]string{"度", "回", "再度", "毎回"}, prev.Surface)
		verb := first.Class == morph.Verb && !slices.Contains([]string{"為る", "出来る", "下さる", "頂く", "頂ける"}, first.Lemma)
		touching := prev.End == first.Start && !countsTimes
		listed := prev.Surface == "・" || prev.Surface == "／" || prev.Surface == "/"
		nounAndComma := func(k int) bool {
			return k > 0 && isComma(ts[k]) && noun(k-1) && !ts[k-1].IsAdverbial()
		}
		joined := slices.Contains([]string{"と", "や", "とか", "たり", "だり", "なり", "やら"}, prev.Surface) ||
			prev.Class == morph.Conjunction && (noun(i-2) || nounAndComma(i-2)) || nounAndComma(i-1)
		if touching && (first.Class == morph.Suffix || verb && prev.IsNoun() && !prev.IsAdverbial() && !prev.IsNumeral() && !prev.IsCounter()) {
			return partOfPreceding
		}
		if verb && prev.Surface == "の" && last.Form == morph.Continuative && (m.end == len(ts) || ts[m.end].EndsSentence()) {
			return "the preceding words may modify the noun"
		}
		if startsNoun {
			if touching && prev.Class == morph.Verb && prev.Form == morph.Continuative && prev.Base != "する" {
				return partOfPreceding
			}
			if (touching && (noun(i-1) || prev.IsPrefix()) || listed || joined) && !strings.HasPrefix(output, first.Surface) {
				return partOfPreceding
			}
			if nominal && (joined || listed) {
				return "may be listed together with the preceding word"
			}
		}
		if nominal && (prev.Class == morph.Particle && prev.Surface == "の" || prev.Class == morph.Adnominal || prev.Surface == "あの" || prev.Class == morph.Auxiliary && prev.Form != morph.ContinuativeNi ||
			prev.EndsClause() || prev.Surface == "を" || prev.Surface == "という" || closesBracket(prev) || isComma(prev) && continuesAfterComma(ts[:i-1])) {
			return "the preceding words may modify the noun"
		}
	}
	captured, ok := m.captures[m.pattern.from[0].name]
	words := captured[1] - captured[0]
	if first.IsPrefix() {
		words--
	}
	compound := ok && words > 1
	if nominal && compound {
		return "a compound may read unnaturally as a verb"
	}
	if noun(m.end-1) && noun(m.end) && ts[m.end].Start == last.End {
		return partOfFollowing
	}
	return ""
}

func isComma(t morph.Token) bool {
	return slices.Contains([]string{"、", "，", "､", ","}, t.Surface)
}

func closesBracket(t morph.Token) bool {
	last, _ := utf8.DecodeLastRuneInString(t.Surface)
	return unicode.In(last, unicode.Pe, unicode.Pf) || last == '"' || last == '\''
}

func continuesAfterComma(before []morph.Token) bool {
	if len(before) == 0 {
		return false
	}
	last, rest := before[len(before)-1], before[:len(before)-1]
	switch last.Class {
	case morph.Adnominal:
		return true
	case morph.Conjunction:
		return len(rest) > 0 && (rest[len(rest)-1].IsNoun() || isComma(rest[len(rest)-1]))
	case morph.Particle:
		return !last.IsConjunctiveParticle() && slices.Contains([]string{"の", "と", "や", "か", "とか", "やら"}, last.Surface)
	}
	namesAction := last.Class == morph.Verb && last.Form == morph.Continuative && len(rest) > 0 && rest[len(rest)-1].Surface == "の"
	return namesAction || last.EndsClause() || closesBracket(last)
}

func takesAdnominal(matched []morph.Token) bool {
	k := slices.IndexFunc(matched, func(t morph.Token) bool { return !t.IsNoun() && !t.IsPrefix() })
	return k > 0 && matched[k].Class == morph.Particle && (matched[k].Surface == "を" || matched[k].Surface == "が")
}

func (w inflectedWord) readIn(ts []morph.Token, start int) bool {
	return w.class == "" || slices.ContainsFunc(ts, func(t morph.Token) bool { return t.Start == start+w.at && t.Class == w.class })
}

func splitsAlike(ts, after []morph.Token, start, end int, output string) bool {
	shift := len(output) - (end - start)
	spans := func(ts []morph.Token, start, end, shift int) (r [][2]int) {
		for _, t := range ts {
			if t.End <= start {
				r = append(r, [2]int{t.Start, t.End})
			} else if t.Start >= end {
				r = append(r, [2]int{t.Start - shift, t.End - shift})
			}
		}
		return r
	}
	return slices.Equal(spans(ts, start, end, 0), spans(after, start, start+len(output), shift))
}
