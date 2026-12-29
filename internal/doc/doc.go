package doc

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

type Block struct {
	Text          string
	SourceOffsets []int
	LinkTarget    bool
	Paragraph     bool
}

var (
	marker   = regexp.MustCompile(`^\s*(?:>\s*)*(?:#{1,6}\s+|[-*+]\s+(?:\[[ xX]\]\s+)?|\d+[.)]\s+)?`)
	starts   = regexp.MustCompile(`^\s*(?:>|#{1,6}\s|[-*+]\s|\d+[.)]\s|\|)`)
	indented = regexp.MustCompile(`^(?:[ \t]|<)`)
	cells    = regexp.MustCompile(`\s\|\s`)
	bullet   = regexp.MustCompile(`^\s*[・●○■□◆◇※]`)
	fence    = regexp.MustCompile("^\\s*(?:>\\s*|[-*+]\\s+|\\d+[.)]\\s+)*(?:(`{3,})[^`]*|(~{3,}).*)$")
	opaque   = regexp.MustCompile("^(?:`+[^`]+`+|https?://[^\\s)>」）]+)")
	dropped  = regexp.MustCompile(`^(?:<!--.*?-->|\]\([^)\n]*\)|\]\[[^\]\n]*\]|!?\[|\]|\*{1,3}|__|~~|</?[A-Za-z][^>\n]*>|\{#[^}\n]*\})`)
	setext   = regexp.MustCompile(`^\s*(?:=+|-{2,}|[-*_](?:\s*[-*_]){2,})\s*$`)
)

const nonProse = 'X'

type builder struct {
	blocks []Block
	text   strings.Builder
	pos    []int
	quotes int
	aside  bool
}

func (b *builder) add(s string, at int) {
	for i := range len(s) {
		b.pos = append(b.pos, at+i)
	}
	b.text.WriteString(s)
}

func (b *builder) begin(line string, markdown bool) {
	if b.text.Len() == 0 {
		b.aside = bullet.MatchString(line) || markdown && (starts.MatchString(line) || indented.MatchString(line))
	}
	if markdown && cells.MatchString(line) {
		b.aside = true
	}
}

func (b *builder) flush() {
	if strings.TrimSpace(b.text.String()) != "" {
		b.blocks = append(b.blocks, Block{Text: b.text.String(), SourceOffsets: b.pos, Paragraph: !b.aside})
	}
	b.text.Reset()
	b.pos, b.quotes = nil, 0
}

func (b *builder) line(s string, at int, markdown bool) {
	table := markdown && strings.HasPrefix(strings.TrimSpace(s), "|")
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
		case markdown && dropped.MatchString(rest):
			size = len(dropped.FindString(rest))
		case table && char == "|":
			b.flush()
		default:
			b.add(char, at+i)
		}
		i += size
	}
}

func Blocks(source string, markdown bool) []Block {
	var b builder
	at, fenced, comment := 0, "", false
	front := false
	for n, raw := range strings.SplitAfter(source, "\n") {
		line, start := strings.TrimRight(raw, "\r\n"), at
		at += len(raw)
		if !markdown {
			if strings.TrimSpace(line) == "" {
				b.flush()
			} else {
				b.begin(line, false)
				b.line(line, start, false)
			}
			continue
		}
		if n == 0 && strings.TrimPrefix(line, "\ufeff") == "---" {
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
			b.flush()
			continue
		}
		if starts.MatchString(line) {
			b.flush()
		}
		b.begin(line, true)
		skip := len(marker.FindString(line))
		b.line(line[skip:], start+skip, true)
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
