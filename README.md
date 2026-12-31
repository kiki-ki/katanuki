# 📌 katanuki

[![Release](https://img.shields.io/github/v/release/kiki-ki/katanuki)](https://github.com/kiki-ki/katanuki/releases)
[![CI](https://github.com/kiki-ki/katanuki/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/kiki-ki/katanuki/actions/workflows/ci.yml)
[![Coverage](https://raw.githubusercontent.com/kiki-ki/katanuki/badges/coverage.svg)](https://octocov.dev/kiki-ki/katanuki)

**日本語の文章を校正するリンター。**<br>
*A linter that proofreads Japanese text.*

冗長な表現、用語の揺れ、長すぎる文を検出する。確実な箇所は自動で修正し、判断が必要な箇所には候補や質問を提示する。

名前は、板菓子を針でくり抜く縁日の遊び「[型抜き](https://ja.wikipedia.org/wiki/カタヌキ)」に由来する。

```console
$ cat guide.md
調査を行えば、原因を特定することができます。
まず最初に、設定を確認して下さい。

$ katanuki fix guide.md
guide.md:2:1: suggest: "まず最初に" -> "まず" or "最初に" [duplicate-first]
fixed 3, 1 left
suggest: read the context and pick one; if none fits, leave it

$ cat guide.md
調査すれば、原因を特定できます。
まず最初に、設定を確認してください。
```

指摘は 4 種類あり、自動で修正するのは `fix` だけである。

| 指摘 | 対象 | 動作 |
|---|---|---|
| `fix` | 修正が一意に決まる箇所 | 自動修正 |
| `suggest` | 複数の言い換えがありうる箇所 | 候補の提示 |
| `ask` | 書き手にしか判断できない箇所 | 質問の提示 |
| `revise` | 長すぎる文、文体の混在 | 書き直しの提案 |

## 特徴

- **活用形に対応**: 基本形で書いた 1 つの規則で、活用形も検出
- **本文だけを検査**: Markdown のコード、URL、かぎ括弧の中は対象外
- **高速**: 日本語文書 660 ファイルを 2 秒以内に検査（8 コアの Mac）
- **単一バイナリ**: 辞書と標準の規則を内蔵

## インストール

macOS と Linux に対応する。

```sh
# Homebrew
brew install --cask kiki-ki/tap/katanuki

# mise
mise use -g github:kiki-ki/katanuki

# Go
go install github.com/kiki-ki/katanuki/cmd/katanuki@latest
```

バイナリは [Releases](https://github.com/kiki-ki/katanuki/releases) でも配布している。

## 使い方

```sh
katanuki check docs/            # 検査
katanuki check --changed docs/  # git の変更行だけを検査
katanuki fix docs/              # 自動修正
katanuki find '確認する' docs/  # 活用形を含む検索
```

すべてのオプションは `katanuki --help` で確認できる。

### Slack やメールの文面

macOS では、クリップボードの文章をそのまま修正できる。

```sh
pbpaste | katanuki fix - | pbcopy
```

### エージェント

エージェントには `katanuki --skill` を実行させる。使い方と、プロジェクトで有効な規則を出力する。

### GitHub Actions

プルリクエストの変更行に指摘を表示する。設定方法は [CI での利用](docs/ci.md)で説明する。

## 規則

既定では、公用文の指針に基づく[標準の規則](presets/standard.yaml)で検査する。独自の規則は、プロジェクトのルートに置く `katanuki.yaml` に記述する。

```yaml
version: 2
extends: standard

rules:
  term-login:
    match: サインインする
    replace: ログインする
```

詳細は[規則の書き方](docs/rules.md)で説明する。

## 制約

- 誤字は検出しない
- 単語の区切りを誤ることがあるため、`fix` の実行後は差分を確認する

## 利用技術

| 技術 | 用途 |
|---|---|
| [MeCab](https://taku910.github.io/mecab/) | 形態素解析 |
| [go-mecab-wasm2go](https://github.com/mattn/go-mecab-wasm2go) | Go だけでの MeCab の実行 |
| [UniDic](https://clrd.ninjal.ac.jp/unidic/) | 形態素解析用の辞書 |
| [mecab-dict-slim](https://github.com/kiki-ki/mecab-dict-slim) | UniDic の軽量化 |

## ライセンス

[MIT](LICENSE)。同梱するソフトウェアと辞書のライセンスは、配布物の `licenses/` に収録している。
