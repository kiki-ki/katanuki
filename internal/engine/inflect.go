package engine

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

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
	ichidan = endings{mizenU: "よう", katei: "れ", meirei: "ろ"}
	suru    = endings{
		mizenNai: "し", mizenZu: "せ", mizenReru: "さ", mizenU: "しよう", shushiMai: "し",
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

	irregularVerbs = []string{"下さる", "為さる", "いらっしゃる", "仰る", "しゃる", "御座る", "呉れる", "請う", "問う", "訪う", "恋う"}

	stativeVerbs = []string{"有る", "要る", "出来る", "分かる", "見える", "聞こえる", "足りる", "異なる", "違う", "済む"}
)

func isIchidan(t morph.Token) bool {
	return strings.Contains(t.Type, "一段") || t.Type == "助動詞-レル"
}

func isGodan(t morph.Token) bool { return strings.HasPrefix(t.Type, "五段") }

func withoutLast(s string) string {
	_, last := utf8.DecodeLastRuneInString(s)
	return s[:len(s)-last]
}

func conjugate(verb morph.Token) (stem string, ends endings, ok bool) {
	stem = withoutLast(verb.Base)
	end := verb.Base[len(stem):]
	switch {
	case verb.Base == "する":
		return "", suru, true
	case slices.Contains(irregularVerbs, verb.Lemma):
		return "", ends, false
	case isIchidan(verb):
		return stem, ichidan, true
	case !isGodan(verb):
		return "", ends, false
	}
	row := godan[end]
	if verb.Lemma == "行く" {
		row.beforeTa = "っ"
	}
	kana := strings.Split(row.kana, "")
	a, i, u, e, o := kana[0], kana[1], end, kana[3], kana[4]
	return stem, endings{
		mizenNai: a, mizenZu: a, mizenReru: a, mizenU: o + "う", shushiMai: u,
		renyoMasu: i, renyoTa: row.beforeTa, katei: e, meirei: e,
	}, true
}

func adjectiveStem(adjective morph.Token) string {
	if adjective.Base == "いい" {
		return "よ"
	}
	return strings.TrimSuffix(adjective.Base, "い")
}

func slotOf(from, next morph.Token) (slot, bool) {
	form := from.Form
	switch {
	case form == "命令形":
		return meirei, next.POS != "助動詞" && next.Surface != "ども"
	case form == "仮定形-一般":
		return katei, true
	case next.POS == "動詞" && slices.Contains([]string{"れる", "られる", "せる", "させる"}, next.Base):
		return mizenReru, true
	case next.Surface == "まい":
		return shushiMai, true
	case isNegative(next):
		return mizenNai, true
	case next.Lemma == "ず":
		return mizenZu, true
	case strings.HasPrefix(form, "連用"):
		if followsTa(next) {
			return renyoTa, true
		}
		return renyoMasu, form == "連用形-一般" && next.Surface != "よ" && (from.Base == "する" || !mayFormCompound(next))
	case form == "意志推量形":
		return mizenU, strings.HasSuffix(from.Surface, "う")
	case !strings.HasPrefix(form, "未然"):
		return 0, false
	}
	return mizenNai, true
}

func mayFormCompound(t morph.Token) bool {
	switch t.POS {
	case "動詞":
		return !slices.Contains([]string{"始める", "続ける", "終わる", "終える", "過ぎる", "直す", "得る", "為さる"}, t.Lemma)
	case "助詞":
		return slices.Contains([]string{"は", "が", "を", "の", "と", "や", "で", "に", "から", "まで"}, t.Surface)
	case "接続詞":
		return true
	}
	if slices.Contains([]string{"/", "／", "・"}, t.Surface) {
		return true
	}
	if !t.IsNoun() || t.Sub == "助動詞語幹" || slices.Contains([]string{"次第", "がち"}, t.Surface) {
		return false
	}
	first, _ := utf8.DecodeRuneInString(t.Surface)
	return unicode.In(first, unicode.Han, unicode.Hiragana, unicode.Katakana)
}

func followsTa(t morph.Token) bool {
	switch t.POS {
	case "助詞":
		return slices.Contains([]string{"て", "で", "たり", "だり", "たって", "だって"}, t.Surface)
	case "動詞":
		return slices.Contains([]string{"てる", "てく", "とく", "ちゃう", "ちまう", "てらっしゃる"}, t.Lemma)
	}
	return t.Type == "助動詞-タ"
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
		return withoutLast(word.Base) + strings.TrimPrefix(from.Surface, withoutLast(from.Base)), nextSurface, true
	case brokenByNegative(from, word, next):
		return "", "", false
	case from.Surface == "す" && word.Base == "する":
		return "す", nextSurface, true
	case from.EndsClause():
		return word.Base, nextSurface, from.Surface == from.Base || from.Surface == "す"
	case word.InflectsAsAdjective():
		ending, known := adjective[from.Form]
		if word.Lemma == "良い" && from.Form == "語幹-一般" && next.Surface == "そう" {
			ending = "さ"
		}
		return adjectiveStem(word) + ending, nextSurface, known
	}
	stem, ends, known := conjugate(word)
	at, readable := slotOf(from, next)
	if !known || !readable || at == mizenNai && word.Lemma == "有る" {
		return "", "", false
	}
	switch at {
	case meirei:
		if literary := strings.HasSuffix(from.Surface, "よ"); literary && word.Base == "する" {
			return "せよ", nextSurface, true
		} else if literary && isIchidan(word) {
			return stem + "よ", nextSurface, true
		}
	case renyoTa:
		nextSurface = setVoice(nextSurface, isGodan(word) && strings.ContainsAny(word.Base[len(word.Base)-len("む"):], "ぐぬぶむ"))
	case mizenReru:
		if strings.HasSuffix(next.Base, "れる") && slices.Contains(stativeVerbs, word.Lemma) {
			return "", "", false
		}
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
	return p, ok && !slices.Contains(stativeVerbs, verb.Lemma)
}
