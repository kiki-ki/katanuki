package engine

import (
	"slices"
	"strings"
	"testing"

	"github.com/kiki-ki/katanuki/internal/morph"
	"github.com/kiki-ki/katanuki/internal/rule"
)

const askMark = ": ？"

func newEngine(t *testing.T, inline ...string) *Engine {
	t.Helper()
	var rules []rule.Rule
	for _, s := range inline {
		if match, ask, ok := strings.Cut(s, askMark); ok {
			rules = append(rules, rule.Rule{Match: []string{match}, Ask: ask})
			continue
		}
		r, err := rule.ParseInline(s)
		if err != nil {
			t.Fatal(err)
		}
		rules = append(rules, r)
	}
	a, err := morph.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	e, err := New(a, rules)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func check(t *testing.T, e *Engine, source string) []Finding {
	t.Helper()
	found, err := e.Check(source, true)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestInflection(t *testing.T) {
	from := strings.Fields("確認する 確認した 確認して 確認しない 確認します 確認すれば 確認しよう 確認しろ 確認される 確認させる 確認せず 確認できる 確認したら 確認しながら 確認したい 確認しなければ 確認されました 確認できない 確認しちゃう 確認しとく 確認しまい")
	for _, want := range []string{
		"読む 読んだ 読んで 読まない 読みます 読めば 読もう 読め 読まれる 読ませる 読まず 読める 読んだら 読みながら 読みたい 読まなければ 読まれました 読めない 読んじゃう 読んどく 読むまい",
		"書く 書いた 書いて 書かない 書きます 書けば 書こう 書け 書かれる 書かせる 書かず 書ける 書いたら 書きながら 書きたい 書かなければ 書かれました 書けない 書いちゃう 書いとく 書くまい",
		"急ぐ 急いだ 急いで 急がない 急ぎます 急げば 急ごう 急げ 急がれる 急がせる 急がず 急げる 急いだら 急ぎながら 急ぎたい 急がなければ 急がれました 急げない 急いじゃう 急いどく 急ぐまい",
		"示す 示した 示して 示さない 示します 示せば 示そう 示せ 示される 示させる 示さず 示せる 示したら 示しながら 示したい 示さなければ 示されました 示せない 示しちゃう 示しとく 示すまい",
		"保つ 保った 保って 保たない 保ちます 保てば 保とう 保て 保たれる 保たせる 保たず 保てる 保ったら 保ちながら 保ちたい 保たなければ 保たれました 保てない 保っちゃう 保っとく 保つまい",
		"選ぶ 選んだ 選んで 選ばない 選びます 選べば 選ぼう 選べ 選ばれる 選ばせる 選ばず 選べる 選んだら 選びながら 選びたい 選ばなければ 選ばれました 選べない 選んじゃう 選んどく 選ぶまい",
		"作る 作った 作って 作らない 作ります 作れば 作ろう 作れ 作られる 作らせる 作らず 作れる 作ったら 作りながら 作りたい 作らなければ 作られました 作れない 作っちゃう 作っとく 作るまい",
		"使う 使った 使って 使わない 使います 使えば 使おう 使え 使われる 使わせる 使わず 使える 使ったら 使いながら 使いたい 使わなければ 使われました 使えない 使っちゃう 使っとく 使うまい",
		"確かめる 確かめた 確かめて 確かめない 確かめます 確かめれば 確かめよう 確かめろ 確かめられる 確かめさせる 確かめず 確かめられる 確かめたら 確かめながら 確かめたい 確かめなければ 確かめられました 確かめられない 確かめちゃう 確かめとく 確かめまい",
		"検討する 検討した 検討して 検討しない 検討します 検討すれば 検討しよう 検討しろ 検討される 検討させる 検討せず 検討できる 検討したら 検討しながら 検討したい 検討しなければ 検討されました 検討できない 検討しちゃう 検討しとく 検討しまい",
	} {
		forms := strings.Fields(want)
		to := newEngine(t, "確認する: "+forms[0])
		for i, source := range from {
			for _, frame := range []string{"結果を%。", "%と、次に進む。"} {
				in, out := strings.Replace(frame, "%", source, 1), strings.Replace(frame, "%", forms[i], 1)
				if got, _ := Apply(in, check(t, to, in)); got != out {
					t.Errorf("%s: %s: got %s, want %s", in, forms[0], got, out)
				}
			}
			if slices.Contains([]string{"確認できる", "確認できない", "確認しまい"}, source) || forms[0] == "検討する" {
				continue
			}
			back := newEngine(t, forms[0]+": 検証する")
			in, out := "結果を"+forms[i]+"。", "結果を"+strings.Replace(source, "確認", "検証", 1)+"。"
			if got, _ := Apply(in, check(t, back, in)); got != out && got != in {
				t.Errorf("back: %s: got %s, want %s", in, got, out)
			} else if got == in {
				t.Logf("left alone: %s", in)
			}
		}
	}
}

func TestNegativeInflectsAsAdjective(t *testing.T) {
	for _, tt := range []struct{ rule, source, want string }{
		{"分からない: わからない", "分からなかった。分からなければ聞く。", "わからなかった。わからなければ聞く。"},
		{"使えない: 難しい", "使えなかった。使えなくて困る。使えなさそうだ。使えないで困る。", "難しかった。難しくて困る。使えなさそうだ。使えないで困る。"},
		{"使えない: 少ない", "使えなさそうだ。", "使えなさそうだ。"},
		{"難しい: できない", "難しかった。", "できなかった。"},
		{"調査する: 綺麗", "調査する。", "調査する。"},
		{"ない: 無い", "使わない。使わなかった。", "使わない。使わなかった。"},
		{"使えない: 使用不可", "使えない。使えなかった。", "使用不可。使えなかった。"},
		{"しなければならない: する必要がある", "確認しなければならない。", "確認する必要がある。"},
		{"やむを得ない: 仕方がない", "やむを得なさそうだ。", "仕方がなさそうだ。"},
		{"乏しい: 多くない", "乏しかった。乏しすぎる。", "多くなかった。乏しすぎる。"},
		{"使う: 用いる", "https://example.com/使う を使う。", "https://example.com/使う を用いる。"},
		{"サーバー: サーバ", "使用  \nサーバーを直す。", "使用  \nサーバを直す。"},
		{"分からない: わからない", "分からないで進める。", "わからないで進める。"},
	} {
		if got, _ := Apply(tt.source, check(t, newEngine(t, tt.rule), tt.source)); got != tt.want {
			t.Errorf("%s: %s: got %s, want %s", tt.rule, tt.source, got, tt.want)
		}
	}
}

func TestActions(t *testing.T) {
	e := newEngine(t,
		"確認する: 確かめる", "<action>を行う: <action>する", "変更する: 変える", "<action>することができる: <action>できる",
		"<action>が可能である: <action>できる", "アジェンダ: 議題", "進捗する: [はかどる, 順調に進む]", "早めに: ？いつまでか", "約<number>名くらい: 約<number>名")
	for _, c := range []struct {
		in     string
		action Action
		want   string
	}{
		{"確認を行った。", Fix, "確認した。"},
		{"翻訳作業を行った。", Suggest, ""},
		{"作成および変更を行う。", Suggest, ""},
		{"問題について検討を行わない。", Fix, "問題について検討しない。"},
		{"利用する事が出来ました。", Fix, "利用できました。"},
		{"API を  確認する。", Fix, "API を  確かめる。"},
		{"利用が可能であり、", Fix, "利用でき、"},
		{"利用が可能であった。", Fix, "利用できた。"},
		{"Podの移動が可能である。", Suggest, ""},
		{"設定を利用することができる。", Fix, "設定を利用できる。"},
		{"確認すべきだ。", Fix, "確かめるべきだ。"},
		{"約20名くらい来た。", Fix, "約20名来た。"},
		{"- [ ] 結果を確認する", Fix, "- [ ] 結果を確かめる"},
		{"| 項目 | 確認する |", Fix, "| 項目 | 確かめる |"},
		{"追加・変更した行。", Suggest, ""},
		{"追加、変更した行。", Suggest, ""},
		{"設定の変更を行う。", Suggest, ""},
		{"詳しい調査を行う。", Suggest, ""},
		{"追加と変更を行う。", Suggest, ""},
		{"再確認する。", Suggest, ""},
		{"## 結果を確認する", Suggest, ""},
		{"## 結果を確認する {#check}", Fix, "## 結果を確かめる {#check}"},
		{"**確認**する。", Suggest, ""},
		{"確認\nする。", Suggest, ""},
		{"アジェンダ設定を見る。", Suggest, ""},
		{"進捗した。", Suggest, ""},
		{"早めに出す。", Ask, ""},
		{"```a``` と書く。\n\n結果を確認する。", Fix, "```a``` と書く。\n\n結果を確かめる。"},
		{"- ```\n  a\n  ```\n\n結果を確認する。", Fix, "- ```\n  a\n  ```\n\n結果を確かめる。"},
	} {
		found := check(t, e, c.in)
		if len(found) != 1 || found[0].Action != c.action {
			t.Errorf("%s: got %+v, want one %s", c.in, found, c.action)
			continue
		}
		if got, _ := Apply(c.in, found); c.action == Fix && got != c.want {
			t.Errorf("%s: got %s, want %s", c.in, got, c.want)
		} else if c.action != Fix && got != c.in {
			t.Errorf("%s: rewritten to %s", c.in, got)
		}
	}
	for _, in := range []string{
		"`確認する` と打つ。", "「確認する」と書く。", "```\n確認する\n```", "<!-- 確認する -->", "---\ntitle: 確認する\n---\n",
		"[資料](確認する.md)", "確認が要る。",
		"---\r\ntitle: 確認する\r\n---\r\n", "\ufeff---\ntitle: 確認する\n---\n", "本文 <!-- 確認する --> です。", "- ```\n  確認する\n  ```\n",
	} {
		if found := check(t, e, in); len(found) != 0 {
			t.Errorf("%s: got %+v, want nothing", in, found)
		}
	}
}

func TestUnknownWords(t *testing.T) {
	for _, word := range []string{"サインイン", "ログイン", "デプロイ", "コミット", "プルダウン", "リファクタリング", "オンボーディング", "確認", "申請"} {
		e := newEngine(t, word+"する: 直す", "<action>することができる: <action>できる")
		for _, frame := range []string{"%します。", "社員番号とパスワードで%します。", "画面から%した人", "先に%しない。", "新しいアプリに%すれば、使える。", "3回%した。"} {
			in := strings.Replace(frame, "%", word, 1)
			if found := check(t, e, in); len(found) != 1 {
				t.Errorf("%s: got %d findings, want 1", in, len(found))
			}
		}
		in := "社員は" + word + "することができます。"
		if got, _ := Apply(in, check(t, newEngine(t, "<action>することができる: <action>できる"), in)); got != "社員は"+word+"できます。" {
			t.Errorf("%s: got %s", in, got)
		}
	}
}

func TestSpellingInCompounds(t *testing.T) {
	const fixed = ""
	for _, c := range []struct{ rule, in, out, note string }{
		{"サーバ: サーバー", "サーバ管理と、メールサーバの設定。", "サーバー管理と、メールサーバーの設定。", fixed},
		{"サーバ: サーバー", "サーバー管理とクラウドサーバー。", "サーバー管理とクラウドサーバー。", fixed},
		{"サーバ: サーバー", "サーバントを呼ぶ。", "サーバントを呼ぶ。", fixed},
		{"サーバ: サーバー", "サーバサイドで動かす。", "サーバサイドで動かす。", partOfFollowing},
		{"サーバ: サーバー", "オブサーバを使う。", "オブサーバを使う。", partOfPreceding},
		{"スケジューラ: スケジューラー", "クラウドスケジューラが動く。", "クラウドスケジューラーが動く。", fixed},
		{"セレクタ: セレクター", "セレクタブルな項目。", "セレクタブルな項目。", partOfFollowing},
		{"メモリー: メモリ", "共有メモリー領域を使う。", "共有メモリ領域を使う。", fixed},
		{"サービス・アカウント: サービスアカウント", "サービス・アカウント管理。", "サービスアカウント管理。", fixed},
		{"ビル: ビール", "デビルを見る。", "デビルを見る。", partOfPreceding},
		{"キー: キ", "ウィスキーを飲む。", "ウィスキーを飲む。", fixed},
		{"サーバ: ホスト", "サーバ管理。", "サーバ管理。", partOfFollowing},
		{"スケジューラ: 予定表", "クラウドスケジューラが動く。", "クラウドスケジューラが動く。", fixed},
	} {
		e := newEngine(t, c.rule)
		found := check(t, e, c.in)
		if got, _ := Apply(c.in, found); got != c.out {
			t.Errorf("%s: %s: got %s, want %s", c.rule, c.in, got, c.out)
		}
		note := ""
		for _, f := range found {
			note += f.Note
		}
		if note != c.note {
			t.Errorf("%s: %s: got note %q, want %q", c.rule, c.in, note, c.note)
		}
	}
}

func TestSpellingRulesLeaveOtherRulesAlone(t *testing.T) {
	for _, c := range []struct {
		wording, in, out string
	}{
		{"確認する: 確かめる", "クラウドスケジューラを確認する。", "クラウドスケジューラーを確かめる。"},
		{"<noun>を利用する: <noun>を使う", "速いので、クラウドスケジューラを利用する。", "速いので、クラウドスケジューラーを使う。"},
	} {
		e := newEngine(t, "スケジューラ: スケジューラー", c.wording)
		got := c.in
		for range 2 {
			got, _ = Apply(got, check(t, e, got))
		}
		if got != c.out {
			t.Errorf("%s: got %s, want %s", c.wording, got, c.out)
		}
	}
}

func TestSpecialRaRowVerbs(t *testing.T) {
	for _, c := range []struct{ rule, in, out string }{
		{"下さい: ください", "見て下さい。見て下さいませ。貸して下さった。貸して下さらない。貸して下されば。", "見てください。見てくださいませ。貸してくださった。貸してくださらない。貸してくだされば。"},
		{"来る: いらっしゃる", "来ます。来ながら話す。", "いらっしゃいます。いらっしゃりながら話す。"},
		{"くれる: くださる", "教えてくれそうだ。", "教えてくださりそうだ。"},
	} {
		if got, _ := Apply(c.in, check(t, newEngine(t, c.rule), c.in)); got != c.out {
			t.Errorf("%s: got %s, want %s", c.rule, got, c.out)
		}
	}
	for _, f := range check(t, newEngine(t, "下さる: くださる"), "お許し下され。") {
		if !slices.Equal(f.Suggestions, []string{"くだされ"}) {
			t.Errorf("got %v, want くだされ", f.Suggestions)
		}
	}
}

func TestNothingToReportOnceFixed(t *testing.T) {
	for _, c := range []struct{ rule, source string }{
		{"下さい: ください", "見てください。"},
		{"出来る: できる", "変更できる。"},
		{"て頂く: ていただく", "見ていただく。"},
		{"サーバ: サーバー", "サーバー管理とクラウドサーバー。"},
	} {
		if found := check(t, newEngine(t, c.rule), c.source); len(found) > 0 {
			t.Errorf("%s: %s: got %+v, want no findings", c.rule, c.source, found)
		}
	}
}
