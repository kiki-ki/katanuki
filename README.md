# 📌 katanuki

[![Release](https://img.shields.io/github/v/release/kiki-ki/katanuki)](https://github.com/kiki-ki/katanuki/releases)
[![CI](https://github.com/kiki-ki/katanuki/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/kiki-ki/katanuki/actions/workflows/ci.yml)
[![Coverage](https://raw.githubusercontent.com/kiki-ki/katanuki/badges/coverage.svg)](https://octocov.dev/kiki-ki/katanuki)

**日本語の文章を、決めた型に整えるリンター。**

くどい言い回しや用語の揺れを見つけ、確実な箇所は直し、迷う箇所は書き手に委ねる。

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

見つけた箇所への応え方は、直し方がどこまで決まるかで変わる。自動で直すのは `fix` だけ。

| 応え方 | 直し方 | 例 |
|---|---|---|
| `fix` | 1 つに決まる | 「調査を行えば」を「調査すれば」に直す |
| `suggest` | 候補から選べる | 「まず最初に」に、「まず」と「最初に」を示す |
| `ask` | 書き手にしか分からない | 「なくはない」に、肯定の形で言えないかを尋ねる |
| `revise` | 文ごと書き直す | 長すぎる文や、混在した文体を知らせる |

## 特徴

- **活用に対応**: 規則を基本形で 1 つ書けば、活用した形もすべて見つける
- **文章だけが対象**: Markdown のコードや URL、かぎ括弧の中には触れない
- **速い**: 660 ファイルの日本語文書を、8 コアの Mac なら 2 秒以内に調べる
- **すぐ使える**: 辞書も標準の規則も、1 つのバイナリに入っている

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

バイナリは [Releases](https://github.com/kiki-ki/katanuki/releases) にもある。

## 使い方

```sh
katanuki check docs/            # 調べる
katanuki check --changed docs/  # git で変えた行だけを調べる
katanuki fix docs/              # 直す
katanuki find '確認する' docs/  # 活用した形も含めて探す
```

Slack やメールの文面は、コピーして次を実行すれば、直した文を貼り付けられる（macOS）。

```sh
pbpaste | katanuki fix - | pbcopy
```

すべてのオプションは `katanuki --help` にある。

## 規則

はじめから、公用文の指針をもとにした[標準の規則](presets/standard.yaml)で調べる。規則を足すには、プロジェクトのルートに `katanuki.yaml` を置く。

```yaml
version: 2
extends: standard

rules:
  term-login:
    match: サインインする
    replace: ログインする
```

詳しくは[規則の書き方](docs/rules.md)にある。

## エージェントと CI

- **エージェント**: `katanuki --skill` を実行させる。使い方と、そのプロジェクトで有効な規則が分かる
- **GitHub Actions**: プルリクエストで変えた行に、指摘を表示する。設定は [CI で使う](docs/ci.md)にある

## 制約

- 誤字は調べない
- 単語の区切りを誤ることがあるので、`fix` の後は差分を確かめる

## 利用技術

- [MeCab](https://taku910.github.io/mecab/): 文を単語に分ける。[go-mecab-wasm2go](https://github.com/mattn/go-mecab-wasm2go) で、Go から動かす
- [UniDic](https://clrd.ninjal.ac.jp/unidic/): 単語の辞書。[mecab-dict-slim](https://github.com/kiki-ki/mecab-dict-slim) で小さくして内蔵する

## 名前の由来

板菓子を針でくり抜く縁日の遊び、「[型抜き](https://ja.wikipedia.org/wiki/カタヌキ)」から。

## ライセンス

[MIT](LICENSE)。同梱するソフトウェアと辞書のライセンスは、配布物の `licenses/` にある。
