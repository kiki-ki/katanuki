package doc

import (
	"regexp"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

const hidden = '\x01'

var (
	template = regexp.MustCompile(`(?s)\{\{.*?\}\}|\{%.*?%\}`)
	borrowed = regexp.MustCompile(`「(?:[^「」]|「[^「」]*」)*」|『[^『』]*』|https?://[^\s)>」）。、]+`)

	documentParser = parser.NewParser(
		parser.WithBlockParsers(parser.DefaultBlockParsers()...),
		parser.WithInlineParsers(parser.DefaultInlineParsers()...),
		parser.WithParagraphTransformers(append(parser.DefaultParagraphTransformers(),
			util.Prioritized(extension.NewTableParagraphTransformer(), 200))...),
	)
)

func hide(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c != '\n' {
			b[i] = hidden
		}
	}
	return string(b)
}

func Prose(source string, markdown bool) string {
	shown := []byte(hide(source))
	if !markdown {
		for _, b := range plainBlocks(source) {
			for i, at := range b.SourceOffsets {
				if b.Paragraph && b.Text[i] == source[at] {
					shown[at] = source[at]
				}
			}
		}
		return string(shown)
	}
	start := len(front.FindString(source))
	body := []byte(template.ReplaceAllStringFunc(source[start:], hide))
	root := documentParser.Parse(text.NewReader(body))
	for block := root.FirstChild(); block != nil; block = block.NextSibling() {
		if block.Kind() != ast.KindParagraph {
			continue
		}
		_ = ast.Walk(block, func(n ast.Node, _ bool) (ast.WalkStatus, error) {
			switch n := n.(type) {
			case *ast.Link, *ast.Image, *ast.CodeSpan:
				return ast.WalkSkipChildren, nil
			case *ast.Text:
				copy(shown[start+n.Segment.Start:], body[n.Segment.Start:n.Segment.Stop])
			}
			return ast.WalkContinue, nil
		})
	}
	return borrowed.ReplaceAllStringFunc(string(shown), hide)
}
