# 📌 katanuki

[![Release](https://img.shields.io/github/v/release/kiki-ki/katanuki)](https://github.com/kiki-ki/katanuki/releases)
[![CI](https://github.com/kiki-ki/katanuki/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/kiki-ki/katanuki/actions/workflows/ci.yml)
[![Coverage](https://raw.githubusercontent.com/kiki-ki/katanuki/badges/coverage.svg)](https://octocov.dev/kiki-ki/katanuki)

**日本語の文章を校正するリンター。**

冗長な表現、用語の揺れ、長すぎる文を検出。確実な箇所は自動修正、判断が必要な箇所は候補や質問を提示。

*A linter that proofreads Japanese text.*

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

指摘は 4 種類。自動修正の対象は `fix` のみ。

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
- **単一バイナリ**: 辞書と標準の規則を内蔵。追加の導入は不要

## インストール

対応 OS は macOS と Linux。

```sh
# Homebrew
brew install --cask kiki-ki/tap/katanuki

# mise
mise use -g github:kiki-ki/katanuki

# Go
go install github.com/kiki-ki/katanuki/cmd/katanuki@latest
```

バイナリは [Releases](https://github.com/kiki-ki/katanuki/releases) で配布。

## 使い方

```sh
katanuki check docs/            # 検査
katanuki check --changed docs/  # git の変更行だけを検査
katanuki fix docs/              # 自動修正
katanuki find '確認する' docs/  # 活用形を含む検索
```

オプションの一覧は `katanuki --help` を参照。

### Slack やメールの文面

クリップボードの文章を修正し、結果をコピー（macOS）。

```sh
pbpaste | katanuki fix - | pbcopy
```

### エージェント

エージェント向けの案内を `katanuki --skill` で出力。内容は、使い方とプロジェクトで有効な規則。

### GitHub Actions

プルリクエストの変更行に指摘を表示。設定は [CI での利用](docs/ci.md)を参照。

## 規則

既定は、公用文の指針に基づく[標準の規則](presets/standard.yaml)。独自の規則は、プロジェクトのルートの `katanuki.yaml` に記述。

```yaml
version: 2
extends: standard

rules:
  term-login:
    match: サインインする
    replace: ログインする
```

詳細は[規則の書き方](docs/rules.md)を参照。

## 制約

- 誤字の検出には非対応
- 単語の区切りを誤る可能性あり。`fix` の実行後は差分の確認を推奨

## 利用技術

- [MeCab](https://taku910.github.io/mecab/): 形態素解析。[go-mecab-wasm2go](https://github.com/mattn/go-mecab-wasm2go) により Go だけで動作
- [UniDic](https://clrd.ninjal.ac.jp/unidic/): 解析用の辞書。[mecab-dict-slim](https://github.com/kiki-ki/mecab-dict-slim) で軽量化して内蔵

## 名前の由来

板菓子を針でくり抜く縁日の遊び「[型抜き](https://ja.wikipedia.org/wiki/カタヌキ)」。

## ライセンス

[MIT](LICENSE)。同梱するソフトウェアと辞書のライセンスは、配布物の `licenses/` に収録。
