package doc

import (
	"iter"
	"slices"
	"sort"
	"strings"
)

// Object stands in Text for what the writer only mentions, such as code, a URL or the inside of a quotation.
const Object = "\uFFFC"

type Block struct {
	Text      string
	Breaks    []int
	Paragraph bool
	Heading   int

	source     string
	pieces     []piece
	linkTarget bool
}

type piece struct {
	at int
	span
}

func (b Block) pieceAt(at int) piece {
	return b.pieces[sort.Search(len(b.pieces), func(i int) bool { return b.pieces[i].at > at })-1]
}

func (b Block) Source(start, end int) (from, to int) {
	first, last := b.pieceAt(start), b.pieceAt(end-1)
	from, to = first.start, last.end
	if first.kind == words {
		from += start - first.at
	}
	if last.kind == words {
		to = last.start + end - last.at
	}
	return from, to
}

func (b Block) IsReferenced(start, end int) bool {
	return b.linkTarget || slices.ContainsFunc(b.pieces, func(p piece) bool {
		return p.link == referenced && p.at < end && start < p.at+p.end-p.start
	})
}

func (b Block) UnlinkedText() iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		for _, p := range b.pieces {
			if p.kind == words && p.link == none && !yield(p.start, b.source[p.start:p.end]) {
				return
			}
		}
	}
}

func (b Block) Unbroken() iter.Seq2[int, string] {
	return func(yield func(int, string) bool) {
		for _, p := range b.pieces {
			if p.kind == words && !yield(p.at, b.source[p.start:p.end]) {
				return
			}
		}
	}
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
