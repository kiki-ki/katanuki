package engine

import (
	"fmt"
	"regexp"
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
	paragraph  bool
}

const terminators = "。！？"

var kana = regexp.MustCompile(`\p{Hiragana}`)

func split(b doc.Block, ts []morph.Token) (sentences []sentence) {
	first, depth, breaks := 0, 0, b.Breaks
	for i, t := range ts {
		for len(breaks) > 0 && t.Start >= breaks[0] {
			first, depth, breaks = i, 0, breaks[1:]
		}
		for _, r := range t.Surface {
			switch r {
			case '(', '（':
				depth++
			case ')', '）':
				depth = max(0, depth-1)
			}
		}
		last, _ := utf8.DecodeLastRuneInString(t.Surface)
		if !strings.ContainsRune(terminators, last) {
			continue
		}
		text := b.Text[ts[first].Start:t.End]
		if kana.MatchString(text) {
			var tone rule.Tone
			if last == '。' && depth == 0 {
				tone = toneOf(ts[first : i+1])
			}
			sentences = append(sentences, sentence{
				start:     b.SourceOffsets[ts[first].Start],
				end:       b.SourceOffsets[t.End-1] + 1,
				length:    utf8.RuneCountInString(text),
				tone:      tone,
				paragraph: b.Paragraph,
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
		if ts[i].POS != "助動詞" {
			break
		}
	}
	if last.Form == "基本形" {
		return rule.Plain
	}
	return ""
}

func trimEnding(ts []morph.Token) []morph.Token {
	for len(ts) > 0 {
		last := len(ts) - 1
		if s := ts[last].Surface; strings.HasPrefix(s, ")") || strings.HasPrefix(s, "）") {
			for last > 0 && ts[last].Surface != "(" && ts[last].Surface != "（" {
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
	report := func(s sentence, note string) {
		found = append(found, Finding{Start: s.start, End: s.end, Text: source[s.start:s.end], Action: Revise, Note: note, Rule: r})
	}
	if limit := r.Style.MaxSentenceLength; limit > 0 {
		for _, s := range sentences {
			if s.length > limit {
				report(s, fmt.Sprintf("%d 字ある。%d 字までに分けられないか", s.length, limit))
			}
		}
	}
	if r.Style.Tone != "" {
		want, reason := r.Style.Tone, ""
		if want == rule.Auto {
			want, reason = majority(sentences), "この文書に多い"
		}
		for _, s := range sentences {
			if s.paragraph && s.tone != "" && s.tone != want {
				report(s, fmt.Sprintf("文体を%s%sにそろえられないか", reason, want))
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
