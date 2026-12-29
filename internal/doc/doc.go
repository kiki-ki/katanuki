package doc

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

type Block struct {
	Text          string
	SourceOffsets []int
	Breaks        []int
	LinkTarget    bool
	Paragraph     bool
}

const (
	nonProse = 'X'
	captions = `●○■□◆◇`

	indent   = `^[\s\x{3000}]*`
	bullet   = `(?:[-*+]|\d+[.)])\s+`
	symbol   = `[・※` + captions + `]`
	heading  = `#{1,6}\s+`
	footnote = `\[\^[^\]]+\]:`
)

var blockTags = strings.Fields(`
	address article aside blockquote center dd details div dl dt figcaption figure footer form
	h1 h2 h3 h4 h5 h6 header hr li main nav ol p pre section summary table tbody td tfoot th thead tr ul
`)

var (
	layout  = regexp.MustCompile(indent + `(?:` + bullet + `|` + symbol + `\s*)?`)
	marker  = regexp.MustCompile(indent + `(?:>\s*)*(?:` + heading + `|` + footnote + `\s*|` + bullet + `(?:\[[ xX]\]\s+)?|` + symbol + `\s*)?`)
	item    = regexp.MustCompile(indent + `(?:` + bullet + `|` + symbol + `)`)
	caption = regexp.MustCompile(indent + `[` + captions + `]`)
	starts  = regexp.MustCompile(indent + `(?:>|` + heading + `|` + footnote + `)`)

	element  = regexp.MustCompile(`(?i)^ {0,3}</?(?:` + strings.Join(blockTags, `|`) + `)\b`)
	loneTag  = regexp.MustCompile(`^ {0,3}</?[A-Za-z][\w-]*(?:\s[^>]*)?>\s*$`)
	indented = regexp.MustCompile(`^[ \t]`)
	divider  = regexp.MustCompile(`^\s*\|?(?:\s*:?-+:?\s*\|)+(?:\s*:?-+:?\s*)?$`)
	underbar = regexp.MustCompile(`^\s*(?:=+|-+)\s*$`)
	setext   = regexp.MustCompile(`^\s*(?:=+|-{2,}|[-*_](?:\s*[-*_]){2,})\s*$`)
	fence    = regexp.MustCompile("^\\s*(?:>\\s*|[-*+]\\s+|\\d+[.)]\\s+)*(?:(`{3,})[^`]*|(~{3,}).*)$")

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
	blocks  []Block
	text    strings.Builder
	pos     []int
	breaks  []int
	quotes  int
	aside   bool
	caption bool
}

func (b *builder) add(s string, at int) {
	for i := range len(s) {
		b.pos = append(b.pos, at+i)
	}
	b.text.WriteString(s)
}

func (b *builder) begin(line string, markdown, row bool) {
	if b.caption && !indented.MatchString(line) {
		b.flush()
	}
	b.caption = caption.MatchString(line)
	if row || item.MatchString(line) || markdown && starts.MatchString(line) {
		b.flush()
		b.aside = true
	} else if listed := b.aside && b.text.Len() > 0; !markdown && !listed && strings.HasPrefix(line, "\u3000") {
		b.flush()
		b.aside = false
	} else if b.text.Len() == 0 {
		b.aside = markdown && indented.MatchString(line)
	}
}

func (b *builder) flush() {
	if strings.TrimSpace(b.text.String()) != "" {
		b.blocks = append(b.blocks, Block{Text: b.text.String(), SourceOffsets: b.pos, Breaks: b.breaks, Paragraph: !b.aside})
	}
	b.text.Reset()
	b.pos, b.breaks, b.quotes = nil, nil, 0
}

func (b *builder) line(s string, at int, markdown, row bool) {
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
		case opaque.MatchString(rest):
			b.add(string(nonProse), at+i)
			size = len(opaque.FindString(rest))
		case markdown && hardStop.MatchString(rest):
			b.add(" ", at+i)
			b.breaks = append(b.breaks, b.text.Len())
			size = len(hardStop.FindString(rest))
		case markdown && dropped.MatchString(rest):
			size = len(dropped.FindString(rest))
		case row && char == "|":
			b.flush()
		default:
			b.add(char, at+i)
		}
		i += size
	}
}

func Blocks(source string, markdown bool) []Block {
	const bom = "\ufeff"
	var b builder
	at, fenced, comment := 0, "", false
	if strings.HasPrefix(source, bom) {
		at, source = len(bom), source[len(bom):]
	}
	front, table, markup := false, false, false
	lines := strings.SplitAfter(source, "\n")
	for n, raw := range lines {
		line, start := strings.TrimRight(raw, "\r\n"), at
		at += len(raw)
		if !markdown {
			if strings.TrimSpace(line) == "" || setext.MatchString(line) {
				b.flush()
			} else {
				b.begin(line, false, false)
				skip := len(layout.FindString(line))
				b.line(line[skip:], start+skip, false, false)
			}
			continue
		}
		if n == 0 && line == "---" {
			front = true
			continue
		}
		if front {
			front = line != "---"
			continue
		}
		if m := fence.FindStringSubmatch(line); m != nil && (fenced == "" || strings.HasPrefix(m[1]+m[2], fenced)) {
			if fenced == "" {
				fenced = m[1] + m[2]
			} else {
				fenced = ""
			}
			b.flush()
			table = false
			continue
		}
		if fenced != "" {
			continue
		}
		if !comment && strings.HasPrefix(strings.TrimSpace(line), "<!--") {
			comment = true
		}
		if comment {
			comment = !strings.Contains(line, "-->")
			continue
		}
		if strings.TrimSpace(line) == "" || setext.MatchString(line) {
			b.aside = b.aside || underbar.MatchString(line)
			b.flush()
			table, markup = false, false
			continue
		}
		if table && divider.MatchString(line) {
			continue
		}
		table = table && !item.MatchString(line) && !starts.MatchString(line)
		table = table || n+1 < len(lines) && strings.Contains(line, "|") && divider.MatchString(strings.TrimRight(lines[n+1], "\r\n"))
		row := table || strings.HasPrefix(strings.TrimSpace(line), "|")
		if element.MatchString(line) {
			b.flush()
			markup = true
		}
		markup = markup || b.text.Len() == 0 && loneTag.MatchString(line)
		b.begin(line, true, row)
		b.aside = b.aside || markup
		skip := len(marker.FindString(line))
		b.line(line[skip:], start+skip, true, row)
		if strings.HasPrefix(strings.TrimSpace(line), "#") {
			before := len(b.blocks)
			b.flush()
			if len(b.blocks) > before {
				b.blocks[before].LinkTarget = !strings.Contains(line, "{#")
			}
		}
	}
	b.flush()
	return b.blocks
}
