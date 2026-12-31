package engine

import (
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/kiki-ki/katanuki/internal/morph"
	"github.com/kiki-ki/katanuki/internal/rule"
)

var analyzer = sync.OnceValues(morph.New)

const askMark = ": ？"

func newEngine(t *testing.T, inline ...string) *Engine {
	t.Helper()
	var rules []rule.Rule
	for _, s := range inline {
		if match, ask, ok := strings.Cut(s, askMark); ok {
			rules = append(rules, rule.Rule{Match: []string{match}, Ask: ask})
			continue
		}
		if match, list, ok := strings.Cut(s, ": ["); ok {
			rules = append(rules, rule.Rule{Match: []string{match}, Suggest: strings.Split(strings.TrimSuffix(list, "]"), ", ")})
			continue
		}
		r, err := rule.ParseInline(s)
		if err != nil {
			t.Fatal(err)
		}
		rules = append(rules, r)
	}
	return ruleEngine(t, rules...)
}

func ruleEngine(t *testing.T, rules ...rule.Rule) *Engine {
	t.Helper()
	a, err := analyzer()
	if err != nil {
		t.Fatal(err)
	}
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
		{"浅い (shallow) 比較を行う。", Suggest, ""},
		{"浅い（shallow）比較を行う。", Suggest, ""},
		{"同じ種類の「deep」比較を行う。", Suggest, ""},
		{"二度目の (念のための) 確認を行う。", Suggest, ""},
		{"浅い (shallow) 比較が可能である。", Suggest, ""},
		{"設計や、テストを行う。", Suggest, ""},
		{"二度目の、確認を行う。", Suggest, ""},
		{"大きな、変更を行う。", Suggest, ""},
		{"設計および、テストを行う。", Suggest, ""},
		{"設計か、テストを行う。", Suggest, ""},
		{"設計､テストを行う。", Suggest, ""},
		{"浅い 'shallow' 比較を行う。", Suggest, ""},
		{"浅い (shallow)、比較を行う。", Suggest, ""},
		{"また、確認を行う。", Fix, "また、確認する。"},
		{"ファイルの読み取り、変更を行う。", Suggest, ""},
		{"ファイルを読み取り、変更を行う。", Fix, "ファイルを読み取り、変更する。"},
		{"保存すると、確認を行う。", Fix, "保存すると、確認する。"},
		{"削除ではなく、変更を行う。", Fix, "削除ではなく、変更する。"},
		{"関数 (foo) は変更を行う。", Fix, "関数 (foo) は変更する。"},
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

func TestMentionedText(t *testing.T) {
	for _, c := range []struct {
		rule, in, text string
		want           []string
	}{
		{"各<noun>ごとに: [各<noun>で, <noun>ごとに]", "各`Node`ごとに設定する。", "各`Node`ごとに", []string{"各`Node`で", "`Node`ごとに"}},
		{"<noun>を<noun2>とする: <noun2>が<noun>だ", "`a`を`b`とする。", "`a`を`b`とする", []string{"`b`が`a`だ"}},
		{"「<noun>」という: 「<noun>」との", "「長い引用」という名前。", "「長い引用」という", []string{"「長い引用」との"}},
		{"X: エックス", "Xを使う。", "X", []string{"エックス"}},
		{"X: エックス", "`foo`と「引用」とhttps://example.com/aを使う。", "", nil},
	} {
		found := check(t, newEngine(t, c.rule), c.in)
		if c.want == nil {
			if len(found) > 0 {
				t.Errorf("%s: %s: got %+v, want nothing", c.rule, c.in, found)
			}
			continue
		}
		if len(found) != 1 || found[0].Text != c.text || !slices.Equal(found[0].Suggestions, c.want) {
			t.Errorf("%s: %s: got %+v, want %s -> %q", c.rule, c.in, found, c.text, c.want)
		}
	}
}

func TestExcept(t *testing.T) {
	e := ruleEngine(t,
		rule.Rule{ID: "long", Match: []string{"<action>を行う", "確認"}, Ask: "long", Except: []string{"動作"}},
		rule.Rule{ID: "short", Match: []string{"確認"}, Ask: "short"},
	)
	for source, want := range map[string][]string{
		"調査を行う。":         {"調査を行う long"},
		"動作確認を行う。":       {"確認 short"},
		"動作確認を行い、調査を行う。": {"確認 short", "調査を行う long"},
		"動作を見る。確認を行う。":   {"確認を行う long"},
	} {
		var got []string
		for _, f := range check(t, e, source) {
			got = append(got, f.Text+" "+f.Rule.ID)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", source, got, want)
		}
	}
}

func TestExceptMatchesLikeMatch(t *testing.T) {
	for _, tt := range []struct{ match, except, source, want string }{
		{"確認する", "再確認する", "再確認した。値を確認した。", "確認した。"},
		{"確認する", "動作を確認する", "動作を確認し、値を確認する。", "確認する。"},
		{"場合", "<noun>の場合", "雨の場合と`a`の場合と、その場合。", "場合。"},
		{"<noun>を見る", "部署を見る", "部署を見た。都市を見た。", "都市を見た。"},
		{"後日", "後日談", "後日談を後日話す。", "後日話す。"},
	} {
		e := ruleEngine(t, rule.Rule{ID: "a", Match: []string{tt.match}, Ask: "a", Except: []string{tt.except}})
		found := check(t, e, tt.source)
		if len(found) != 1 || tt.source[found[0].Start:] != tt.want {
			t.Errorf("%s except %s: %s: got %q, want only the one in %s", tt.match, tt.except, tt.source, texts(found), tt.want)
		}
	}
}

func TestExceptThatCoversMatch(t *testing.T) {
	a, err := analyzer()
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		match, except string
		covers        bool
	}{
		{"利用する", "利用し", true},
		{"利用する", "利用", true},
		{"<action>を行う", "<action>", true},
		{"利用する", "再利用する", false},
		{"<noun>を見る", "部署を見る", false},
	} {
		_, err := New(a, []rule.Rule{{ID: "a", Match: []string{tt.match}, Ask: "a", Except: []string{tt.except}}})
		if (err != nil) != tt.covers {
			t.Errorf("%s except %s: got %v", tt.match, tt.except, err)
		}
	}
}

func TestFixLeavesOtherText(t *testing.T) {
	e := newEngine(t, "確認する: 確かめる")
	for _, c := range []struct{ in, want string }{
		{"`a として\n結果を確認する` を確認する。", "`a として\n結果を確認する` を確かめる。"},
		{"<code>確認する</code>を確認する。", "<code>確認する</code>を確かめる。"},
		{"<div>\n<pre>\n確認する。\n</pre>\n確認する。\n</div>", "<div>\n<pre>\n確認する。\n</pre>\n確かめる。\n</div>"},
		{"{{< figure\nalt=\"確認する図\" >}}を確認する。", "{{< figure\nalt=\"確認する図\" >}}を確かめる。"},
		{"https://{{host}}/確認する を確認する。", "https://{{host}}/確認する を確かめる。"},
		{"確認する[確認する][]を確認する。\n\n[確認する]: b.md", "確かめる[確認する][]を確かめる。\n\n[確認する]: b.md"},
		{"[結果を確認する][a]\n\n[a]: b.md", "[結果を確かめる][a]\n\n[a]: b.md"},
		{"[結果を確認する][]と[結果を確認する]\n\n[結果を確認する]: b.md", "[結果を確認する][]と[結果を確認する]\n\n[結果を確認する]: b.md"},
	} {
		if got, _ := Apply(c.in, check(t, e, c.in)); got != c.want {
			t.Errorf("%q: got %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSafeFixes(t *testing.T) {
	const (
		can       = "<action>が可能です: <action>できます"
		canPlain  = "<action>が可能な: <action>できる"
		canBe     = "<action>することが可能である: <action>できる"
		do        = "<action>を行う: <action>する"
		untouched = ""
	)
	for _, c := range []struct{ rule, in, want string }{
		{can, "利用が可能です。", "利用できます。"},
		{can, "利用が可能でした。", untouched},
		{can, "利用が可能でしょう。", untouched},
		{canPlain, "利用が可能な機能。", "利用できる機能。"},
		{canPlain, "利用が可能なら進む。", untouched},
		{canPlain, "利用が可能だった。", untouched},
		{canPlain, "利用が可能ではない。", untouched},
		{canPlain, "利用が可能に見える。", untouched},
		{canBe, "利用することが可能で、便利だ。", untouched},
		{"使います: 用います", "使いました。", untouched},
		{"確認したい: 確かめたい", "確認したかった。", untouched},

		{do, "調査を行えない。", untouched},
		{do, "調査を行えます。", untouched},
		{do, "調査を行なった。", "調査した。"},
		{do, "調査をおこなう。", untouched},
		{do, "作成または変更を行う。", untouched},
		{do, "作成ならびに変更を行う。", untouched},
		{do, "作成とか変更を行う。", untouched},
		{do, "作成したり変更を行う。", untouched},
		{do, "読みやすい調査を行う。", untouched},
		{do, "信じがたい調査を行う。", untouched},
		{do, "子供らしい発表を行う。", untouched},
		{do, "定期的に確認を行う。", "定期的に確認する。"},
		{do, "そのまま削除を行う。", "そのまま削除する。"},
		{"確認する: 確かめる", "もう一度確認します。再度確認します。", "もう一度確かめます。再度確かめます。"},
		{"簡単: 容易", "操作簡単な道具。", untouched},
		{"簡単: 容易", "安全・簡単な操作。", untouched},
		{"簡単: 容易", "簡単な操作。", "容易な操作。"},

		{"また: 加えて", "監視または保護。", untouched},
		{"よって: そのため", "要件によって異なる。よって見送る。", "要件によって異なる。そのため見送る。"},
		{"より: から", "要件により異なる。", untouched},
		{"それで: だから", "それでは進む。", untouched},
		{"なお: ただし", "なおも進む。", untouched},
		{do, "必要なものの調査を行う。", untouched},
		{do, "消去と再描画を行う。値の再計算を行う。2つの主要な新発表を行う。", untouched},
		{do, "列の繰り返し処理を行う。切り取り操作を行う。", untouched},
		{do, "設定を利用し変更を行う。", "設定を利用し変更する。"},
		{do, "追加・削除・編集を行う。追加、移動、あるいは削除を行う。追加，または削除を行う。", untouched},
		{do, "すぐに再起動を行う。今回、また変更を行う。", "すぐに再起動する。今回、また変更する。"},
		{"ない: 存在しない", "間違いない。それではない。値はない。", "間違いない。それではない。値は存在しない。"},
		{"生じる: 起きる", "生じた。生じない。生じる。", "起きた。起きない。起きる。"},
		{"よる: 左右される", "場合による。場合によります。人による操作。", "場合に左右される。場合に左右されます。人による操作。"},
		{"とする: と考える", "必要としている。例として使う。", "必要と考えている。例として使う。"},
		{"<number>ヶ月: <number>か月", "三ヶ月。数ヶ月。何ヶ月。", "三か月。数か月。何か月。"},
		{"使う: 利用する", "使いこなす。使い切る。使い始める。", "使いこなす。使い切る。利用し始める。"},
		{"読み取る: 解釈する", "値の読み取り。読み取りまたは書き込み。", untouched},
		{"ところ: 場所", "ところで、使う。", untouched},
		{"する: 行う", "すると、動く。こうした点。設定すると動く。", "すると、動く。こうした点。設定行うと動く。"},
		{"その: あの", "そのまま使う。その後、使う。その値。", "そのまま使う。その後、使う。あの値。"},
		{"私: 筆者", "私たちは使う。", untouched},
		{"から: より", "駅から歩く。", "駅より歩く。"},
		{"まで: に", "駅まで歩く。", "駅に歩く。"},
		{"見る: 確かめる", "見た目を見る。", "見た目を確かめる。"},
		{"もの: 物", "速いものの、重い。軽いものを使う。", "速いものの、重い。軽い物を使う。"},
		{"による: での", "それによると、速い。", untouched},
		{"として: にて", "使おうとしている。", untouched},
		{"下さい: ください", "ご覧下さい。", "ご覧ください。"},
		{"でも: しかし", "本でもよい。", untouched},
		{"早く: すぐ", "早くて10分。", untouched},
		{"少ない: 乏しい", "少なくとも3つ使う。", untouched},
		{"読み取る: 解釈する", "読み取り専用にする。値を読み取り、進む。", "読み取り専用にする。値を解釈し、進む。"},
		{"付ける: 付与する", "値に関連付けられる。", untouched},
		{"でも: しかし", "いつでも使える。", untouched},
		{"早く: すぐ", "早くなる。早く進む。", "早くなる。すぐ進む。"},
		{"手間: 労力", "二度手間だ。", untouched},
		{"する: 行う", "結果として使う。", untouched},
		{"だけ: のみ", "できるだけ早く使う。", untouched},
		{"である: です", "オプションであるhostを使う。", untouched},
		{"しかし: だが", "しかしながら進む。しかし進む。", "しかしながら進む。だが進む。"},
		{"に関する: についての", "設計に関する資料。設計に関して話す。", "設計についての資料。設計に関して話す。"},
		{do, "設計に関する変更を行う。", untouched},
		{"正しく: 正確に", "正しく動く。正しい値。", "正確に動く。正しい値。"},
		{"てもよい: て構わない", "見ても良い。", "見て構わない。"},
		{"方: ほう", "やり方を見る。この方が速い。", "やり方を見る。このほうが速い。"},
		{"用いる: 使う", "用いんとする。", untouched},
		{"確認する: 確かめよう", "確認した。", untouched},
		{"高い: 速い", "高かろう。", "速かろう。"},
		{"確認する: 確かめる", "3回確認する。", "3回確かめる。"},
		{"<action>を行う: <action>する", "今日、変更を行う。", "今日、変更する。"},
		{"確認: 点検", "ご確認ください。", untouched},
		{do, "これ及び変更を行う。", untouched},
		{do, "それ、変更を行う。", untouched},
		{do, "あの調査を行った。", untouched},
		{do, "各最適化を行う。", untouched},
		{"利用する: 使う", "設定を利用しKubernetesを動かす。", "設定を使いKubernetesを動かす。"},
		{"等: など", "彼等を見る。", untouched},
		{"使う: 利用する", "使い方を示す。使い勝手。使い次第。", "使い方を示す。使い勝手。利用し次第。"},
		{"呼び出す: 呼ぶ", "呼び出し元。呼び出し数。呼び出した。", "呼び出し元。呼び出し数。呼んだ。"},
		{"使う: 利用する", "使わざる者。", "利用せざる者。"},
		{"わけ: 理由", "英語の訳を読む。", untouched},
		{"たび: 都度", "度が過ぎる。", untouched},
		{"ない: 存在しない", "高くない。本ではない。見ていない。高くはない。", untouched},
		{"ない: 存在しない", "本がない。部屋にはない。", "本が存在しない。部屋には存在しない。"},
		{"<number>つ: <number>個", "いくつある。3つある。", "いくつある。3個ある。"},
		{"を見る: を確かめる", "患者を診る。", untouched},
		{"型を取る: 型を抜く", "型を撮る。", untouched},
		{"て頂く: ていただく", "見て頂いた。見て頂けますか。", "見ていただいた。見て頂けますか。"},
		{"ときは: 場合は", "時は進む。", "場合は進む。"},

		{"事: こと", "作る事。作った事。大変な事。その事。私の事。", "作ること。作ったこと。大変なこと。そのこと。私のこと。"},
		{"事: こと", "事に当たる。緊張して、事を進める。仕事。困る。事は重大だ。", untouched},
		{"事: 件", "事は重大だ。", "件は重大だ。"},
		{"下さる: くださる", "見て下さい。読んで下さった。お読み下さい。お問い合わせ下さい。ご覧下さい。", "見てください。読んでくださった。お読みください。お問い合わせください。ご覧ください。"},
		{"下さる: くださる", "本を下さい。3冊下さい。電話で下さい。早めに下さい。先生が下さった本。お水下さい。", untouched},
		{"を下さる: をくださる", "本を下さい。", "本をください。"},
		{"欲しい: ほしい", "見て欲しい。読んで欲しくない。", "見てほしい。読んでほしくない。"},
		{"ても良い: てもよい", "使っても良い。使っても良ければ。", "使ってもよい。使ってもよければ。"},
		{"ても良い: てもよい", "使ってもいい。声が良い。", untouched},
		{"欲しい: ほしい", "資格が欲しい。欲しい物。", untouched},
		{"様: よう", "この様に書く。表の様な形。神様の様だ。", "このように書く。表のような形。神様のようだ。"},
		{"様: よう", "お客様に送る。様々な形。様子を見る。", untouched},
		{"頂く: いただく", "見て頂く。ご確認頂く。喜んで頂く。", "見ていただく。ご確認いただく。喜んでいただく。"},
		{"頂く: いただく", "賞状を頂く。電話で頂く。ここで頂く。", untouched},
		{"頂ける: いただける", "見て頂けますか。店で頂けます。", "見ていただけますか。店で頂けます。"},
		{"無い: ない", "問題無い。高く無い。", "問題ない。高くない。"},
		{"無い: 存在しない", "問題無い。", untouched},

		{"表示される: 出る", "表示されます。表示された。", "出ます。出た。"},
		{"<action>が行われる: <action>される", "調査が行われました。", "調査されました。"},
		{"確認させる: 確かめさせる", "確認させた。", "確かめさせた。"},
		{"見ちゃう: 見てしまう", "見ちゃった。", "見てしまった。"},
		{"確認する: 読む", "確認してらっしゃる。", "読んでらっしゃる。"},
		{"確認する: 読む", "それを確認しなさそうだ。", "それを読まなさそうだ。"},
		{"食べる: 飲む", "食べざるを得ない。", "飲まざるを得ない。"},
		{"見る: 確認する", "見ざるを得ない。", "確認せざるを得ない。"},
		{"確認する: 見る", "確認すりゃ。", untouched},
		{"急ぐ: 食べる", "急げます。", untouched},
		{"用いる: 使う", "設定を用いよ。", untouched},
		{"確認する: 行く", "確認した。", "行った。"},
		{"変更する: 調査する", "変更すべきだ。", "調査すべきだ。"},
		{"確認する: 愛する", "確認しない。", untouched},
		{"渡す: くれる", "渡せ。", untouched},
		{"頼む: 乞う", "頼んだ。", untouched},
	} {
		want := c.want
		if want == untouched {
			want = c.in
		}
		if got, _ := Apply(c.in, check(t, newEngine(t, c.rule), c.in)); got != want {
			t.Errorf("%s: %s: got %s, want %s", c.rule, c.in, got, want)
		}
	}
	for _, c := range []struct{ replace, want string }{{"確かめません", "確かめません"}, {"確かめるだろう", "確かめるだろう"}} {
		found := check(t, newEngine(t, "確認する: "+c.replace), "確認した。")
		if len(found) != 1 || !slices.Equal(found[0].Suggestions, []string{c.want}) {
			t.Errorf("%s: got %+v", c.replace, found)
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
		{"セレクタ: セレクター", "セレクタブルな項目。", "セレクタブルな項目。", partOfFollowing},
		{"メモリー: メモリ", "共有メモリー領域を使う。", "共有メモリ領域を使う。", fixed},
		{"サービス・アカウント: サービスアカウント", "サービス・アカウント管理。", "サービスアカウント管理。", fixed},
		{"サービス・アカウント: サービスアカウント", "サービス・アカウント・ロールを使う。", "サービス・アカウント・ロールを使う。", partOfFollowing},
		{"サービス・アカウント: サービスアカウント", "権限・サービス・アカウントを使う。", "権限・サービス・アカウントを使う。", partOfPreceding},
		{"サーバ: サーバー", "開発・サーバ・監視の設定。", "開発・サーバー・監視の設定。", fixed},
		{"一・二: 一二", "第一・二章。", "第一・二章。", partOfFollowing},
		{"ビル: ビール", "高層ビル群。", "高層ビル群。", partOfPreceding},
		{"ビール: ビル", "ビール会社。", "ビール会社。", partOfFollowing},
		{"サーバ: ホスト", "サーバ管理。", "サーバ管理。", partOfFollowing},
	} {
		e := newEngine(t, c.rule)
		found := check(t, e, c.in)
		if got, _ := Apply(c.in, found); got != c.out {
			t.Errorf("%s: %s: got %s, want %s", c.rule, c.in, got, c.out)
		}
		note := ""
		for _, f := range found {
			note += f.Reason + f.Message
		}
		if note != c.note {
			t.Errorf("%s: %s: got note %q, want %q", c.rule, c.in, note, c.note)
		}
	}
}

func TestSpecialRaRowVerbs(t *testing.T) {
	e := newEngine(t, "下さい: ください")
	in := "見て下さい。見て下さいませ。貸して下さった。貸して下さらない。貸して下されば。"
	want := strings.ReplaceAll(in, "下さ", "くださ")
	if got, _ := Apply(in, check(t, e, in)); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	for _, c := range []struct{ rule, source string }{
		{"くれる: くださる", "教えてくれ。教えてくれそうだ。"},
		{"する: なさる", "早くしなさい。"},
		{"<action>する: <action>なさる", "調査できる。"},
		{"来る: いらっしゃる", "来ながら話す。"},
		{"言う: おっしゃる", "そう言います。"},
		{"くださる: なさる", "見てください。教えてくださった。"},
	} {
		if got, _ := Apply(c.source, check(t, newEngine(t, c.rule), c.source)); got != c.source {
			t.Errorf("%s: got %s, want only suggestions", c.rule, got)
		}
	}
}

func TestIrregularWords(t *testing.T) {
	const untouched = ""
	for _, c := range []struct{ rule, in, want string }{
		{"良好だ: いい", "結果は良好だ。", "結果はいい。"},
		{"高い: いい", "高くない。高かった。高ければ使う。高そうだ。", "よくない。よかった。よければ使う。よさそうだ。"},
		{"高い: 都合がいい", "高くない。", "都合がよくない。"},
		{"良い: いい", "良くない。良い。", "よくない。いい。"},
		{"高い: 良い", "高そうだ。高すぎる。", "良さそうだ。良すぎる。"},
		{"高い: かわいい", "高くない。", "かわいくない。"},

		{"存在する: ある", "設定が存在する。設定が存在した。設定が存在すれば使う。", "設定がある。設定があった。設定があれば使う。"},
		{"存在する: ある", "設定が存在しない。", untouched},
		{"存在する: ある", "設定が存在しなければ作る。", untouched},
		{"存在する: ある", "設定が存在できる。", untouched},

		{"存在する: ある", "存在する機能を使う。", untouched},
		{"確認する: 動かす", "結果を確認できない。結果を確認しろ。", "結果を動かせない。結果を動かせ。"},

		{"理解する: 分かる", "仕組みを理解した。仕組みを理解しない。", "仕組みを分かった。仕組みを分からない。"},
		{"理解する: 分かる", "仕組みを理解できる。", untouched},
		{"理解する: 分かる", "仕組みを理解される。", untouched},
		{"理解する: わかる", "仕組みを理解できない。", untouched},
		{"完了する: 済む", "作業を完了できる。", untouched},
		{"確認する: 見える", "結果を確認できる。", untouched},
		{"確認する: 見える", "結果を確認される。", untouched},
		{"実現する: できる", "変更を実現できる。", untouched},

		{"使用する: 利用する", "設定を使用せよ。設定を使用しろ。", "設定を利用せよ。設定を利用しろ。"},
		{"確認する: 確かめる", "結果を確認せよ。", "結果を確かめよ。"},
		{"確認する: 読む", "結果を確認せよ。", "結果を読め。"},
	} {
		if c.want == untouched {
			c.want = c.in
		}
		if got, _ := Apply(c.in, check(t, newEngine(t, c.rule), c.in)); got != c.want {
			t.Errorf("%s: %s: got %s, want %s", c.rule, c.in, got, c.want)
		}
	}
}

func TestTextThatIsAlreadyRight(t *testing.T) {
	for _, c := range []struct {
		source string
		rules  []string
		want   int
	}{
		{"見てください。", []string{"下さい: ください"}, 0},
		{"変更できる。", []string{"出来る: できる"}, 0},
		{"見ていただく。", []string{"て頂く: ていただく"}, 0},
		{"変更できる。", []string{"できる: 可能だ", "出来る: できる"}, 1},
		{"変更できる。", []string{"出来る: できる", "できる: 可能だ"}, 1},
		{"部署などを見る。", []string{"など: [など, 等]"}, 1},
	} {
		if found := check(t, newEngine(t, c.rules...), c.source); len(found) != c.want {
			t.Errorf("%s: %s: got %+v, want %d findings", c.rules, c.source, found, c.want)
		}
	}
}
