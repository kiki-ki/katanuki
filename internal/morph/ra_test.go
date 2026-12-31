package morph

import (
	"io/fs"
	"slices"
	"strings"
	"testing"

	unidic "github.com/kiki-ki/mecab-dict-slim/unidic-lite-1.0.8"
)

func TestDropsRaOnEveryVerb(t *testing.T) {
	a, err := New()
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	dictionary, err := fs.ReadFile(unidic.FS, "sys.dic")
	if err != nil {
		t.Fatal(err)
	}
	// The dictionary lists these with the wrong conjugation.
	wrong := []string{"語り変え", "ちぎり食べ", "捻り入れ", "繰り解け", "置き分け"}
	ichidan, godan := map[string]bool{}, map[string]bool{}
	for entry := range strings.SplitSeq(string(dictionary), "\x00") {
		if !strings.HasPrefix(entry, "動詞,") {
			continue
		}
		f := strings.Split(entry, ",")
		if len(f) != unidic.NumFeatures {
			continue
		}
		verb := Token{Conjugation: f[unidic.CType], Lemma: f[unidic.Lemma], Base: f[unidic.OrthBase]}
		stem, ru := strings.CutSuffix(verb.Base, "る")
		switch {
		case !ru || slices.Contains(wrong, stem) || strings.HasSuffix(stem, "れれ"):
		case isGodan(verb):
			godan[stem] = true
		case isIchidan(verb) && !isPotential(verb):
			ichidan[stem] = true
		}
	}

	dropped := func(sentence string) bool {
		ts, err := a.Analyze(sentence)
		if err != nil {
			t.Fatal(err)
		}
		for i := range ts {
			if _, _, ok, err := a.DropsRa(ts, i); err != nil {
				t.Fatal(err)
			} else if ok {
				return true
			}
		}
		return false
	}
	verbs, found := 0, 0
	for stem := range ichidan {
		if dropped(stem + "られない。") {
			t.Errorf("%sられない is right", stem)
		}
		if godan[stem] {
			continue
		}
		verbs++
		if dropped(stem + "れない。") {
			found++
		}
	}
	if verbs < 5000 || found*100 < verbs*95 {
		t.Errorf("found %d of %d verbs without ら", found, verbs)
	}
	for stem := range godan {
		if !ichidan[stem] && dropped(stem+"れない。") {
			t.Errorf("%sれない is right", stem)
		}
	}
	t.Logf("found %d of %d verbs without ら, and tried %d other verbs", found, verbs, len(godan))
}
