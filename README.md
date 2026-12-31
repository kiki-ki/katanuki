<div align="center">

### <img src="assets/icon.svg" width="150" alt=""><br>katanuki

**日本語の文章を校正するリンター**<br>
A linter that proofreads Japanese text.

[![Release](https://img.shields.io/github/v/release/kiki-ki/katanuki)](https://github.com/kiki-ki/katanuki/releases)
[![CI](https://github.com/kiki-ki/katanuki/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/kiki-ki/katanuki/actions/workflows/ci.yml)
[![Coverage](https://raw.githubusercontent.com/kiki-ki/katanuki/badges/coverage.svg)](https://octocov.dev/kiki-ki/katanuki)

</div>

冗長な表現、用語の揺れ、長すぎる文を検出する。確実な箇所は自動で修正し、判断が必要な箇所では候補や質問を示す。

```console
$ cat guide.md
調査を行えば、原因を特定することができます。
まず最初に、設定を確認して下さい。

$ katanuki fix guide.md
guide.md:1:1: fixed: "調査を行え" -> "調査すれ" [verbose-okonau]
guide.md:1:11: fixed: "特定することができ" -> "特定でき" [verbose-dekiru]
guide.md:2:14: fixed: "下さい" -> "ください" [kana-kudasaru]
guide.md:2:1: suggest: "まず最初に" -> "まず" or "最初に" [duplicate-first]
summary: fixed=3 suggest=1

$ cat guide.md
調査すれば、原因を特定できます。
まず最初に、設定を確認してください。
```

| 指摘 | 対象 | 動作 |
|---|---|---|
| `fix` | 修正が一意に決まる箇所 | 自動で修正する |
| `suggest` | 複数の言い換えがありうる箇所 | 候補を示す |
| `revise` | 長すぎる文、文体の混在 | 書き直しを促す |
| `ask` | 書き手にしか判断できない箇所 | 質問する |

## 特徴

- **活用形に対応**: 基本形で書いた規則が、活用形にも一致する
- **本文だけを検査**: Markdown のコードや URL、かぎ括弧の中は対象にしない
- **高速**: 日本語文書 660 ファイルを 2 秒以内に検査する（8 コアの Mac）
- **パイプラインに対応**: 標準入力の文章を検査し、修正結果を標準出力に返す
- **単一バイナリ**: 辞書と標準の規則を内蔵する

## インストール

macOS と Linux に対応する。

```sh
# Homebrew
brew install --cask kiki-ki/tap/katanuki

# mise
mise use -g github:kiki-ki/katanuki

# Nix
nix profile install github:kiki-ki/nur#katanuki

# Go
go install github.com/kiki-ki/katanuki/cmd/katanuki@latest
```

バイナリは [Releases](https://github.com/kiki-ki/katanuki/releases) でも配布している。

### エージェントのスキル

`katanuki` コマンドの導入後に追加する。「校正して」と頼むと、エージェントが katanuki で文章を校正する。

```sh
npx skills add kiki-ki/katanuki -g
```

## 使い方

```sh
# 文書を検査する
katanuki check docs/

# git の差分だけを検査する
katanuki check --changed docs/

# 確実な箇所を修正する
katanuki fix docs/

# 活用形を含めて検索する
katanuki find '確認する' docs/

# クリップボードの文章を修正する（macOS）
pbpaste | katanuki fix - | pbcopy

# エージェント向けの手順と、有効な規則を出力する
katanuki --skill
```

すべてのオプションは `katanuki --help` で確認できる。

## 規則

既定では、公用文の指針に基づく標準の規則で検査する。独自の規則は、プロジェクトのルートに置く `katanuki.yaml` に記述する。

```yaml
version: 2
extends: standard

rules:
  term-login:
    match: サインインする
    replace: ログインする
```

## ドキュメント

| 文書 | 内容 |
|---|---|
| [規則の書き方](docs/rules.md) | `katanuki.yaml` の設定例と制約 |
| [標準の規則](presets/standard.yaml) | 既定で有効な規則の一覧 |
| [CI での利用](docs/ci.md) | [GitHub Actions](https://github.com/marketplace/actions/katanuki-proofread-japanese) による自動検査 |

## 制約

誤字は検出しない。

## 利用技術

| 技術 | 役割 |
|---|---|
| [MeCab](https://taku910.github.io/mecab/) | 文を単語に分け、品詞と活用形を調べる |
| [go-mecab-wasm2go](https://github.com/mattn/go-mecab-wasm2go) | MeCab を Go に組み込む |
| [UniDic](https://clrd.ninjal.ac.jp/unidic/) | MeCab が参照する辞書 |
| [mecab-dict-slim](https://github.com/kiki-ki/mecab-dict-slim) | UniDic を軽量化する |

## ライセンス

[MIT](LICENSE)。同梱するソフトウェアと辞書のライセンスは、配布物の `licenses/` に収録している。

## 由来

名前は、板菓子を針でくり抜く縁日の遊び「[型抜き](https://ja.wikipedia.org/wiki/カタヌキ)」に由来する。
