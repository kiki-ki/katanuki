package doc

import (
	"slices"
	"strings"
	"testing"
)

func TestSource(t *testing.T) {
	const source = "- **`a b`** を「引用『中』」と\n  見る。"
	blocks := Blocks(source, true)
	if len(blocks) != 1 {
		t.Fatalf("got %d blocks, want 1", len(blocks))
	}
	b := blocks[0]
	if want := Object + " を「" + Object + "」と見る。"; b.Text != want {
		t.Fatalf("got %q, want %q", b.Text, want)
	}
	for _, tt := range []struct{ text, source, restored string }{
		{Object + " を", "`a b`** を", "`a b` を"},
		{"「" + Object + "」", "「引用『中』」", "「引用『中』」"},
		{"と見る", "と\n  見る", "と見る"},
	} {
		start := strings.Index(b.Text, tt.text)
		end := start + len(tt.text)
		if from, to := b.Source(start, end); source[from:to] != tt.source {
			t.Errorf("%q is %q in the document, want %q", tt.text, source[from:to], tt.source)
		}
		if got := b.Restore(start, end); got != tt.restored {
			t.Errorf("%q is restored to %q, want %q", tt.text, got, tt.restored)
		}
	}
}

func TestMarkdown(t *testing.T) {
	for _, tt := range []struct {
		name, source string
		want         []string
	}{
		{"code over two lines", "型は `a\nb` です。", []string{"型は ◇ です。"}},
		{"a bullet in code", "型は `a\n・b` です。", []string{"型は ◇ です。"}},
		{"code with backticks", "``a`b`` と ` ` を使う。", []string{"◇ と ◇ を使う。"}},
		{"an unclosed backtick", "型は `a です。", []string{"型は `a です。"}},
		{"escaped backticks", "型は \\`a\\` です。", []string{"型は \\`a\\` です。"}},
		{"code in HTML", "型は <CODE>a <b>b</b> c</CODE> です。<code>d です。", []string{"型は ◇ です。d です。"}},
		{"a block of code in HTML", "<div>\n<pre>\n直す。\n・直す。\n</pre>\n使う。\n</div>", []string{"◇", "使う。"}},
		{"a link", "[手順](a.md)と![図](b.png)と[a][]と<https://example.com>です。", []string{"手順と図と[a][]と◇です。"}},
		{"a definition of a link", "[手順][]を見る。\n\n[手順]: a.md", []string{"手順を見る。"}},
		{"a footnote", "使う[^1]。\n\n[^1]: 直す。", []string{"使う。", "直す。"}},
		{"emphasis next to Japanese", "**「使う」**とは__直す__こと。", []string{"「◇」とは直すこと。"}},
		{"half-width quotation marks", "｢使う『中』｣と「｣を書く」。", []string{"｢◇｣と「◇」。"}},
		{"unpaired half-width quotation marks", "｢使う。(｢･ω･)｢直す。", []string{"｢使う。(｢･ω･)｢直す。"}},
		{"brackets", "[保存] を押す。", []string{"[保存] を押す。"}},
		{"a template", "図{{< ref \"a}b\" >}}と{% raw %}を見る。", []string{"図◇と◇を見る。"}},
		{"a template over two lines", "図は{{< figure\ntitle=\"新しい図\" >}}です。", []string{"図は◇◇です。"}},
		{"a template in a link", "[図](a/{{< param \"b\" >}}/)を見る。", []string{"図を見る。"}},
		{"a template in a URL", "https://{{host}}/{{ a }}/b を見る。", []string{"◇ を見る。"}},
		{"a template in quotation marks", "「a{{< x \"」\" >}}b」を見る。", []string{"「◇」を見る。"}},
		{"a template in a cell", "|a|b|\n|---|---|\n|{{< x \"c|d\" >}}を見る|e|", []string{"a", "b", "◇を見る", "e"}},
		{"a template on its own line", "{{< note >}}\n使う。\n{{< /note >}}", []string{"使う。"}},
		{"braces in code", "`{{` で始まり、`}}` で終わる。", []string{"◇ で始まり、◇ で終わる。"}},
		{"braces in two paragraphs", "{{ を使う。\n\n}} を使う。", []string{"{{ を使う。", "}} を使う。"}},
	} {
		var got []string
		for _, b := range Blocks(tt.source, true) {
			got = append(got, strings.ReplaceAll(b.Text, Object, "◇"))
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestRestore(t *testing.T) {
	for _, source := range []string{
		"`` a`b `` を使う。",
		"<https://example.com> を使う。",
		"<code>a <b>b</b> c</code> を使う。",
		"「<https://example.com>」と「a `b`」を使う。",
		"https://{{host}}/{{< a >}} を使う。",
	} {
		b := Blocks(source, true)[0]
		if got := b.Restore(0, len(b.Text)); got != source {
			t.Errorf("got %q, want %q", got, source)
		}
	}
}

func TestUnbroken(t *testing.T) {
	b := Blocks("前の**強い**`a`行。\n次の「引用」。", true)[0]
	var got []string
	for at, text := range b.Unbroken() {
		if !strings.HasPrefix(b.Text[at:], text) {
			t.Errorf("%q is not at %d of %q", text, at, b.Text)
		}
		got = append(got, text)
	}
	if want := []string{"前の", "強い", "行。", "次の「", "」。"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
