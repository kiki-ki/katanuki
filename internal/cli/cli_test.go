package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
	"unicode"

	"github.com/kiki-ki/katanuki/internal/engine"
	"github.com/kiki-ki/katanuki/internal/rule"
)

func run(t *testing.T, in string, args ...string) (code int, out, errOut string) {
	t.Helper()
	var o, e bytes.Buffer
	code = Run(args, "test", strings.NewReader(in), &o, &e)
	return code, o.String(), e.String()
}

func TestStandardExamples(t *testing.T) {
	if code, out, errOut := run(t, "", "test"); code != 0 {
		t.Fatalf("exit %d: %s%s", code, out, errOut)
	}
	config, err := rule.Load(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range config.Rules {
		if r.Ask == "" && len(r.Examples) < len(r.Match) {
			t.Errorf("%s: a wording has no example", r.Place)
		}
	}
}

func TestStandardAsksAboutEveryWording(t *testing.T) {
	config, err := rule.Load(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range config.Rules {
		if r.Ask == "" {
			continue
		}
		for _, wording := range r.Match {
			if _, out, _ := run(t, "使え"+wording+"。", "check", "-"); !strings.Contains(out, "["+r.ID+"]") {
				t.Errorf("%s: 使え%s is not found: %s", r.ID, wording, out)
			}
		}
	}
}

func TestStandardDoubleNegative(t *testing.T) {
	for text, want := range map[string]bool{
		"難しくないわけではない。":   true,
		"使えないわけではありません。": true,
		"使わないわけでもなく、":    true,
		"使わない訳ではない。":     true,
		"使わないわけにはいかない。":  true,
		"できないことはない。":     true,
		"できないこともありません。":  true,
		"壊れないとは限らない。":    true,
		"安全でないとは言えません。":  true,
		"動かないはずがない。":     true,
		"使わないではいられない。":   true,
		"難しくなくはない。":      true,
		"使えなくもなかった。":     true,
		"壊れないとは限らなかった。":  true,
		"安全でないとは言えなかった。": true,
		"使わないではいられなかった。": true,
		"確認しなければならない。":   false,
		"使わないこともある。":     false,
		"問題がないことは確認した。":  false,
		"数は少なくはない。":      false,
		"使わないとは言った。":     false,
	} {
		_, out, _ := run(t, text, "check", "-")
		if got := strings.Contains(out, "[rules.double-negative]"); got != want {
			t.Errorf("%s: got %v: %s", text, got, out)
		}
	}
}

func TestExamplesInTheDocsWorkAsIs(t *testing.T) {
	for _, file := range []string{"README.md", "docs/rules.md"} {
		t.Run(file, func(t *testing.T) {
			useRules(t, yamlExample(readDoc(t, file)))
			if code, out, errOut := run(t, "", "test"); code != 0 {
				t.Errorf("exit %d: %s%s", code, out, errOut)
			}
		})
	}
}

func TestReadmeDemoShowsTheRealOutput(t *testing.T) {
	_, demo, _ := strings.Cut(readDoc(t, "README.md"), "```console\n$ cat guide.md\n")
	demo, _, _ = strings.Cut(demo, "```")
	before, rest, _ := strings.Cut(demo, "\n$ katanuki fix guide.md\n")
	output, after, found := strings.Cut(rest, "\n$ cat guide.md\n")
	if !found {
		t.Fatal("the README has no demo")
	}
	t.Chdir(t.TempDir())
	if err := os.WriteFile("guide.md", []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}
	var terminal strings.Builder
	Run([]string{"fix", "guide.md"}, "", strings.NewReader(""), &terminal, &terminal)
	if terminal.String() != output {
		t.Errorf("got %s, want %s", terminal.String(), output)
	}
	got, err := os.ReadFile("guide.md")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != after {
		t.Errorf("got %s, want %s", got, after)
	}
}

func readDoc(t *testing.T, name string) string {
	t.Helper()
	text, err := os.ReadFile("../../" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func useRules(t *testing.T, rules string) {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.WriteFile(rule.File, []byte(rules), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFix(t *testing.T) {
	useRules(t, "version: 2\nextends: standard\nrules:\n  soon: {match: 早めに, ask: いつまでか}\n")
	file := "a.md"
	source := "# 題\r\n\r\n調査を行った。  \r\n`調査を行う`\t早めに出す。\r\n"
	if err := os.WriteFile(file, []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := run(t, "", "fix", file)
	if code != 1 || !strings.Contains(out, "ask") || !strings.Contains(errOut, "a.md:3:1: fixed: \"調査を行っ\" -> \"調査し\" [rules.verbose-okonau]\nsummary: fixed=1 ask=1\n") {
		t.Errorf("exit %d: %s%s", code, out, errOut)
	}
	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Replace(source, "調査を行った", "調査した", 1); string(got) != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if info, _ := os.Stat(file); info.Mode().Perm() != 0o600 {
		t.Errorf("mode changed to %v", info.Mode())
	}
}

func TestFindingsFollowTheOrderOfTheText(t *testing.T) {
	useRules(t, "version: 2\nstyle: {tone: plain}\nrules:\n  a: {match: 早めに, ask: いつまでか}\n")
	_, out, _ := run(t, "使います。\n早めに使う。\n", "check", "-")
	if !strings.HasPrefix(out, "-:1:1: revise") || !strings.Contains(out, "\n-:2:1: ask") {
		t.Errorf("out of order: %s", out)
	}
}

func TestSkillPointsToTheSchemaOfItsVersion(t *testing.T) {
	for version, ref := range map[string]string{"1.2.3": "v1.2.3", "v1.2.3-4-gabcdef0": "main", "1.2.4-SNAPSHOT-abcdef0": "main", "dev": "main"} {
		var out bytes.Buffer
		Run([]string{"--skill"}, version, strings.NewReader(""), &out, &out)
		if want := "/katanuki/" + ref + "/katanuki.schema.json"; !strings.Contains(out.String(), want) {
			t.Errorf("%s: no %s", version, want)
		}
	}
}

func TestStyle(t *testing.T) {
	useRules(t, "version: 2\nstyle: {tone: auto, max-sentence-length: 40}\n")
	source := "使います。直します。\n確かめる。" + strings.Repeat("あ", 40) + "です。\n"
	code, out, errOut := run(t, source, "check", "-")
	want := "-:2:1: revise: \"確かめる。\": rewrite in です・ます to match this document [style.tone]\n" +
		"-:2:6: revise: \"" + strings.Repeat("あ", 30) + "...\": 43 characters; split it to fit within 40 [style.max-sentence-length]\n"
	if code != 1 || out != want || errOut != "summary: revise=2\n" {
		t.Errorf("exit %d: %s%s", code, out, errOut)
	}
	if code, out, _ := run(t, source, "fix", "-"); code != 1 || out != source {
		t.Errorf("fix: exit %d: %s", code, out)
	}
	if code, _, _ := run(t, source, "check", "-", "-e", "右: 左"); code != 0 {
		t.Errorf("-e replaces the style too: exit %d", code)
	}
}

func TestCleanCut(t *testing.T) {
	code, out, errOut := run(t, "確認できた。", "check", "-")
	if code != 0 || out != "" || errOut != "🍬 Clean cut! No findings in 1 file.\n" {
		t.Errorf("exit %d: %q %q", code, out, errOut)
	}
}

func TestNoFilesIsNotClean(t *testing.T) {
	t.Chdir(t.TempDir())
	if code, out, errOut := run(t, "", "check", "."); code != 0 || out != "" || errOut != "no files to check\n" {
		t.Errorf("exit %d: %q %q", code, out, errOut)
	}
}

func TestFailedExamples(t *testing.T) {
	useRules(t, `
version: 2
rules:
  a: {match: 確認する, replace: 確かめる, examples: [{from: 確認した, to: 見た}, {from: 右, to: 左}, {from: 確認する, to: 確かめる}]}
`)
	want := `katanuki.yaml:4: fail: "確認した" -> "確かめた" (want "見た") [rules.a]
katanuki.yaml:4: fail: "右": want "左" [rules.a]
summary: rules=1 examples=3 failed=2
`
	if code, out, errOut := run(t, "", "test"); code != 1 || out != want || errOut != "" {
		t.Errorf("exit %d: %s%s", code, out, errOut)
	}
}

func TestStdin(t *testing.T) {
	if code, out, _ := run(t, "調査を行った。\n", "fix", "-"); code != 0 || out != "調査した。\n" {
		t.Errorf("fix: exit %d: %q", code, out)
	}
	if code, out, _ := run(t, "確認できた。", "find", "確認する", "-"); code != 0 || out != "-:1:1: found: \"確認でき\"\n" {
		t.Errorf("find: exit %d: %q", code, out)
	}
	if _, out, _ := run(t, "全角　空白", "find", "全角　空白", "-"); out != "-:1:1: found: \"全角　空白\"\n" {
		t.Errorf("escaped: %s", out)
	}
	if code, _, _ := run(t, "確認が要る。", "find", "確認する", "-"); code != 1 {
		t.Errorf("find without a match: exit %d", code)
	}
	code, out, _ := run(t, "確認した。", "check", "-", "--json", "-e", "確認する: 確かめる")
	var got struct{ Findings []result }
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 1 || len(got.Findings) != 1 || got.Findings[0].Suggestions[0] != "確かめ" {
		t.Errorf("json: exit %d: %s", code, out)
	}
	code, out, _ = run(t, "確認した。", "find", "--json", "確認する", "-")
	if err := json.Unmarshal([]byte(out), &got); err != nil || code != 0 || len(got.Findings) != 1 || got.Findings[0].Action != engine.Found {
		t.Errorf("find: exit %d: %s", code, out)
	}
	if code, out, _ := run(t, "本文。", "check", "--json", "-"); code != 0 || out != "{\n  \"findings\": []\n}\n" {
		t.Errorf("clean: exit %d: %q", code, out)
	}
}

func TestJSON(t *testing.T) {
	want, err := os.ReadFile("testdata/findings.json")
	if err != nil {
		t.Fatal(err)
	}
	useRules(t, `
version: 2
rules:
  fix: {match: 確認する, replace: 確かめる}
  suggest: {match: 進捗する, suggest: [はかどる, 順調に進む]}
  suggest-one: {match: 参照する, suggest: 見る}
  ask: {match: 適宜, ask: どんなときか}
style:
  max-sentence-length: 20
  spelling: auto
`)
	_, got, _ := run(t, "確認した。\n進捗した。\n再確認した。\n適宜直す。\n\nこの文は、決めた長さの上限よりも長いので、二つに分ける。\n\nユーザーがユーザーとユーザを見る。\n\n図を参照する。\n", "check", "--json", "-")
	if got != string(want) {
		t.Errorf("the output of --json has changed: got %s", got)
	}
}

func TestFixChain(t *testing.T) {
	useRules(t, "version: 2\n")
	if code, _, _ := run(t, "本文。", "check", "-"); code != 2 {
		t.Errorf("no rules: exit %d", code)
	}
	useRules(t, `
version: 2
rules:
  a: {match: アジェンダ, replace: 議題}
  b: {match: 議題, replace: 話題}
  c: {match: 右, replace: 左}
  d: {match: 左, replace: 右}
`)
	if code, out, errOut := run(t, "アジェンダを見る。", "fix", "-"); code != 0 || out != "話題を見る。" {
		t.Errorf("exit %d: %s%s", code, out, errOut)
	}
	if code, _, _ := run(t, "右を見る。", "fix", "-"); code != 1 {
		t.Errorf("rules that undo each other: exit %d", code)
	}
}

func TestChanged(t *testing.T) {
	useRules(t, "version: 2\nrules:\n  a: {match: 右, replace: 左}\n")
	git, write := newRepository(t)
	write("a.md", "右の一。\n\n右の二。\n\n右の三。\n")
	if code, _, errOut := run(t, "", "check", "--changed", "."); code != 2 || !strings.HasPrefix(errOut, "katanuki: a.md: git: ") {
		t.Errorf("outside git: exit %d: %s", code, errOut)
	}
	git("init", "-q")
	git("add", "a.md")
	git("commit", "-qm", "a")
	if code, out, _ := run(t, "", "check", "--changed", "a.md"); code != 0 || out != "" {
		t.Errorf("unchanged: exit %d: %s", code, out)
	}
	write("a.md", "右の一。\n\n右の新しい二。\n\n右の三。\n")
	write("new.md", "右。\n")
	if code, _, errOut := run(t, "", "fix", "--changed", "a.md", "new.md"); code != 0 {
		t.Errorf("exit %d: %s", code, errOut)
	}
	got, _ := os.ReadFile("a.md")
	fresh, _ := os.ReadFile("new.md")
	if want := "右の一。\n\n左の新しい二。\n\n右の三。\n"; string(got) != want || string(fresh) != "左。\n" {
		t.Errorf("got %q and %q", got, fresh)
	}
}

func TestChangedSinceBase(t *testing.T) {
	useRules(t, "version: 2\nrules:\n  a: {match: 右, replace: 左}\n")
	git, write := newRepository(t)
	write("a.md", "右の一。\n\n二。\n\n三。\n")
	git("init", "-qb", "main")
	git("add", "a.md")
	git("commit", "-qm", "a")
	git("switch", "-qc", "topic")
	write("a.md", "右の一。\n\n右の二。\n\n三。\n")
	git("commit", "-qam", "b")
	git("switch", "-q", "main")
	write("a.md", "前。\n\n右の一。\n\n二。\n\n右の三。\n")
	git("commit", "-qam", "c")
	git("switch", "-q", "topic")

	for _, x := range []struct {
		args []string
		code int
		out  string
	}{
		{[]string{"--changed"}, 0, ""},
		{[]string{"--changed=main"}, 1, "a.md:3:1: fix: \"右\" -> \"左\" [rules.a]\n"},
		{[]string{"--changed="}, 2, ""},
		{[]string{"--changed=missing"}, 2, ""},
		{[]string{"--changed=--output=a.md"}, 2, ""},
	} {
		if code, out, errOut := run(t, "", append([]string{"check", "a.md"}, x.args...)...); code != x.code || out != x.out {
			t.Errorf("%q: exit %d: %s%s", x.args, code, out, errOut)
		}
	}
	git("merge", "-q", "-m", "d", "main")
	if _, out, _ := run(t, "", "check", "--changed=main", "a.md"); out != "a.md:5:1: fix: \"右\" -> \"左\" [rules.a]\n" {
		t.Errorf("merged: %s", out)
	}
}

func TestChangedSinceBaseFollowsRenames(t *testing.T) {
	useRules(t, "version: 2\nrules:\n  a: {match: 右, replace: 左}\n")
	git, write := newRepository(t)
	text := "右の一。\n\n二。\n\n三。\n\n四。\n"
	for _, file := range []string{"moved.md", "edited.md", "same.md"} {
		write(file, file+text)
	}
	git("init", "-qb", "main")
	git("add", ".")
	git("commit", "-qm", "a")
	if err := os.Mkdir("docs", 0o755); err != nil {
		t.Fatal(err)
	}
	git("mv", "moved.md", "docs/移動 1.md")
	git("mv", "edited.md", `docs/"edited".md`)
	write(`docs/"edited".md`, "edited.md"+text+"\n++ same.md\n@@ -1 +1 @@\n右の五。\n")
	want := "docs/\"edited\".md:11:1: fix: \"右\" -> \"左\" [rules.a]\n"
	if code, out, errOut := run(t, "", "check", "--changed", "."); code != 1 || out != want {
		t.Errorf("exit %d: %s%s", code, out, errOut)
	}
	t.Chdir("docs")
	if _, out, _ := run(t, "", "check", "--changed", "."); "docs/"+out != want {
		t.Errorf("in a subdirectory: %s", out)
	}
}

func newRepository(t *testing.T) (git func(...string), write func(file, text string)) {
	git = func(args ...string) {
		t.Helper()
		args = append([]string{"-c", "user.name=a", "-c", "user.email=a@example.com", "-c", "core.hooksPath=/dev/null", "-c", "commit.gpgsign=false"}, args...)
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, out)
		}
	}
	write = func(file, text string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return git, write
}

func TestIgnoredFiles(t *testing.T) {
	t.Chdir(t.TempDir())
	const text = "調査を行う。\n"
	for file, content := range map[string]string{
		rule.File: "version: 2\nextends: standard\nignore: CHANGELOG.md\n", "CHANGELOG.md": text, "a.md": text,
	} {
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if _, out, errOut := run(t, "", "check", "."); strings.Contains(out, "CHANGELOG") || !strings.Contains(out, "a.md:1:1") || strings.Contains(errOut, "skipped") {
		t.Errorf("a directory: %s%s", out, errOut)
	}
	for _, args := range [][]string{{"fix", "CHANGELOG.md"}, {"fix", "-e", "調査: 検討", "CHANGELOG.md"}} {
		if code, _, errOut := run(t, "", args...); code != 0 || !strings.Contains(errOut, "CHANGELOG.md: skipped: ") {
			t.Errorf("%v: exit %d: %s", args, code, errOut)
		}
	}
	if b, err := os.ReadFile("CHANGELOG.md"); err != nil || string(b) != text {
		t.Errorf("got %s, %v", b, err)
	}
}

func TestFindingsAreQuoted(t *testing.T) {
	useRules(t, `
version: 2
rules:
  progress: {match: 進捗する, suggest: [はかどる, 順調に進む]}
  soon: {match: 早めに, ask: いつまでか}
  check: {match: 確認する, replace: 確かめる}
`)
	for source, want := range map[string]string{
		"進捗した。":   `-:1:1: suggest: "進捗した" -> "はかどった" or "順調に進んだ" [rules.progress]`,
		"早めに出す。":  `-:1:1: ask: "早めに": いつまでか [rules.soon]`,
		"確認した。":   `-:1:1: fix: "確認し" -> "確かめ" [rules.check]`,
		"確\n認した。": `-:1:1: suggest: "確\n認し" -> "確かめ" (a line break or markup is in the middle) [rules.check]`,
	} {
		_, out, _ := run(t, source, "check", "-")
		if strings.TrimSpace(out) != want {
			t.Errorf("%s: got %s, want %s", source, out, want)
		}
	}
}

func TestRulesShowWhatHappens(t *testing.T) {
	useRules(t, `
version: 2
rules:
  a: {match: 確認する, replace: 確かめる}
  b: {match: [参照する, 閲覧する], suggest: 見る}
  c: {match: 進捗する, suggest: [はかどる, 順調に進む]}
  d: {match: 早めに, ask: いつまでか}
style: {tone: polite, max-sentence-length: 80}
`)
	_, out, _ := run(t, "", "rules")
	for _, want := range []string{
		`: fix: "確認する" -> "確かめる" [rules.a]` + "\n",
		`: suggest: "参照する" or "閲覧する" -> "見る" [rules.b]` + "\n",
		`: suggest: "進捗する" -> "はかどる" or "順調に進む" [rules.c]` + "\n",
		`: ask: "早めに": いつまでか [rules.d]` + "\n",
		": revise: write in です・ます [style.tone]\n",
		": revise: keep sentences within 80 characters [style.max-sentence-length]\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("got %s, want %s", out, want)
		}
	}
}

func TestRulesShowTheActionOfTheirFindings(t *testing.T) {
	for style, text := range map[string]string{
		"tone: plain":            "使います。",
		"max-sentence-length: 5": "とても長い文を書く。",
		"repeat-tari: true":      "読んだり、書く。",
		"keep-ra: true":          "食べれる。",
		"spacing: never":         "Go を使う。",
		"spelling: auto":         "ユーザーとユーザーとユーザ。",
		"full-width-kana: true":  "ﾃﾞｰﾀを使う。",
	} {
		useRules(t, "version: 2\nstyle: {"+style+"}\n")
		_, listed, _ := run(t, "", "rules")
		_, found, _ := run(t, text, "check", "-")
		action := strings.Split(listed, ": ")[1]
		if !strings.HasPrefix(found, "-:1:") || strings.Split(found, ": ")[1] != action {
			t.Errorf("%s: listed as %s, but found as %s", style, action, found)
		}
	}
}

func TestErrorAsJSON(t *testing.T) {
	useRules(t, "version: 2\nrules:\n  a: {match: A}\n")
	for _, command := range []string{"check", "fix"} {
		code, out, errOut := run(t, "本文。", command, "--json", "-")
		if command == "fix" {
			out, errOut = errOut, out
		}
		var got struct{ Error rule.Error }
		if err := json.Unmarshal([]byte(out), &got); err != nil || code != 2 || errOut != "" {
			t.Fatalf("%s: exit %d: %s%s", command, code, out, errOut)
		}
		if e := got.Error; e.File != rule.File || e.Line != 3 || e.Rule != "rules.a" || e.Message == "" {
			t.Errorf("%s: got %+v", command, e)
		}
	}
}

func TestManyFilesKeepTheirOrder(t *testing.T) {
	useRules(t, "version: 2\nrules:\n  a: {match: 右, replace: 左}\n")
	var want strings.Builder
	for i := range 20 {
		file := fmt.Sprintf("%02d.md", i)
		if err := os.WriteFile(file, []byte(strings.Repeat("本文。\n\n", 20-i)+"右。\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&want, "%s:%d:1: fix: \"右\" -> \"左\" [rules.a]\n", file, 2*(20-i)+1)
	}
	if code, out, errOut := run(t, "", "check", "."); code != 1 || out != want.String() {
		t.Errorf("exit %d: %s%s", code, out, errOut)
	}
	for _, file := range []string{"05.md", "06.md", "15.md"} {
		if err := os.WriteFile(file, []byte("\x92\xb2"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if code, out, errOut := run(t, "", "check", "."); code != 2 || out != "" || errOut != "katanuki: 05.md: not UTF-8\n" {
		t.Errorf("exit %d: %s%s", code, out, errOut)
	}
}

func TestRuleIsCheckedBeforeFiles(t *testing.T) {
	useRules(t, "version: 2\nrules:\n  a: {match: 右, replace: 左}\n")
	if err := os.Mkdir("empty", 0o755); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"check", "-e", "<verb>: x"}, {"find", "<verb>"}} {
		for _, file := range []string{"empty", "missing.md"} {
			if code, out, errOut := run(t, "", append(args, file)...); code != 2 || !strings.Contains(errOut, "<verb>") {
				t.Errorf("%v %s: exit %d: %s%s", args, file, code, out, errOut)
			}
		}
	}
}

func TestFixTheSameFileTwice(t *testing.T) {
	useRules(t, "version: 2\nrules:\n  a: {match: 右, replace: 左}\n")
	if err := os.WriteFile("a.md", []byte("右。\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut := run(t, "", "fix", "a.md", "./a.md", ".")
	if got, _ := os.ReadFile("a.md"); code != 0 || string(got) != "左。\n" || errOut != "a.md:1:1: fixed: \"右\" -> \"左\" [rules.a]\nsummary: fixed=1\n" {
		t.Errorf("exit %d: %q: %s", code, got, errOut)
	}
}

func TestFilesAreHandledOneAtATimeUnlessParallel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var running, most atomic.Int64
		err := eachFile(make([]string, 8), &worker{}, false, func(*worker, int) error {
			most.Store(max(most.Load(), running.Add(1)))
			time.Sleep(time.Second)
			running.Add(-1)
			return nil
		})
		if err != nil || most.Load() != 1 {
			t.Errorf("%d files at once: %v", most.Load(), err)
		}
	})
}

func TestUnknownOptionAsJSON(t *testing.T) {
	for _, args := range [][]string{{"check", "--unknown", "--json", "-"}, {"check", "--json", "--unknown", "-"}} {
		if code, out, errOut := run(t, "", args...); code != 2 || !json.Valid([]byte(out)) || errOut != "" {
			t.Errorf("%v: exit %d: %s%s", args, code, out, errOut)
		}
	}
	if code, out, errOut := run(t, "", "fix", "--json", "-", "--unknown"); code != 2 || !json.Valid([]byte(errOut)) || out != "" {
		t.Errorf("fix: exit %d: %s%s", code, out, errOut)
	}
}

func TestFixPrintsOnlyJSONWithJSON(t *testing.T) {
	useRules(t, "version: 2\nrules:\n  a: {match: 右, replace: 左}\n  b: {match: 早めに, ask: いつまでか}\n")
	if _, out, errOut := run(t, "右。早めに。", "fix", "--json", "-"); out != "左。早めに。" || !json.Valid([]byte(errOut)) {
		t.Errorf("got %q and %s", out, errOut)
	}
}

func TestMessagesAreInEnglish(t *testing.T) {
	useRules(t, "version: 2\nrules:\n  a: {match: A}\n")
	for _, args := range [][]string{{}, {"unknown"}, {"check"}, {"check", "missing.md"}, {"check", "-"}} {
		_, _, errOut := run(t, "", args...)
		for _, r := range errOut {
			if r > unicode.MaxASCII {
				t.Errorf("%v: %s", args, errOut)
				break
			}
		}
	}
}

func TestHelp(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"help"}, {"check", "--help"}, {"rules", "--help"}, {"test", "-h"}, {"--skill", "--help"}} {
		if code, out, _ := run(t, "", args...); code != 0 || out != usage {
			t.Errorf("%v: exit %d: %s", args, code, out)
		}
	}
}

func TestErrors(t *testing.T) {
	for _, args := range [][]string{
		{}, {"unknown"}, {"check"}, {"check", "no-such-file.md"}, {"check", "-e", "矢印なし", "-"},
		{"check", "-e", "確認する → 確かめる", "-"}, {"check", "-e", "<verb>こと: <verb>", "-"}, {"check", "-e", "確認する: <action>する", "-"}, {"rules", "存在しない語"},
		{"check", "-e", "<action>と<action>: <action>", "-"}, {"check", "-e", "確認する: [確かめる, 見る]", "-"}, {"check", "--unknown", "-"}, {"check", "--changed", "-"}, {"find", "-e", "右: 左", "右", "-"},
		{"rules", "右", "左"}, {"rules", "--json"}, {"test", "a.md"}, {"test", "--json"}, {"--skill", "a"}, {"--version", "a"},
	} {
		if code, out, errOut := run(t, "", args...); code != 2 || errOut == "" {
			t.Errorf("%v: exit %d: %s%s", args, code, out, errOut)
		}
	}
	if code, _, errOut := run(t, "\x92\xb2", "check", "-"); code != 2 || !strings.Contains(errOut, "UTF-8") {
		t.Errorf("Shift_JIS: exit %d: %s", code, errOut)
	}
}

func TestRepeatedInlineRules(t *testing.T) {
	code, out, _ := run(t, "右に進む。上を見る。", "fix", "-", "-e", "右: 左", "-e", "上: 下")
	if code != 0 || out != "左に進む。下を見る。" {
		t.Errorf("got %q with exit %d, want both rules applied", out, code)
	}
}

func TestSpellingsAreCountedOverAllFiles(t *testing.T) {
	useRules(t, "version: 2\nstyle: {spelling: auto}\n")
	git, write := newRepository(t)
	write("a.md", "ユーザーを消す。\n")
	write("b.md", "ユーザを見る。\n\nユーザを探す。\n")
	git("init", "-q")
	git("add", ".")
	git("commit", "-qm", "a")
	write("a.md", "ユーザーを消す。\n\nユーザーを足す。\n")
	write("b.md", "ユーザを見る。\n\nユーザを探す。\n\nユーザを選ぶ。\n")

	if code, out, _ := run(t, "", "check", "a.md"); code != 0 {
		t.Errorf("one spelling: exit %d: %s", code, out)
	}
	want := "a.md:3:1: fix: \"ユーザー\" -> \"ユーザ\" (3 of 5 places use \"ユーザ\") [style.spelling]\n"
	if code, out, _ := run(t, "", "check", "--changed", "a.md", "b.md"); code != 1 || out != want {
		t.Errorf("changed: exit %d: %s", code, out)
	}
	if code, out, _ := run(t, "", "check", "--changed", ".", "a.md", "./a.md"); code != 1 || out != want {
		t.Errorf("a file given twice: exit %d: %s", code, out)
	}
	if code, out, _ := run(t, "", "fix", "a.md", "b.md"); code != 0 {
		t.Errorf("fix: exit %d: %s", code, out)
	}
	if got, _ := os.ReadFile("a.md"); string(got) != "ユーザを消す。\n\nユーザを足す。\n" {
		t.Errorf("fixed: %s", got)
	}
	if code, out, _ := run(t, "ユーザを見る。ユーザを探す。ユーザーを消す。", "fix", "-"); code != 0 || out != "ユーザを見る。ユーザを探す。ユーザを消す。" {
		t.Errorf("standard input: exit %d: %s", code, out)
	}
}
