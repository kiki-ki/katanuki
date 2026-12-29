package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/kiki-ki/katanuki/internal/engine"
	"github.com/kiki-ki/katanuki/internal/morph"
	"github.com/kiki-ki/katanuki/internal/rule"
)

const guide = `# katanuki

日本語の文章を、下の「有効な規則」にそろえる。

1. 規則に沿って書く
2. katanuki check --changed ファイル を実行する。ファイルにしない文は katanuki check - に渡す
3. 出力の最後に出る直し方に従い、もう一度 check する。直さなかった指摘は、理由をユーザーに伝える

ユーザーが言葉づかいの決まりを示したら、プロジェクトの katanuki.yaml に足し、katanuki test を通す。
書き方は、このスキーマを読む: https://raw.githubusercontent.com/kiki-ki/katanuki/%s/katanuki.schema.json
`

var released = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

const usage = `katanuki は、日本語の文章を校正するリンター。活用に合わせて自動で直す。

使い方:
  katanuki check ファイル...      規則から外れた箇所を示す
  katanuki fix ファイル...        安全な箇所を直し、残りを示す
  katanuki find 語 ファイル...    活用も含めて探す
  katanuki rules [語か ID]        有効な規則を示す
  katanuki test                   規則に付けた例を確かめる
  katanuki --skill                エージェント向けの手引きを示す
  katanuki --version

ファイルには、ディレクトリと、標準入力を表す - も使える。
ディレクトリでは .md と .txt を読む。

check、fix、find のオプション:
  -e '確認する: 確かめる'    有効な規則の代わりに、この規則を使う。find では使えない
  --changed                  git で前のコミットから変えた行だけを対象にする
  --json                     結果を JSON で示す

終了コード: 0 は指摘なし、1 は指摘あり、2 は失敗。find は、見つかれば 0。

エージェント向け: 手引きが未読なら、katanuki --skill を実行する。
`

type app struct {
	in       io.Reader
	out, err io.Writer
	analyzer *morph.Analyzer
	engines  map[string]*engine.Engine
	override *engine.Engine
}

func Run(args []string, version string, in io.Reader, out, errOut io.Writer) (exitCode int) {
	a := &app{in: in, out: out, err: errOut, engines: map[string]*engine.Engine{}}
	found, err := a.run(args, version)
	if a.analyzer != nil {
		a.analyzer.Close()
	}
	switch {
	case err != nil:
		fmt.Fprintln(errOut, "katanuki:", err)
		return 2
	case found:
		return 1
	}
	return 0
}

func (a *app) run(args []string, version string) (bool, error) {
	if len(args) == 0 {
		return false, errors.New("コマンドがない。使い方は katanuki --help で見られる")
	}
	command, args := args[0], args[1:]
	switch command {
	case "--help", "-h", "help":
		fmt.Fprint(a.out, usage)
		return false, nil
	case "--version":
		fmt.Fprintln(a.out, "katanuki", version)
		return false, nil
	case "--skill":
		return false, a.guide(version)
	case "rules":
		return false, a.rules(strings.Join(args, " "))
	case "test":
		return a.test()
	case "check", "fix", "find":
		found, err := a.scan(command, args)
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(a.out, usage)
			return false, nil
		}
		return found, err
	}
	return false, fmt.Errorf("知らないコマンド: %s", command)
}

func (a *app) guide(version string) error {
	rules, err := rule.Load(".")
	if err != nil {
		return err
	}
	ref := "main"
	if released.MatchString(version) {
		ref = "v" + version
	}
	commands, _, _ := strings.Cut(usage, "\nエージェント向け")
	fmt.Fprintf(a.out, guide+"\n## コマンド\n\n```\n%s```\n\n## 有効な規則\n\n", ref, commands)
	for _, r := range rules {
		fmt.Fprintf(a.out, "- %s: %s\n", r.ID, r)
	}
	return nil
}

func (a *app) rules(word string) error {
	rules, err := rule.Load(".")
	if err != nil {
		return err
	}
	found := false
	for _, r := range rules {
		if line := fmt.Sprintf("%s: %s", r.ID, r); strings.Contains(line, word) {
			found = true
			fmt.Fprintf(a.out, "%s: %s\n", r.Place, line)
		}
	}
	if !found {
		return fmt.Errorf("「%s」を含む規則はない", word)
	}
	return nil
}

func (a *app) test() (bool, error) {
	rules, err := rule.Load(".")
	if err != nil {
		return false, err
	}
	failed, count := false, 0
	for _, r := range rules {
		e, err := a.compile([]rule.Rule{r})
		if err != nil {
			return false, err
		}
		for _, x := range r.Examples {
			count++
			found, err := e.Check(x.From, false)
			if err != nil {
				return false, err
			}
			var got []string
			for _, f := range found {
				for _, s := range f.Suggestions {
					got = append(got, x.From[:f.Start]+s+x.From[f.End:])
				}
			}
			if !slices.Contains(got, x.To) {
				failed = true
				fmt.Fprintf(a.out, "%s: 「%s」が「%s」にならない。結果: %s\n", r.Place, x.From, x.To, strings.Join(got, " / "))
			}
		}
	}
	fmt.Fprintf(a.out, "規則 %d 件、例 %d 件を確かめた\n", len(rules), count)
	return failed, nil
}

func (a *app) compile(rules []rule.Rule) (*engine.Engine, error) {
	if a.analyzer == nil {
		analyzer, err := morph.New()
		if err != nil {
			return nil, err
		}
		a.analyzer = analyzer
	}
	return engine.New(a.analyzer, rules)
}

func (a *app) engineFor(dir string) (*engine.Engine, error) {
	if a.override != nil {
		return a.override, nil
	}
	if e := a.engines[dir]; e != nil {
		return e, nil
	}
	rules, err := rule.Load(dir)
	if err != nil {
		return nil, err
	}
	e, err := a.compile(rules)
	a.engines[dir] = e
	return e, err
}
