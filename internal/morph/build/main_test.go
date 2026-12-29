package main

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

func TestSlimKeepsEveryWord(t *testing.T) {
	rows := []string{
		"動詞,一般,*,*,五段-ワア行,終止形-一般,オコナウ,行う,行う,オコナウ,行う,オコナウ,和",
		"動詞,一般,*,*,五段-ワア行,終止形-一般,オコナウ,行う,行なう,オコナウ,行なう,オコナウ,和",
		"動詞,一般,*,*,五段-ワア行,終止形-一般,オコナウ,行う,行う,イウ,行う,イウ,和",
	}
	trie := []byte("12345678")
	var tokens, features bytes.Buffer
	for i, row := range rows {
		token := make([]byte, tokenSize)
		token[0] = byte(i + 1)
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

	out, err := slim(source.Bytes())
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
		if token[0] != byte(i+1) {
			t.Errorf("token %d changed", i)
		}
		row, _, _ := strings.Cut(string(kept[binary.LittleEndian.Uint32(token[featureOffset:]):]), "\x00")
		got = append(got, row)
	}
	shared := "動詞,一般,*,五段-ワア行,終止形-一般,行う,行う"
	want := []string{shared, "動詞,一般,*,五段-ワア行,終止形-一般,行う,行なう", shared}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got %q, want %q", got, want)
	}
	if n := strings.Count(string(kept), shared); n != 1 {
		t.Errorf("the shared row is stored %d times", n)
	}
	if _, err := slim(source.Bytes()[:source.Len()-1]); err == nil {
		t.Error("a truncated dictionary is accepted")
	}
}
