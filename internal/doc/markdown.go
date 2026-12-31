package doc

import (
	"bytes"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

const inTag = "(?:[^`\\n]|\\n[^\\S\\n]*[^\\s`])*?"

var (
	front = regexp.MustCompile(`^(?:\x{feff})?(?:(?:---\r?\n(?s:.*?\n)??---|\+{3}\r?\n(?s:.*?\n)??\+{3})(?:\r?\n|$))?`)
	tag   = regexp.MustCompile(`^\s*</?[A-Za-z]`)
	// template is a tag of a template, such as a shortcode of Hugo. It stays within a paragraph and outside code.
	template = regexp.MustCompile("\\{\\{" + inTag + "\\}\\}|\\{%" + inTag + "%\\}")
	tagName  = regexp.MustCompile(`^</?[A-Za-z]+`)

	inlineParsers = parser.WithInlineParsers(
		util.Prioritized(parser.NewCodeSpanParser(), 100),
		util.Prioritized(parser.NewLinkParser(), 200),
		util.Prioritized(parser.NewAutoLinkParser(), 300),
		util.Prioritized(parser.NewRawHTMLParser(), 400),
	)
	documentParser = parser.NewParser(
		parser.WithBlockParsers(parser.DefaultBlockParsers()...),
		parser.WithParagraphTransformers(
			util.Prioritized(linkReferences{}, 100),
			util.Prioritized(extension.NewTableParagraphTransformer(), 200),
		),
		inlineParsers,
	)
	htmlParser = parser.NewParser(
		parser.WithBlockParsers(util.Prioritized(parser.NewParagraphParser(), 100)),
		inlineParsers,
	)
)

// linkReferences leaves footnotes, which look like link references to goldmark.
type linkReferences struct{}

func (linkReferences) Transform(n *ast.Paragraph, reader text.Reader, pc parser.Context) {
	for _, line := range n.Lines().Sliced(0, n.Lines().Len()) {
		if bytes.HasPrefix(line.Value(reader.Source()), []byte("[^")) {
			return
		}
	}
	parser.LinkReferenceParagraphTransformer.Transform(n, reader, pc)
}

func markdownBlocks(source string) []Block {
	start := len(front.FindString(source))
	templates := template.FindAllStringIndex(source[start:], -1)
	body := []byte(source[start:])
	for _, t := range templates {
		hide(body[t[0]:t[1]])
	}
	root := documentParser.Parse(text.NewReader(body))
	var blocks []Block
	_ = ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering || !isProse(n) {
			return ast.WalkContinue, nil
		}
		b := builder{source: source, markdown: true}
		var spans []span
		if n.Kind() == ast.KindHTMLBlock {
			lines := n.Lines()
			from, to := lines.At(0).Start, lines.At(lines.Len()-1).Stop
			html := body[from:to]
			spans = spansIn(htmlParser.Parse(text.NewReader(html)), html, start+from)
		} else {
			spans = spansIn(n, body, start)
		}
		if len(templates) > 0 {
			spans = splitAt(templates, start, spans)
		}
		linkTarget := n.Kind() == ast.KindHeading
		for _, l := range n.Lines().Sliced(0, n.Lines().Len()) {
			line := source[start+l.Start : start+l.Stop]
			if n.Kind() == ast.KindHTMLBlock && tag.MatchString(line) {
				b.flush()
			}
			linkTarget = linkTarget && !strings.Contains(line, "{#")
			if len(templates) > 0 && strings.TrimSpace(template.ReplaceAllString(line, "")) == "" {
				b.flush()
				continue
			}
			b.line(start+l.Start, start+l.Stop, spans)
		}
		b.flush()
		for _, block := range b.blocks {
			block.linkTarget = linkTarget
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

// spansIn returns the text of a node and what it mentions. The rest is markup.
func spansIn(root ast.Node, body []byte, offset int) (spans []span) {
	link := none
	opened, name := -1, ""
	add := func(start, end int, kind spanKind) {
		s := span{offset + start, offset + end, kind, link}
		if last := len(spans) - 1; kind == words && last >= 0 && spans[last].continues(s) {
			spans[last].end = s.end
		} else {
			spans = append(spans, s)
		}
	}
	_ = ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			if n.Kind() == ast.KindLink || n.Kind() == ast.KindImage {
				link = none
			}
			return ast.WalkContinue, nil
		}
		switch n := n.(type) {
		case *ast.Link:
			link = linkOf(n.Reference)
		case *ast.Image:
			link = linkOf(n.Reference)
		case *ast.Text:
			add(n.Segment.Start, n.Segment.Stop, words)
			if n.HardLineBreak() {
				add(n.Segment.Stop, n.Segment.Stop+bytes.IndexByte(body[n.Segment.Stop:], '\n'), lineBreak)
			}
		case *ast.CodeSpan:
			end := n.LastChild().(*ast.Text).Segment.Stop
			opening := body[n.Pos():]
			if ticks := opening[:len(opening)-len(bytes.TrimLeft(opening, "`"))]; len(ticks) > 0 {
				end += bytes.Index(body[end:], ticks) + len(ticks)
			}
			add(n.Pos(), end, object)
			return ast.WalkSkipChildren, nil
		case *ast.AutoLink:
			add(n.Pos(), n.Pos()+len(n.Label(body))+len("<>"), object)
		case *ast.RawHTML:
			start, end := n.Segments.At(0).Start, n.Segments.At(n.Segments.Len()-1).Stop
			switch t := strings.ToLower(string(tagName.Find(body[start:end]))); {
			case t == "<br":
				add(start, end, lineBreak)
			case name == "" && slices.Contains([]string{"<code", "<pre"}, t):
				opened, name = len(spans), "</"+t[1:]
				add(start, end, object)
			case name != "" && t == name:
				spans[opened].end = offset + end
				spans, name = spans[:opened+1], ""
			}
		}
		return ast.WalkContinue, nil
	})
	if name != "" {
		spans = slices.Delete(spans, opened, opened+1)
	}
	return spans
}

func linkOf(r *ast.ReferenceLink) link {
	if r != nil && r.Type != ast.ReferenceLinkFull {
		return label
	}
	return linked
}

func hide(b []byte) {
	for i := range b {
		if b[i] != '\n' {
			b[i] = 'x'
		}
	}
}

func splitAt(templates [][]int, offset int, spans []span) (split []span) {
	for _, s := range spans {
		first := sort.Search(len(templates), func(i int) bool { return offset+templates[i][1] > s.start })
		for _, t := range templates[first:] {
			t := span{offset + t[0], offset + t[1], object, s.link}
			if s.kind != words || t.start >= s.end {
				break
			}
			if s.start <= t.start {
				split = append(split, span{s.start, t.start, words, s.link}, t)
			}
			s.start = t.end
		}
		if s.start < s.end {
			split = append(split, s)
		}
	}
	return split
}
