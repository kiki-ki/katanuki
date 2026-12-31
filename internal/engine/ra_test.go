package engine

import (
	"slices"
	"testing"

	"github.com/kiki-ki/katanuki/internal/rule"
)

func TestKeepRa(t *testing.T) {
	e := styleEngine(t, rule.Style{KeepRa: true})
	for _, tt := range []struct {
		source string
		want   []string
	}{
		{"画面で見れる。", []string{"見れる -> 見られる"}},
		{"ここに来れますか。", []string{"来れ -> 来られ"}},
		{"早く寝れない。", []string{"寝れ -> 寝られ"}},
		{"画面を閉じれる。", []string{"閉じれる -> 閉じられる"}},
		{"名付けれた値。", []string{"名付けれ -> 名付けられ"}},
		{"全部覚えれますか。", []string{"覚えれ -> 覚えられ"}},
		{"人に食べさせれる。", []string{"させれる -> させられる"}},
		{"**見**れるし、借りれる。", []string{"見**れる -> 見られる", "借りれる -> 借りられる"}},
		{"食べられる。見られれば、来られない。", nil},
		{"走れる。帰れない。切れた。部屋に入れる。", nil},
		{"箱にいれる。きれる紐。おれるなら、振りかえれる。", nil},
		{"忘れる。仕入れた。枯れない。くれる。しれない。", nil},
		{"食べれば、起きれば、来れば、あれば良い。", nil},
		{"読めれる。言い合えれる。", nil},
		{"「見れる」と`見れる`を直す。", nil},
	} {
		var got []string
		for _, f := range check(t, e, tt.source) {
			if f.Action != Suggest {
				t.Errorf("%s: %s is not only suggested", tt.source, f.Text)
			}
			got = append(got, f.Text+" -> "+f.Suggestions[0])
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %q, want %q", tt.source, got, tt.want)
		}
	}
}
