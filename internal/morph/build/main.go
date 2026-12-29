// Command build turns the UniDic of unidic-lite into the dictionary that katanuki embeds.
// It keeps every word and every cost. It drops the columns that katanuki does not read,
// and stores equal rows and columns of the connection matrix once.
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/kiki-ki/katanuki/internal/morph/column"
)

// The layout of a compiled MeCab dictionary: a header, the trie, the tokens, and the features.
const (
	magic         = 0xef718f77
	headerSize    = 72
	tokenSize     = 16
	featureOffset = 8
)

type header struct {
	Magic, Version, Type, Words, Left, Right uint32
	TrieSize, TokensSize, FeaturesSize       uint32
	Reserved                                 uint32
	Charset                                  [32]byte
}

func main() {
	log.SetFlags(0)
	if len(os.Args) != 3 {
		log.Fatal("usage: build SOURCE_DIR TARGET_DIR")
	}
	if err := build(os.Args[1], os.Args[2]); err != nil {
		log.Fatal(err)
	}
}

func build(source, target string) error {
	for _, name := range []string{"char.bin", "COPYING", "BSD"} {
		b, err := os.ReadFile(filepath.Join(source, name))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(target, name), b, 0o644); err != nil {
			return err
		}
	}
	config := "cost-factor = 700\nbos-feature = BOS/EOS\n"
	if err := os.WriteFile(filepath.Join(target, "dicrc"), []byte(config), 0o644); err != nil {
		return err
	}
	var ids connections
	for _, f := range []struct {
		name   string
		shrink func([]byte) ([]byte, error)
	}{
		{"matrix.bin", func(b []byte) (out []byte, err error) {
			out, ids, err = shrinkMatrix(b)
			return out, err
		}},
		{"unk.dic", func(b []byte) ([]byte, error) { return shrinkDictionary(b, ids, keepFeature) }},
		{"sys.dic", func(b []byte) ([]byte, error) { return shrinkDictionary(b, ids, column.Select) }},
	} {
		b, err := os.ReadFile(filepath.Join(source, f.name))
		if err != nil {
			return err
		}
		if b, err = f.shrink(b); err != nil {
			return fmt.Errorf("%s: %w", f.name, err)
		}
		if err := os.WriteFile(filepath.Join(target, f.name), b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func keepFeature(feature string) (string, bool) { return feature, true }

func shrinkDictionary(b []byte, ids connections, choose func(string) (string, bool)) ([]byte, error) {
	var h header
	if err := binary.Read(bytes.NewReader(b), binary.LittleEndian, &h); err != nil {
		return nil, err
	}
	tokensAt := headerSize + int(h.TrieSize)
	featuresAt := tokensAt + int(h.TokensSize)
	if h.Magic^magic != uint32(len(b)) || featuresAt+int(h.FeaturesSize) != len(b) {
		return nil, errors.New("not a MeCab dictionary")
	}
	tokens, features := bytes.Clone(b[tokensAt:featuresAt]), b[featuresAt:]
	var kept bytes.Buffer
	offsets := map[string]uint32{}
	for at := 0; at < len(tokens); at += tokenSize {
		token := tokens[at : at+tokenSize]
		// The side of a word that faces the word before it picks the row, and the other side picks the column.
		for side, renumbered := range [][]uint16{ids.rows, ids.columns} {
			id := token[2*side:]
			old := int(binary.LittleEndian.Uint16(id))
			if old >= len(renumbered) {
				return nil, errors.New("a word is not in the matrix")
			}
			binary.LittleEndian.PutUint16(id, renumbered[old])
		}
		feature, _, ok := bytes.Cut(features[binary.LittleEndian.Uint32(token[featureOffset:]):], []byte{0})
		if !ok {
			return nil, errors.New("a feature does not end")
		}
		row, ok := choose(string(feature))
		if !ok {
			return nil, fmt.Errorf("too few columns: %s", feature)
		}
		offset, seen := offsets[row]
		if !seen {
			offset = uint32(kept.Len())
			offsets[row] = offset
			kept.WriteString(row)
			kept.WriteByte(0)
		}
		binary.LittleEndian.PutUint32(token[featureOffset:], offset)
	}
	for kept.Len()%4 != 0 {
		kept.WriteByte(0)
	}
	h.Left, h.Right = ids.width, ids.height
	h.FeaturesSize = uint32(kept.Len())
	h.Magic = uint32(featuresAt+kept.Len()) ^ magic
	var out bytes.Buffer
	if err := binary.Write(&out, binary.LittleEndian, h); err != nil {
		return nil, err
	}
	out.Write(b[headerSize:tokensAt])
	out.Write(tokens)
	out.Write(kept.Bytes())
	return out.Bytes(), nil
}
