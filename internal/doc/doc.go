package doc

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

type Block struct {
	Text          string
	SourceOffsets []int
	Breaks        []int
	LinkTarget    bool
	Paragraph     bool
}

type Comment struct {
	Start int
	Text  string
}

const (
	nonProse = 'X'
	captions = `●○■□◆◇`

	indent   = `^[\s\x{3000}]*`
	bullet   = `(?:[-*+]|\d+[.)])\s+`
	symbol   = `[・※` + captions + `]`
	footnote = `\[\^[^\]]+\]:`
)

var (
	layout   = regexp.MustCompile(indent + `(?:` + bullet + `|(?:` + symbol + `|` + footnote + `)\s*)?(?:\[[ xX]\]\s+)?`)
	item     = regexp.MustCompile(indent + `(?:` + bullet + `|` + symbol + `|` + footnote + `)`)
	caption  = regexp.MustCompile(indent + `[` + captions + `]`)
	indented = regexp.MustCompile(`^[ \t]`)
	rule     = regexp.MustCompile(`^\s*(?:=+|-{2,}|[-*_](?:\s*[-*_]){2,})\s*$`)
	tag      = regexp.MustCompile(`^\s*</?[A-Za-z]`)
	front    = regexp.MustCompile(`^(?:\x{feff})?(?:---\r?\n(?s:.*?\n)??---(?:\r?\n|$))?`)

	comment  = regexp.MustCompile(`<!--.*?-->`)
	hardStop = regexp.MustCompile(`^(?:<br\s*/?>|(?:  +|\\)$)`)
	opaque   = regexp.MustCompile("^(?:`+[^`]+`+|https?://[^\\s)>」）。、]+)")
	dropped  = regexp.MustCompile(`^(?:` + strings.Join([]string{
		comment.String(),
		`\]\([^)\n]*\)`, `\]\[[^\]\n]*\]`, `\[\^[^\]\n]+\]`, `!?\[`, `\]`,
		`\*{1,3}`, `__`, `~~`,
		`</?[A-Za-z][^>\n]*>`,
		`\{#[^}\n]*\}`,
	}, `|`) + `)`)
)

type builder struct {
	blocks   []Block
	comments []Comment
	text     strings.Builder
	pos      []int
	breaks   []int
	quotes   int
	aside    bool
	caption  bool
}

func (b *builder) add(s string, at int) {
	for i := range len(s) {
		b.pos = append(b.pos, at+i)
	}
	b.text.WriteString(s)
}

func (b *builder) begin(line string, markdown bool) {
	if b.caption && !indented.MatchString(line) {
		b.flush()
	}
	b.caption = caption.MatchString(line)
	if item.MatchString(line) {
		b.flush()
		b.aside = true
	} else if listed := b.aside && b.text.Len() > 0; !markdown && !listed && strings.HasPrefix(line, "\u3000") {
		b.flush()
		b.aside = false
	} else if b.text.Len() == 0 {
		b.aside = false
	}
}

func (b *builder) flush() {
	if strings.TrimSpace(b.text.String()) != "" {
		b.blocks = append(b.blocks, Block{Text: b.text.String(), SourceOffsets: b.pos, Breaks: b.breaks, Paragraph: !b.aside})
	}
	b.text.Reset()
	b.pos, b.breaks, b.quotes = nil, nil, 0
}

func (b *builder) line(raw string, at int, markdown bool) {
	s := strings.TrimRight(raw, "\r\n")
	b.begin(s, markdown)
	skip := len(layout.FindString(s))
	s, at = s[skip:], at+skip
	for i := 0; i < len(s); {
		rest := s[i:]
		_, size := utf8.DecodeRuneInString(rest)
		char := rest[:size]
		switch {
		case char == "「" || char == "『":
			if b.quotes == 0 {
				b.add(char+string(nonProse), at+i)
			}
			b.quotes++
		case (char == "」" || char == "』") && b.quotes > 0:
			b.quotes--
			if b.quotes == 0 {
				b.add(char, at+i)
			}
		case b.quotes > 0:
		case size > 1:
			b.add(char, at+i)
		case opaque.MatchString(rest):
			b.add(string(nonProse), at+i)
			size = len(opaque.FindString(rest))
		case markdown && hardStop.MatchString(rest):
			b.add(" ", at+i)
			b.breaks = append(b.breaks, b.text.Len())
			size = len(hardStop.FindString(rest))
		case markdown && dropped.MatchString(rest):
			size = len(dropped.FindString(rest))
			if strings.HasPrefix(rest, "<!--") {
				b.comments = append(b.comments, Comment{at + i, rest[:size]})
			}
		default:
			b.add(char, at+i)
		}
		i += size
	}
}

func Blocks(source string, markdown bool) ([]Block, []Comment) {
	if !markdown {
		return plainBlocks(source), nil
	}
	start := len(front.FindString(source))
	source = source[start:]
	root := blockParser.Parse(text.NewReader([]byte(source)))
	var blocks []Block
	var comments []Comment
	_ = ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if html, ok := n.(*ast.HTMLBlock); ok && entering && html.HTMLBlockType == ast.HTMLBlockType2 {
			for _, l := range n.Lines().Sliced(0, n.Lines().Len()) {
				for _, m := range comment.FindAllStringIndex(source[l.Start:l.Stop], -1) {
					comments = append(comments, Comment{start + l.Start + m[0], source[l.Start+m[0] : l.Start+m[1]]})
				}
			}
		}
		if !entering || !isProse(n) {
			return ast.WalkContinue, nil
		}
		var b builder
		linkTarget := n.Kind() == ast.KindHeading
		for _, l := range n.Lines().Sliced(0, n.Lines().Len()) {
			line := source[l.Start:l.Stop]
			if n.Kind() == ast.KindHTMLBlock && tag.MatchString(line) {
				b.flush()
			}
			linkTarget = linkTarget && !strings.Contains(line, "{#")
			b.line(line, start+l.Start, true)
		}
		b.flush()
		comments = append(comments, b.comments...)
		for _, block := range b.blocks {
			block.LinkTarget = linkTarget
			block.Paragraph = block.Paragraph && n.Kind() == ast.KindParagraph && n.Parent() == root
			blocks = append(blocks, block)
		}
		return ast.WalkSkipChildren, nil
	})
	return blocks, comments
}

func isProse(n ast.Node) bool {
	switch n.Kind() {
	case ast.KindParagraph, ast.KindTextBlock, ast.KindHeading, east.KindTableCell:
		return true
	case ast.KindHTMLBlock:
		return n.(*ast.HTMLBlock).HTMLBlockType >= ast.HTMLBlockType6
	}
	return false
}

var blockParser = parser.NewParser(
	parser.WithBlockParsers(parser.DefaultBlockParsers()...),
	parser.WithParagraphTransformers(util.Prioritized(extension.NewTableParagraphTransformer(), 0)),
)

func plainBlocks(source string) []Block {
	var b builder
	at := 0
	for raw := range strings.SplitAfterSeq(source, "\n") {
		if s := strings.TrimPrefix(raw, "\ufeff"); strings.TrimSpace(s) == "" || rule.MatchString(s) {
			b.flush()
		} else {
			b.line(s, at+len(raw)-len(s), false)
		}
		at += len(raw)
	}
	b.flush()
	return b.blocks
}
