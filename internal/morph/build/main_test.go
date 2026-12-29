package main

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"

	"github.com/kiki-ki/katanuki/internal/morph/column"
)

func TestSlimKeepsEveryWord(t *testing.T) {
	rows := []string{
		"動詞,一般,*,*,五段-ワア行,終止形-一般,オコナウ,行う,行う,オコナウ,行う,オコナウ,和",
		"動詞,一般,*,*,五段-ワア行,終止形-一般,オコナウ,行う,行なう,オコナウ,行なう,オコナウ,和",
		"動詞,一般,*,*,五段-ワア行,終止形-一般,オコナウ,行う,行う,イウ,行う,オコナウ,和",
	}
	trie := []byte("12345678")
	ids := connections{rows: []uint16{0, 1, 0}, columns: []uint16{0, 1, 2}, width: 3, height: 2}
	var tokens, features bytes.Buffer
	for i, row := range rows {
		token := make([]byte, tokenSize)
		token[0], token[2] = byte(i), byte(i)
		token[6] = byte(i + 1)
		binary.LittleEndian.PutUint32(token[featureOffset:], uint32(features.Len()))
		tokens.Write(token)
		features.WriteString(row + "\x00")
	}
	h := header{Words: uint32(len(rows)), TrieSize: uint32(len(trie)), TokensSize: uint32(tokens.Len()), FeaturesSize: uint32(features.Len())}
	h.Magic = uint32(headerSize+len(trie)+tokens.Len()+features.Len()) ^ magic
	var source bytes.Buffer
	if err := binary.Write(&source, binary.LittleEndian, h); err != nil {
		t.Fatal(err)
	}
	source.Write(trie)
	source.Write(tokens.Bytes())
	source.Write(features.Bytes())

	out, err := shrinkDictionary(source.Bytes(), ids, column.Select)
	if err != nil {
		t.Fatal(err)
	}
	if binary.LittleEndian.Uint32(out)^magic != uint32(len(out)) {
		t.Error("the size in the header is wrong")
	}
	at := headerSize + len(trie)
	if !bytes.Equal(out[headerSize:at], trie) {
		t.Error("the trie changed")
	}
	kept := out[at+tokens.Len():]
	var got []string
	for i := range rows {
		token := out[at+i*tokenSize:][:tokenSize]
		if token[0] != byte(ids.rows[i]) || token[2] != byte(ids.columns[i]) || token[6] != byte(i+1) {
			t.Errorf("token %d changed", i)
		}
		row, _, _ := strings.Cut(string(kept[binary.LittleEndian.Uint32(token[featureOffset:]):]), "\x00")
		got = append(got, row)
	}
	shared := "動詞,一般,*,五段-ワア行,終止形-一般,行う,行う,オコナウ"
	want := []string{shared, "動詞,一般,*,五段-ワア行,終止形-一般,行う,行なう,オコナウ", shared}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q, want %q", got, want)
	}
	if n := strings.Count(string(kept), shared); n != 1 {
		t.Errorf("the shared row is stored %d times", n)
	}
	if _, err := shrinkDictionary(source.Bytes()[:source.Len()-1], ids, column.Select); err == nil {
		t.Error("a truncated dictionary is accepted")
	}
}

func TestShrinkMatrixKeepsEveryCost(t *testing.T) {
	const width, height = 4, 3
	costs := [height][width]int16{{1, 2, 1, -3}, {4, 5, 4, 6}, {1, 2, 1, -3}}
	var source bytes.Buffer
	for _, v := range []any{uint16(width), uint16(height), costs} {
		if err := binary.Write(&source, binary.LittleEndian, v); err != nil {
			t.Fatal(err)
		}
	}
	out, ids, err := shrinkMatrix(source.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if ids.rows[0] != 0 || ids.columns[0] != 0 {
		t.Error("the edge of a sentence is no longer 0")
	}
	if ids.width != 3 || ids.height != 2 || len(out) != 4+3*2*2 {
		t.Fatalf("got %d x %d in %d bytes, want 3 x 2", ids.width, ids.height, len(out))
	}
	for row := range height {
		for column := range width {
			at := 4 + 2*(int(ids.rows[row])*int(ids.width)+int(ids.columns[column]))
			if got := int16(binary.LittleEndian.Uint16(out[at:])); got != costs[row][column] {
				t.Errorf("row %d, column %d: got %d, want %d", row, column, got, costs[row][column])
			}
		}
	}
	if _, _, err := shrinkMatrix(source.Bytes()[:source.Len()-1]); err == nil {
		t.Error("a truncated matrix is accepted")
	}
}
