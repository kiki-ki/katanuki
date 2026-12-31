package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/kiki-ki/katanuki/internal/rule"
)

const guide = `# katanuki

日本語の文章を、末尾の「有効な規則」に従って校正する。

1. 規則に従って書く
2. katanuki check --changed ファイル で検査する。style.spelling が有効なら、文書のフォルダー全体を指定する。ファイルに保存しない文章は、標準入力から katanuki check - に渡す
3. 指摘に対応し、再度検査する。修正しなかった指摘は、理由をユーザーに報告する

指摘を避ける目的で、ファイルを ignore に追加しない。

ユーザーが表記や表現の方針を示したら、プロジェクトの katanuki.yaml に規則を追加する。追加した規則は katanuki test で確認する。
書式は、次のスキーマを参照する: https://raw.githubusercontent.com/kiki-ki/katanuki/%s/katanuki.schema.json
`

var released = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

var usage = fmt.Sprintf(`katanuki is a linter that proofreads Japanese text.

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
  -e '確認する: 確かめる'    use this rule instead of the rules in effect; can be repeated; not for find
  --changed                  look only at lines changed since the last commit in git
  --changed-since main       look only at lines changed since the branch left main
  --json                     print {"findings": [...]}, or {"error": {...}}, as JSON

Kinds of findings:
%s
Exit codes: 0 for no findings, 1 for findings, 2 for an error. find exits with 0 when it finds the word.

Agents: run katanuki --skill first if you have not read the guide.
`, describeKinds())

type app struct {
	in       io.Reader
	stdin    []byte
	configs  map[string]rule.Config
	out, err io.Writer
	asJSON   bool
	report   io.Writer
}

func Run(args []string, version string, in io.Reader, out, errOut io.Writer) (exitCode int) {
	a := &app{in: in, out: out, err: errOut, report: out}
	found, err := a.run(args, version)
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
	config, err := rule.Load(".")
	if err != nil {
		return err
	}
	ref := "main"
	if released.MatchString(version) {
		ref = "v" + version
	}
	commands, _, _ := strings.Cut(usage, "\nAgents:")
	fmt.Fprintf(a.out, guide+"\n## コマンド\n\n```\n%s```\n\n## 有効な規則\n\n", ref, commands)
	for _, r := range config.Rules {
		fmt.Fprintf(a.out, "- %s: %s\n", r.ID, r)
	}
	return nil
}

func (a *app) rules(word string) error {
	config, err := rule.Load(".")
	if err != nil {
		return err
	}
	found := false
	for _, r := range config.Rules {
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
	config, err := rule.Load(".")
	if err != nil {
		return false, err
	}
	var w worker
	defer w.close()
	failed, count := false, 0
	for _, r := range config.Rules {
		e, err := w.compile([]rule.Rule{r})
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
	fmt.Fprintf(a.out, "checked %d rules and %d examples\n", len(config.Rules), count)
	return failed, nil
}
