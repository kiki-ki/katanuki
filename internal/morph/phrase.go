package morph

// UniDic splits these fixed phrases into short units. A rule for また or よる must not match inside them,
// so each is one word here.
var phrases = func() map[string]Token {
	words := map[string]Token{}
	add := func(like Token, surfaces ...string) {
		for _, s := range surfaces {
			like.Surface, like.Lemma, like.Base = s, s, s
			words[s] = like
		}
	}
	add(Token{POS: "接続詞"}, "または", "又は", "ならびに", "並びに", "それでは", "それでも", "しかしながら")
	add(Token{POS: "副詞"}, "なおも", "できるだけ")
	add(Token{POS: "助詞"}, "とか", "として", "とともに", "かどうか", "ものの", "によって", "により", "において", "に対して", "に対し", "に関して", "に関し",
		"について", "にとって", "に従って", "にしたがって")
	add(Token{POS: "助詞", Form: "連体形-一般"}, "という", "といった", "による", "における", "に対する", "に関する")
	return words
}()

const longestPhrase = 3

func joinPhrases(text string, tokens []Token) []Token {
	joined := tokens[:0]
	for i := 0; i < len(tokens); i++ {
		t := tokens[i]
		for n := min(longestPhrase, len(tokens)-i); n > 1; n-- {
			last := tokens[i+n-1]
			if phrase, ok := phrases[text[t.Start:last.End]]; ok {
				phrase.Start, phrase.End = t.Start, last.End
				t = phrase
				i += n - 1
				break
			}
		}
		joined = append(joined, t)
	}
	return joined
}
