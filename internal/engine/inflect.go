package engine

import (
	"slices"
	"strings"

	"github.com/kiki-ki/katanuki/internal/morph"
)

type slot int

const (
	mizenNai slot = iota
	mizenZu
	mizenReru
	mizenU
	shushiMai
	renyoMasu
	renyoTa
	katei
	meirei
	slotCount
)

type endings [slotCount]string

type godanRow struct{ kana, beforeTa string }

var (
	ichidan = endings{katei: "れ", meirei: "ろ"}
	suru    = endings{
		mizenNai: "し", mizenZu: "せ", mizenReru: "さ", mizenU: "し", shushiMai: "し",
		renyoMasu: "し", renyoTa: "し", katei: "すれ", meirei: "しろ",
	}

	godan = map[string]godanRow{
		"く": {"かきくけこ", "い"}, "ぐ": {"がぎぐげご", "い"}, "す": {"さしすせそ", "し"},
		"つ": {"たちつてと", "っ"}, "ぬ": {"なにぬねの", "ん"}, "ぶ": {"ばびぶべぼ", "ん"},
		"む": {"まみむめも", "ん"}, "る": {"らりるれろ", "っ"}, "う": {"わいうえお", "っ"},
	}

	adjective = map[string]string{
		"連用形-一般": "く", "連用形-促音便": "かっ", "仮定形-一般": "けれ", "意志推量形": "かろう", "語幹-一般": "", "語幹-サ": "さ",
	}

	// These verbs have irregular forms such as ください.
	irregularVerbs = []string{"下さる", "為さる", "いらっしゃる", "仰る", "御座る"}
)

func isIchidan(t morph.Token) bool {
	return strings.HasPrefix(t.Type, "上一段") || strings.HasPrefix(t.Type, "下一段")
}

func isGodan(t morph.Token) bool { return strings.HasPrefix(t.Type, "五段") }

func conjugate(verb morph.Token) (stem string, ends endings, ok bool) {
	letters := []rune(verb.Base)
	stem, end := string(letters[:len(letters)-1]), string(letters[len(letters)-1])
	switch {
	case verb.Type == "サ行変格":
		return strings.TrimSuffix(verb.Base, "する"), suru, strings.HasSuffix(verb.Base, "する")
	case isIchidan(verb):
		return stem, ichidan, true
	case !isGodan(verb) || slices.Contains(irregularVerbs, verb.Lemma):
		return "", ends, false
	}
	row := godan[end]
	if verb.Lemma == "行く" {
		row.beforeTa = "っ"
	}
	kana := strings.Split(row.kana, "")
	a, i, u, e, o := kana[0], kana[1], end, kana[3], kana[4]
	return stem, endings{
		mizenNai: a, mizenZu: a, mizenReru: a, mizenU: o, shushiMai: u,
		renyoMasu: i, renyoTa: row.beforeTa, katei: e, meirei: e,
	}, true
}

func slotOf(form string, next morph.Token) (slot, bool) {
	switch {
	case strings.HasPrefix(form, "命令"):
		return meirei, true
	case strings.HasPrefix(form, "仮定形"):
		return katei, true
	case next.POS == "助動詞" && slices.Contains([]string{"れる", "られる", "せる", "させる"}, next.Base):
		return mizenReru, true
	case next.Surface == "まい":
		return shushiMai, true
	case next.Base == "ます":
		return renyoMasu, true
	case strings.HasPrefix(form, "連用"):
		if followsTa(next) {
			return renyoTa, true
		}
		return renyoMasu, form == "連用形-一般"
	case form == "意志推量形":
		return mizenU, true
	case !strings.HasPrefix(form, "未然"):
		return 0, false
	case next.Base == "ぬ":
		return mizenZu, true
	}
	return mizenNai, true
}

func followsTa(t morph.Token) bool {
	switch t.POS {
	case "助詞":
		return slices.Contains([]string{"て", "で", "たり", "だり", "たって", "だって"}, t.Surface)
	case "助動詞":
		return t.Type == "助動詞-タ" || slices.Contains([]string{"てる", "でる", "てく", "でく", "とく", "どく", "ちゃう", "じゃう", "ちまう", "じまう"}, t.Base)
	}
	return false
}

func setVoice(s string, voiced bool) string {
	plain, daku := []rune("たてとち"), []rune("だでどじ")
	if !voiced {
		plain, daku = daku, plain
	}
	letters := []rune(s)
	if k := slices.Index(plain, letters[0]); k >= 0 {
		letters[0] = daku[k]
	}
	return string(letters)
}

func isNegative(t morph.Token) bool { return t.Base == "ない" || t.Base == "無い" }

func brokenByNegative(from, word, next morph.Token) bool {
	switch {
	case from.Form == "語幹-一般":
		return isNegative(from) != isNegative(word) && next.Surface != "さ"
	case from.Form == "語幹-サ" || next.Surface == "で":
		return isNegative(from) && !isNegative(word)
	}
	return false
}

func inflect(word, from, next morph.Token) (head, nextSurface string, ok bool) {
	nextSurface = next.Surface
	switch {
	case word.POS != from.POS && (!word.InflectsAsAdjective() || !from.InflectsAsAdjective()):
		return "", "", false
	case slices.Contains(irregularVerbs, word.Lemma) && word.Lemma == from.Lemma:
		ending := strings.TrimPrefix(from.Surface, strings.TrimSuffix(from.Base, "る"))
		return strings.TrimSuffix(word.Base, "る") + ending, nextSurface, true
	case brokenByNegative(from, word, next):
		return "", "", false
	case from.EndsClause():
		return word.Base, nextSurface, true
	case word.InflectsAsAdjective():
		ending, known := adjective[from.Form]
		return strings.TrimSuffix(word.Base, "い") + ending, nextSurface, known
	case next.Surface == "べき":
		if word.Type == "サ行変格" {
			return strings.TrimSuffix(word.Base, "る"), nextSurface, true
		}
		return word.Base, nextSurface, true
	}
	stem, ends, known := conjugate(word)
	at, readable := slotOf(from.Form, next)
	if !known || !readable {
		return "", "", false
	}
	switch at {
	case renyoTa:
		nextSurface = setVoice(nextSurface, isGodan(word) && strings.ContainsAny(word.Base[len(word.Base)-len("む"):], "ぐぬぶむ"))
	case mizenU:
		if isGodan(word) {
			ends[at] += "う"
		} else {
			ends[at] += "よう"
		}
	case mizenReru:
		nextSurface = strings.TrimPrefix(strings.TrimPrefix(nextSurface, "ら"), "さ")
		if isIchidan(word) && strings.HasPrefix(nextSurface, "れ") {
			nextSurface = "ら" + nextSurface
		} else if isIchidan(word) {
			nextSurface = "さ" + nextSurface
		}
	}
	return stem + ends[at], nextSurface, true
}

func potential(verb morph.Token) (morph.Token, bool) {
	stem, ends, ok := conjugate(verb)
	p := morph.Token{POS: "動詞", Type: "下一段"}
	switch {
	case verb.Type == "サ行変格":
		p.Base = stem + "できる"
	case isIchidan(verb):
		p.Base = stem + "られる"
	default:
		p.Base = stem + ends[katei] + "る"
	}
	return p, ok
}
