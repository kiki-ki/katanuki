// Command build turns the UniDic of unidic-lite into the dictionary that katanuki embeds.
// It keeps every word, and drops the columns that katanuki does not read.
package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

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
	for _, name := range []string{"char.bin", "matrix.bin", "unk.dic", "COPYING", "BSD"} {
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
	b, err := os.ReadFile(filepath.Join(source, "sys.dic"))
	if err != nil {
		return err
	}
	if b, err = slim(b); err != nil {
		return fmt.Errorf("sys.dic: %w", err)
	}
	return os.WriteFile(filepath.Join(target, "sys.dic"), b, 0o644)
}

func slim(b []byte) ([]byte, error) {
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
	for i := featureOffset; i < len(tokens); i += tokenSize {
		feature, _, ok := bytes.Cut(features[binary.LittleEndian.Uint32(tokens[i:]):], []byte{0})
		if !ok {
			return nil, errors.New("a feature does not end")
		}
		all := strings.Split(string(feature), ",")
		if len(all) <= column.Last {
			return nil, fmt.Errorf("too few columns: %s", feature)
		}
		row := strings.Join(column.Select(all), ",")
		offset, seen := offsets[row]
		if !seen {
			offset = uint32(kept.Len())
			offsets[row] = offset
			kept.WriteString(row)
			kept.WriteByte(0)
		}
		binary.LittleEndian.PutUint32(tokens[i:], offset)
	}
	for kept.Len()%4 != 0 {
		kept.WriteByte(0)
	}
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
