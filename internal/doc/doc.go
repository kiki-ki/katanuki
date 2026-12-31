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

const (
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
	front    = regexp.MustCompile(`^(?:\x{feff})?(?:(?:---\r?\n(?s:.*?\n)??---|\+{3}\r?\n(?s:.*?\n)??\+{3})(?:\r?\n|$))?`)

	hardStop = regexp.MustCompile(`^(?:<br\s*/?>|(?:  +|\\)$)`)
	opaque   = regexp.MustCompile("^(?:`+[^`]+`+|https?://[^\\s)>」）。、]+)")
	dropped  = regexp.MustCompile(`^(?:` + strings.Join([]string{
		`<!--.*?-->`,
		`\]\([^)\n]*\)`, `\]\[[^\]\n]*\]`, `\[\^[^\]\n]+\]`, `!?\[`, `\]`,
		`\*{1,3}`, `__`, `~~`,
		`</?[A-Za-z][^>\n]*>`,
		`\{#[^}\n]*\}`,
	}, `|`) + `)`)
)

type builder struct {
	source  string
	blocks  []Block
	text    strings.Builder
	pieces  []piece
	breaks  []int
	quotes  int
	aside   bool
	caption bool
}

func (b *builder) copy(start, end int) {
	if last := len(b.pieces) - 1; last >= 0 && b.pieces[last].copied && b.pieces[last].end == start {
		b.pieces[last].end = end
	} else {
		b.pieces = append(b.pieces, piece{b.text.Len(), start, end, true})
	}
	b.text.WriteString(b.source[start:end])
}

func (b *builder) replace(start, end int, by string) {
	b.pieces = append(b.pieces, piece{b.text.Len(), start, end, false})
	b.text.WriteString(by)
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
		b.blocks = append(b.blocks, Block{Text: b.text.String(), Breaks: b.breaks, Paragraph: !b.aside, source: b.source, pieces: b.pieces})
	}
	b.text.Reset()
	b.pieces, b.breaks, b.quotes = nil, nil, 0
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
		case b.quotes > 0:
			switch char {
			case "「", "『":
				b.quotes++
			case "」", "』":
				b.quotes--
			}
			if b.quotes == 0 {
				b.copy(at+i, at+i+size)
			} else {
				b.pieces[len(b.pieces)-1].end = at + i + size
			}
		case char == "「" || char == "『":
			b.quotes++
			b.copy(at+i, at+i+size)
			b.replace(at+i+size, at+i+size, Object)
		case size > 1:
			b.copy(at+i, at+i+size)
		case opaque.MatchString(rest):
			size = len(opaque.FindString(rest))
			b.replace(at+i, at+i+size, Object)
		case markdown && hardStop.MatchString(rest):
			size = len(hardStop.FindString(rest))
			b.replace(at+i, at+i+size, " ")
			b.breaks = append(b.breaks, b.text.Len())
		case markdown && dropped.MatchString(rest):
			size = len(dropped.FindString(rest))
		default:
			b.copy(at+i, at+i+size)
		}
		i += size
	}
}

func Blocks(source string, markdown bool) []Block {
	if !markdown {
		return plainBlocks(source)
	}
	start := len(front.FindString(source))
	body := source[start:]
	root := blockParser.Parse(text.NewReader([]byte(body)))
	var blocks []Block
	_ = ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || !isProse(n) {
			return ast.WalkContinue, nil
		}
		b := builder{source: source}
		linkTarget := n.Kind() == ast.KindHeading
		for _, l := range n.Lines().Sliced(0, n.Lines().Len()) {
			line := body[l.Start:l.Stop]
			if n.Kind() == ast.KindHTMLBlock && tag.MatchString(line) {
				b.flush()
			}
			linkTarget = linkTarget && !strings.Contains(line, "{#")
			b.line(line, start+l.Start, true)
		}
		b.flush()
		for _, block := range b.blocks {
			block.LinkTarget = linkTarget
			block.Paragraph = block.Paragraph && n.Kind() == ast.KindParagraph && n.Parent() == root
			blocks = append(blocks, block)
		}
		return ast.WalkSkipChildren, nil
	})
	return blocks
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
	b := builder{source: source}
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
