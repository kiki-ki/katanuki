package doc

import (
	"sort"
	"strings"
)

// Object stands in Text for what the writer only mentions, such as code, a URL or the inside of a quotation.
const Object = "\uFFFC"

type Block struct {
	Text       string
	Breaks     []int
	LinkTarget bool
	Paragraph  bool

	source string
	pieces []piece
}

type piece struct {
	at         int
	start, end int
	copied     bool
}

func (b Block) pieceAt(at int) piece {
	return b.pieces[sort.Search(len(b.pieces), func(i int) bool { return b.pieces[i].at > at })-1]
}

func (b Block) Source(start, end int) (from, to int) {
	first, last := b.pieceAt(start), b.pieceAt(end-1)
	from, to = first.start, last.end
	if first.copied {
		from += start - first.at
	}
	if last.copied {
		to = last.start + end - last.at
	}
	return from, to
}

// Restore returns a part of Text with each Object as the document has it.
func (b Block) Restore(start, end int) string {
	var s strings.Builder
	for rest, found := b.Text[start:end], true; found; {
		var before string
		before, rest, found = strings.Cut(rest, Object)
		s.WriteString(before)
		if found {
			from, to := b.Source(end-len(rest)-len(Object), end-len(rest))
			s.WriteString(b.source[from:to])
		}
	}
	return s.String()
}
