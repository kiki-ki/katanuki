package morph

import (
	"slices"
	"strings"
)

type phrase struct {
	Token
	opens bool
}

// UniDic splits these fixed phrases into short units. A rule for また or する must not match inside them,
// so each is one word here. The list is for grammatical phrases only; vocabulary belongs in the dictionary.
var phrases = func() map[string]phrase {
	words := map[string]phrase{}
	add := func(like phrase, surfaces string) {
		for s := range strings.FieldsSeq(surfaces) {
			like.Surface, like.Lemma, like.Base = s, s, s
			words[s] = like
		}
	}
	conjunction, adverb, particle := Token{POS: "接続詞"}, Token{POS: "副詞"}, Token{POS: "助詞"}
	add(phrase{Token: conjunction}, "または 又は ならびに 並びに ないしは しかしながら それとも なぜなら")
	add(phrase{Token: conjunction, opens: true}, `それでは それでも それから そこで ところで ところが すると そうすると そうして
		したがって 従って だから では でも`)
	add(phrase{Token: adverb}, `少なくとも 必ずしも できるだけ いつでも いつも なんとか なおも それほど まもなく もう一度 どうしても
		依然として そのまま このまま なんとなく もしかしたら 前もって 常に 同時に 互いに 次に`)
	add(phrase{Token: Token{POS: "名詞", Sub: "普通名詞", Detail: "副詞可能"}}, "その後 その間 その他")
	add(phrase{Token: Token{POS: "名詞", Sub: "普通名詞", Detail: "一般"}}, "そのもの 見た目")
	add(phrase{Token: Token{POS: "連体詞"}}, "こうした そうした 何らかの なんらかの")
	add(phrase{Token: particle}, `ものの とか かも かどうか として とともに と共に について によって により において にとって に対して に対し
		に関して に関し に従って にしたがって にわたって にわたり にあたって にあたり につれて を通じて を通して`)
	particle.Form = "連体形-一般"
	add(phrase{Token: particle}, "という といった による における に対する に関する にわたる")
	return words
}()

const longestPhrase = 4

func joinPhrases(text string, tokens []Token) []Token {
	joined := tokens[:0]
	for i := 0; i < len(tokens); i++ {
		t := tokens[i]
		for n := min(longestPhrase, len(tokens)-i); n > 1; n-- {
			p, ok := phrases[text[t.Start:tokens[i+n-1].End]]
			if ok && p.fits(joined, tokens[i+n:]) {
				p.Start, p.End = t.Start, tokens[i+n-1].End
				t = p.Token
				i += n - 1
				break
			}
		}
		joined = append(joined, t)
	}
	return joined
}

// fits tells a phrase from the same letters used as a verb or a clause, as in 場合による。 and 必要としている.
func (p phrase) fits(before, after []Token) bool {
	if p.opens && len(before) > 0 && !before[len(before)-1].EndsSentence() {
		return false
	}
	if p.Surface == "として" && len(before) > 0 && before[len(before)-1].Form == "意志推量形" {
		return false
	}
	if len(after) == 0 {
		return p.Surface != "ものの"
	}
	next := after[0]
	switch {
	case p.Surface == "ものの":
		return next.Surface == "、"
	case p.POS == "接続詞":
		return next.Base != "ない"
	case p.POS != "助詞":
		return true
	case p.EndsClause():
		return !next.EndsSentence() && next.POS != "助動詞" && next.Surface != "と"
	}
	return next.POS != "助動詞" && !slices.Contains([]string{"いる", "おる", "おく", "しまう"}, next.Base)
}
