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

const usage = `katanuki is a linter that proofreads Japanese text.

Usage:
  katanuki check FILE...        show what breaks the rules
  katanuki fix FILE...          fix what is safe to fix, and show the rest
  katanuki find WORD FILE...    find a word in any inflected form
  katanuki rules [WORD|ID]      list the rules in effect
  katanuki test                 check the examples of the rules
  katanuki --skill              print the guide for agents
  katanuki --version

FILE can also be a directory, or - for standard input.
In a directory, .md and .txt files are read.

Options for check, fix and find:
  -e '確認する: 確かめる'    use this rule instead of the rules in effect; not for find
  --changed                  look only at lines changed since the last commit in git
  --json                     print the results, or the error, as JSON

Exit codes: 0 for no findings, 1 for findings, 2 for an error. find exits with 0 when it finds the word.

Agents: run katanuki --skill first if you have not read the guide.
`

type app struct {
	in       io.Reader
	out, err io.Writer
	analyzer *morph.Analyzer
	engines  map[string]*engine.Engine
	override *engine.Engine
	asJSON   bool
	report   io.Writer
}

func Run(args []string, version string, in io.Reader, out, errOut io.Writer) (exitCode int) {
	a := &app{in: in, out: out, err: errOut, report: out, engines: map[string]*engine.Engine{}}
	found, err := a.run(args, version)
	if a.analyzer != nil {
		a.analyzer.Close()
	}
	switch {
	case err != nil:
		a.fail(err)
		return 2
	case found:
		return 1
	}
	return 0
}

func (a *app) run(args []string, version string) (bool, error) {
	if len(args) == 0 {
		return false, errors.New("no command; see katanuki --help")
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
	return false, fmt.Errorf("unknown command %q; see katanuki --help", command)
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
	commands, _, _ := strings.Cut(usage, "\nAgents:")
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
		return fmt.Errorf("no rule contains %s", rule.Quote(word))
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
				result := "no suggestion"
				if len(got) > 0 {
					result = quoteAll(got)
				}
				fmt.Fprintf(a.out, "%s: %s: %s does not become %s; got %s\n", r.Place, r.ID, rule.Quote(x.From), rule.Quote(x.To), result)
			}
		}
	}
	fmt.Fprintf(a.out, "checked %d rules and %d examples\n", len(rules), count)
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
