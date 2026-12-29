package engine

import (
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/kiki-ki/katanuki/internal/morph"
)

// くださる, なさる, いらっしゃる and ござる have irregular forms such as ください.
const specialRaRow = "五段・ラ行特殊"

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
		"基本形": "い", "連用テ接続": "く", "連用デ接続": "い", "連用タ接続": "かっ", "仮定形": "けれ", "未然ウ接続": "かろ", "ガル接続": "",
	}
)

func conjugate(verb morph.Token) (stem string, ends endings, ok bool) {
	letters := []rune(verb.Base)
	stem, end := string(letters[:len(letters)-1]), string(letters[len(letters)-1])
	switch {
	case verb.Type == "サ変・スル":
		return strings.TrimSuffix(verb.Base, "する"), suru, true
	case verb.Type == "一段":
		return stem, ichidan, true
	case !strings.HasPrefix(verb.Type, "五段") || verb.Type == specialRaRow || verb.Type == "五段・ワ行ウ音便":
		return "", ends, false
	}
	row := godan[end]
	if verb.Type == "五段・カ行促音便" {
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
	case form == "仮定形":
		return katei, true
	case strings.HasPrefix(form, "連用"):
		if followsTa(next) {
			return renyoTa, true
		}
		return renyoMasu, form == "連用形"
	case form == "未然ウ接続" || next.Surface == "よう" && next.Base == "よう":
		return mizenU, true
	case !strings.HasPrefix(form, "未然"):
		return 0, false
	case next.Sub == "接尾" && slices.Contains([]string{"れる", "られる", "せる", "させる"}, next.Base):
		return mizenReru, true
	case next.Base == "ぬ" || next.Base == "ず" || next.Surface == "ず":
		return mizenZu, true
	case next.Surface == "まい":
		return shushiMai, true
	}
	return mizenNai, true
}

func followsTa(t morph.Token) bool {
	switch t.POS {
	case "助詞":
		return slices.Contains([]string{"て", "で", "たり", "だり", "たって", "だって"}, t.Surface)
	case "動詞":
		return slices.Contains([]string{"てる", "でる", "てく", "でく", "とく", "どく", "ちゃう", "じゃう", "ちまう", "じまう"}, t.Base)
	}
	return t.Type == "特殊・タ"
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
	switch from.Form {
	case "連用デ接続":
		return !isNegative(from) || !isNegative(word)
	case "ガル接続":
		return isNegative(from) && !isNegative(word) || isNegative(word) && next.Surface != "さ"
	}
	return false
}

func isSameSpecialVerb(a, b morph.Token) bool {
	stem := func(t morph.Token) string {
		_, last := utf8.DecodeLastRuneInString(t.Reading)
		return t.Reading[:len(t.Reading)-last]
	}
	return a.Type == specialRaRow && b.Type == specialRaRow && stem(a) == stem(b)
}

func inflect(word, from, next morph.Token) (head, nextSurface string, ok bool) {
	nextSurface = next.Surface
	switch {
	case word.POS != from.POS && (!word.InflectsAsAdjective() || !from.InflectsAsAdjective()):
		return "", "", false
	case from.Form == "基本形":
		return word.Base, nextSurface, true
	case isSameSpecialVerb(word, from):
		ending := strings.TrimPrefix(from.Surface, strings.TrimSuffix(from.Base, "る"))
		return strings.TrimSuffix(word.Base, "る") + ending, nextSurface, true
	case brokenByNegative(from, word, next):
		return "", "", false
	case word.InflectsAsAdjective():
		ending, known := adjective[from.Form]
		return strings.TrimSuffix(word.Base, "い") + ending, nextSurface, known && word.Type != "不変化型"
	case from.Form == "文語基本形" && next.Surface == "べき":
		if word.Type == "サ変・スル" {
			return strings.TrimSuffix(word.Base, "る"), nextSurface, true
		}
		return word.Base, nextSurface, true
	}
	stem, ends, known := conjugate(word)
	at, readable := slotOf(from.Form, next)
	if !known || !readable {
		return "", "", false
	}
	isGodan := strings.HasPrefix(word.Type, "五段")
	switch at {
	case renyoTa:
		nextSurface = setVoice(nextSurface, isGodan && strings.ContainsAny(word.Base[len(word.Base)-len("む"):], "ぐぬぶむ"))
	case mizenU:
		nextSurface = "よう"
		if isGodan {
			nextSurface = "う"
		}
	case mizenReru:
		nextSurface = strings.TrimPrefix(strings.TrimPrefix(nextSurface, "ら"), "さ")
		if word.Type == "一段" && strings.HasPrefix(nextSurface, "れ") {
			nextSurface = "ら" + nextSurface
		} else if word.Type == "一段" {
			nextSurface = "さ" + nextSurface
		}
	}
	return stem + ends[at], nextSurface, true
}

func potential(verb morph.Token) (morph.Token, bool) {
	stem, ends, ok := conjugate(verb)
	p := morph.Token{POS: "動詞", Sub: "自立", Type: "一段"}
	switch verb.Type {
	case "サ変・スル":
		p.Base = stem + "できる"
	case "一段":
		p.Base = stem + "られる"
	default:
		p.Base = stem + ends[katei] + "る"
	}
	return p, ok
}
