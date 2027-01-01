package engine

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/kiki-ki/katanuki/internal/doc"
	"github.com/kiki-ki/katanuki/internal/morph"
	"github.com/kiki-ki/katanuki/internal/rule"
)

type sentence struct {
	start, end int
	length     int
	tone       rule.Tone
	singleTari bool
	paragraph  bool
}

var (
	kana      = regexp.MustCompile(`\p{Hiragana}`)
	latinName = regexp.MustCompile(`[A-Za-z\x{FFFC}][!?]+$`)
	resumed   = regexp.MustCompile(`^(?:$|[\s\p{Hiragana}\p{Katakana}\p{Han}「『（(])`)

	formsOfSuru = []string{"為る", "出来る", "為さる", "致す"}
)

func terminates(before, after string) bool {
	last, _ := utf8.DecodeLastRuneInString(before)
	return strings.ContainsRune("。！？", last) ||
		strings.ContainsRune("!?", last) && resumed.MatchString(after) && (after == "" || !latinName.MatchString(before))
}

type span struct{ open, close int }

func parentheses(text string) (pairs []span) {
	var opened []int
	for i, r := range text {
		switch r {
		case '(', '（':
			opened = append(opened, i)
		case ')', '）':
			if n := len(opened); n > 0 {
				pairs, opened = append(pairs, span{opened[n-1], i}), opened[:n-1]
			}
		}
	}
	return pairs
}

func split(b doc.Block, ts []morph.Token) (sentences []sentence) {
	first, breaks, asides := 0, b.Breaks, parentheses(b.Text)
	for i, t := range ts {
		for len(breaks) > 0 && t.Start >= breaks[0] {
			first, breaks = i, breaks[1:]
		}
		if first == i && strings.Trim(t.Surface, ")）\u3000") == "" {
			first++
			continue
		}
		end := len(strings.TrimRight(b.Text[:t.End], "「『（("))
		start := ts[first].Start
		if end < start || !terminates(b.Text[:end], b.Text[end:]) {
			continue
		}
		within := func(p span) bool { return p.open < end && end <= p.close }
		if slices.ContainsFunc(asides, func(p span) bool { return within(p) && p.open > start }) {
			continue
		}
		text := b.Text[start:end]
		if kana.MatchString(text) {
			from, to := b.Source(start, end)
			var tone rule.Tone
			if strings.HasSuffix(text, "。") && !slices.ContainsFunc(asides, within) {
				tone = toneOf(ts[first : i+1])
			}
			sentences = append(sentences, sentence{
				start:      from,
				end:        to,
				length:     utf8.RuneCountInString(text),
				tone:       tone,
				singleTari: hasSingleTari(ts[first : i+1]),
				paragraph:  b.Paragraph,
			})
		}
		first = i + 1
	}
	return sentences
}

func toneOf(ts []morph.Token) rule.Tone {
	ts = trimEnding(ts)
	if len(ts) == 0 {
		return ""
	}
	last := ts[len(ts)-1]
	for i := len(ts) - 1; i >= 0; i-- {
		if ts[i].IsPolite() {
			return rule.Polite
		}
		if ts[i].Class != morph.Auxiliary {
			break
		}
	}
	if last.EndsClause() || last.Form == morph.Volitional {
		return rule.Plain
	}
	return ""
}

func hasSingleTari(ts []morph.Token) bool {
	count, example := 0, false
	for i, t := range ts {
		if t.Class != morph.Particle || t.Surface != "たり" && t.Surface != "だり" {
			continue
		}
		count++
		next := ts[min(i+1, len(ts)-1)]
		example = slices.Contains(formsOfSuru, next.Lemma) || next.Class == morph.Particle ||
			next.EndsSentence() && next.Surface != "、" && next.Surface != "，"
	}
	return count == 1 && !example
}

func unclosed(s string) (n int) {
	for _, r := range s {
		switch r {
		case ')', '）':
			n++
		case '(', '（':
			n--
		}
	}
	return n
}

func trimEnding(ts []morph.Token) []morph.Token {
	for len(ts) > 0 {
		last := len(ts) - 1
		if s := ts[last].Surface; strings.HasPrefix(s, ")") || strings.HasPrefix(s, "）") {
			for depth := unclosed(s); last > 0 && depth > 0; depth += unclosed(ts[last].Surface) {
				last--
			}
		} else if !ts[last].EndsSentence() {
			break
		}
		ts = ts[:last]
	}
	return ts
}

func checkStyle(source string, sentences []sentence, r rule.Rule) (found []Finding) {
	report := func(s sentence, message string) {
		found = append(found, Finding{Start: s.start, End: s.end, Text: source[s.start:s.end], Action: UsualAction(r), Message: message, Rule: r})
	}
	if limit := r.Style.MaxSentenceLength; limit > 0 {
		for _, s := range sentences {
			if s.length > limit {
				report(s, fmt.Sprintf("%d characters; split it to fit within %d", s.length, limit))
			}
		}
	}
	if r.Style.RepeatTari {
		for _, s := range sentences {
			if s.singleTari {
				report(s, "たり is used only once; add it to the last item too")
			}
		}
	}
	if r.Style.Tone != "" {
		want, reason := r.Style.Tone, ""
		if want == rule.Auto {
			want, reason = majority(sentences), " to match this document"
		}
		for _, s := range sentences {
			if s.paragraph && s.tone != "" && s.tone != want {
				report(s, fmt.Sprintf("rewrite in %s%s", want, reason))
			}
		}
	}
	return found
}

func majority(sentences []sentence) (most rule.Tone) {
	count := map[rule.Tone]int{}
	for _, s := range sentences {
		if !s.paragraph || s.tone == "" {
			continue
		}
		count[s.tone]++
		if most == "" {
			most = s.tone
		}
	}
	for tone, n := range count {
		if n > count[most] {
			most = tone
		}
	}
	return most
}
