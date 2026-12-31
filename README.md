# 📌 katanuki

[![Release](https://img.shields.io/github/v/release/kiki-ki/katanuki)](https://github.com/kiki-ki/katanuki/releases)
[![CI](https://github.com/kiki-ki/katanuki/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/kiki-ki/katanuki/actions/workflows/ci.yml)
[![Coverage](https://raw.githubusercontent.com/kiki-ki/katanuki/badges/coverage.svg)](https://octocov.dev/kiki-ki/katanuki)

A linter that proofreads Japanese text.

> *言葉のメンテナンスは、板菓子を針でくり抜く縁日の「[型抜き](https://ja.wikipedia.org/wiki/カタヌキ)」のように、根気のいる作業である。*

日本語の文章を校正するリンター。迷わず直せる箇所は直し、迷う箇所は候補や質問で返す。

```console
$ cat guide.md
調査を行えば、原因を特定することができます。
まず最初に、設定を確認して下さい。
再起動が必要な場合もなくはないです。

$ katanuki fix guide.md
guide.md:2:1: suggest: "まず最初に" -> "まず" or "最初に" [duplicate-first]
guide.md:3:11: ask: "なくはない": 肯定の形で言えないか。意味が変わるなら、そのままでよい [double-negative]
fixed 3, 2 left
suggest: read the context and pick one; if none fits, leave it
ask: rewrite to answer the question; if the document does not say, ask the writer instead of guessing

$ cat guide.md
調査すれば、原因を特定できます。
まず最初に、設定を確認してください。
再起動が必要な場合もなくはないです。
```

## 特徴

- **活用に合わせて直す**: 規則は基本形で 1 つ書けばよい。「調査を行えば」も「調査を行った」も、同じ規則で直る
- **意味を変えない**: 前後の語まで見て、安全な箇所だけを自動で直す
- **文章だけを調べる**: Markdown のコードや URL、かぎ括弧の中には触れない
- **速い**: Kubernetes の日本語ページ 660 ファイルを、8 コアの Mac なら 2 秒以内に調べる
- **1 つのバイナリで動く**: 辞書を内蔵していて、ほかに入れるものはない

## インストール

macOS と Linux で使える。

```sh
# Homebrew
brew install --cask kiki-ki/tap/katanuki

# mise
mise use -g github:kiki-ki/katanuki

# Go
go install github.com/kiki-ki/katanuki/cmd/katanuki@latest
```

バイナリは [Releases](https://github.com/kiki-ki/katanuki/releases) からも入手できる。

## 使い方

```sh
katanuki check docs/            # 規則から外れた箇所を示す
katanuki check --changed docs/  # git で変えた行だけを調べる
katanuki fix docs/              # 安全な箇所を直し、残りを示す
katanuki find '確認する' docs/  # 活用した形も含めて探す
```

Slack やメールの文面は、コピーしてから次を実行すると、直した文を貼り付けられる（macOS の場合）。

```sh
pbpaste | katanuki fix - | pbcopy
```

ほかのオプションと終了コードは `katanuki --help` で読める。

## 規則を足す

設定がなくても、分野を問わない[標準の規則](presets/standard.yaml)で調べる。用語をそろえるときなどは、プロジェクトのルートに `katanuki.yaml` を置く。

```yaml
version: 2
extends: standard

rules:
  term-login:
    match: サインインする
    replace: ログインする
```

候補の出し方、文体のそろえ方、調べないファイルの指定は、[規則の書き方](docs/rules.md)にある。

## エージェントと CI で使う

- **エージェント**: `katanuki --skill` を実行させる。使い方と、そのプロジェクトで有効な規則が出る
- **GitHub Actions**: プルリクエストで変えた行に、指摘を表示する。設定は [CI で使う](docs/ci.md)にある

## できないこと

- 誤字は調べない
- 意味は判断しない。文脈で意味が変わる言い換えは、候補を示すだけにする
- 単語の区切りを誤ることがある。`fix` の後は差分を読む

## 利用技術

- [MeCab](https://taku910.github.io/mecab/): 文を単語に分け、品詞と活用形を調べる
- [go-mecab-wasm2go](https://github.com/mattn/go-mecab-wasm2go): MeCab を Go だけで動かす
- [UniDic](https://clrd.ninjal.ac.jp/unidic/): MeCab が使う単語の辞書。[mecab-dict-slim](https://github.com/kiki-ki/mecab-dict-slim) で小さくしたものを内蔵する

## ライセンス

[MIT](LICENSE)。同梱する MeCab や UniDic などのライセンス文は、配布物の `licenses/` にある。
