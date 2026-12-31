package engine

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestWordsInUnknownCompounds(t *testing.T) {
	for _, tt := range []struct{ rules, source, want string }{
		{"スケジューラ: スケジューラー", "クラウドスケジューラを使う。", "fix スケジューラ"},
		{"スケジューラ: スケジューラー", "スケジューラプラグインを使う。", "suggest スケジューラ"},
		{"スケジューラ: 計画係", "カスタムスケジューラを使う。", "suggest スケジューラ"},
		{"スケジューラを使う: スケジューラを呼ぶ", "カスタムスケジューラを使う。", "suggest スケジューラを使う"},
		{"<noun>スケジューラ: <noun>の計画係", "カスタムスケジューラを使う。", "suggest カスタムスケジューラ"},
		{"<noun>の設定: <noun>設定\nスケジューラ: スケジューラー", "カスタムスケジューラーの設定を見る。", "fix カスタムスケジューラーの設定"},
		{"サーバ: サーバー\nプロビジョナ: 準備係", "プロビジョナサーバを使う。", "suggest プロビジョナ, fix サーバ"},
		{"スケジューラ: 計画係\nカスタムスケジューラ: 専用の計画係", "カスタムスケジューラを使う。", "fix カスタムスケジューラ"},

		{"アプリ: ソフト", "アプリケーションを使う。", ""},
		{"スケジューラ: 計画係", "カスタムスケジューラーを使う。", ""},
		{"サーバ: サーバー", "プロビジョナサーバを使う。", ""},
		{"グレー: 灰色", "サービスマイグレーションを行う。", ""},
		{"マウント: マウント処理", "コンテナアンマウントを待つ。", ""},
		{"コード: コード例", "トリガレコードを読む。", ""},
		{"ポート: ポート番号", "ハンドシェイクサポートを使う。", "suggest ポート"},
	} {
		var got []string
		for _, f := range check(t, newEngine(t, strings.Split(tt.rules, "\n")...), tt.source) {
			got = append(got, fmt.Sprintf("%s %s", f.Action, f.Text))
		}
		if strings.Join(got, ", ") != tt.want {
			t.Errorf("%s with %q: got %q, want %q", tt.source, tt.rules, got, tt.want)
		}
	}
}

func TestExceptInUnknownCompounds(t *testing.T) {
	e := newEngine(t, "スケジューラ: 計画係")
	r := e.patterns[0].rule
	for _, except := range []string{"カスタムスケジューラ", "<noun>スケジューラ"} {
		r.Except = []string{except}
		if found := check(t, ruleEngine(t, r), "カスタムスケジューラを使う。"); len(found) > 0 {
			t.Errorf("%s: got %v", except, found)
		}
	}
}

func TestKatakanaWords(t *testing.T) {
	e := newEngine(t, "スケジューラを使う: タスクスケジューラーを呼ぶ", "ビル: 建物", "スケジューラ: 計画係")
	if want := []string{"タスクスケジューラー", "スケジューラ"}; !slices.Equal(e.katakana, want) {
		t.Errorf("got %q, want %q", e.katakana, want)
	}
}
