package doc

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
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

	code           = regexp.MustCompile("`+[^`\n]+`+")
	halfWidthQuote = regexp.MustCompile(`^｢[^｢｣]+｣`)
	url            = regexp.MustCompile(`^https?://[^\s)>」）。、]+`)
	// goldmark leaves ** between punctuation and Japanese as text, though the writer meant it as markup.
	mark = regexp.MustCompile(`^(?:\*{1,3}|__|~~|\[\^[^\]\n]+\]|\{#[^}\n]*\})`)
)

type spanKind int

const (
	words spanKind = iota
	object
	lineBreak
)

type link int

const (
	none link = iota
	linked
	referenced
)

type span struct {
	start, end int
	kind       spanKind
	link       link
}

func (s span) continues(next span) bool {
	return s.end == next.start && s.kind == next.kind
}

func Blocks(source string, markdown bool) []Block {
	if markdown {
		return markdownBlocks(source)
	}
	return plainBlocks(source)
}

func plainBlocks(source string) []Block {
	b := builder{source: source}
	at := 0
	for raw := range strings.SplitAfterSeq(source, "\n") {
		end := at + len(raw)
		if s := strings.TrimPrefix(raw, "\ufeff"); strings.TrimSpace(s) == "" || rule.MatchString(s) {
			b.flush()
		} else {
			start := end - len(s)
			rest := start
			var spans []span
			for _, c := range code.FindAllStringIndex(s, -1) {
				spans = append(spans, span{start: rest, end: start + c[0]}, span{start: start + c[0], end: start + c[1], kind: object})
				rest = start + c[1]
			}
			b.line(start, end, append(spans, span{start: rest, end: end}))
		}
		at = end
	}
	b.flush()
	return b.blocks
}

type builder struct {
	source   string
	markdown bool
	blocks   []Block
	text     strings.Builder
	pieces   []piece
	breaks   []int
	quotes   int
	aside    bool
	caption  bool
}

func (b *builder) copy(start, end int, link link) {
	if last := len(b.pieces) - 1; last >= 0 && b.pieces[last].continues(span{start: start}) {
		b.pieces[last].end = end
	} else {
		b.pieces = append(b.pieces, piece{b.text.Len(), span{start, end, words, link}})
	}
	b.text.WriteString(b.source[start:end])
}

func (b *builder) replace(s span, by string) {
	b.pieces = append(b.pieces, piece{b.text.Len(), s})
	b.text.WriteString(by)
}

func (b *builder) begin(line string) {
	if b.caption && !indented.MatchString(line) {
		b.flush()
	}
	b.caption = caption.MatchString(line)
	if item.MatchString(line) {
		b.flush()
		b.aside = true
	} else if listed := b.aside && b.text.Len() > 0; !b.markdown && !listed && strings.HasPrefix(line, "\u3000") {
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

func (b *builder) line(start, end int, spans []span) {
	line := strings.TrimRight(b.source[start:end], "\r\n")
	end = start + len(line)
	inside := func(s span) bool { return s.kind == object && s.start < start && start < s.end }
	if !slices.ContainsFunc(spans, inside) {
		b.begin(line)
		start += len(layout.FindString(line))
	}
	b.text.Grow(len(line))
	for _, s := range spans {
		switch {
		case s.start >= end || s.end < start || s.kind != words && s.start < start:
		case s.kind == words:
			b.words(max(start, s.start), min(end, s.end), s.link)
		case b.quotes > 0:
			b.pieces[len(b.pieces)-1].end = s.end
		case s.kind == object:
			b.replace(s, Object)
		case s.kind == lineBreak:
			b.replace(s, " ")
			b.breaks = append(b.breaks, b.text.Len())
		}
	}
}

func (b *builder) words(start, end int, link link) {
	for at := start; at < end; {
		rest := b.source[at:end]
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
				b.copy(at, at+size, link)
			} else {
				b.pieces[len(b.pieces)-1].end = at + size
			}
		case char == "「" || char == "『":
			b.quotes++
			b.copy(at, at+size, link)
			b.replace(span{at + size, at + size, object, link}, Object)
		case char == "h" && url.MatchString(rest):
			size = len(url.FindString(rest))
			b.replace(span{at, at + size, object, link}, Object)
		case char == "｢" && halfWidthQuote.MatchString(rest):
			size = len(halfWidthQuote.FindString(rest))
			inside, closing := at+len("｢"), at+size-len("｣")
			b.copy(at, inside, link)
			b.replace(span{inside, closing, object, link}, Object)
			b.copy(closing, at+size, link)
		case char == hidden:
			for size < len(rest) && rest[size:size+1] == hidden {
				size++
			}
			b.replace(span{at, at + size, object, link}, Object)
		case b.markdown && mark.MatchString(rest):
			size = len(mark.FindString(rest))
		default:
			b.copy(at, at+size, link)
		}
		at += size
	}
}
