# 📌 katanuki

[![Release](https://img.shields.io/github/v/release/kiki-ki/katanuki)](https://github.com/kiki-ki/katanuki/releases)
[![CI](https://github.com/kiki-ki/katanuki/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/kiki-ki/katanuki/actions/workflows/ci.yml)
[![Coverage](https://raw.githubusercontent.com/kiki-ki/katanuki/badges/coverage.svg)](https://octocov.dev/kiki-ki/katanuki)

A linter that proofreads Japanese text.

> *言葉のメンテナンスは、板菓子を針でくり抜く縁日の「[型抜き](https://ja.wikipedia.org/wiki/カタヌキ)」のように、息を詰める作業である。*

日本語の文章を校正するリンター。

```sh
$ echo '調査を行えば、原因を特定することができます。' | katanuki fix -
調査すれば、原因を特定できます。
```

## 特徴

- **活用に合わせて直す**: 基本形で書いた 1 つの規則が、活用した形にも効く
- **安全な箇所だけを自動で直す**: 前後の語まで見て、迷う箇所は候補か、書き手への問いとして示す
- **文章だけを調べる**: Markdown のコードや URL、かぎ括弧の中には触れない
- **速い**: Kubernetes の日本語ページ 660 ファイルを、8 コアの Mac なら 1 秒以内に調べる
- **1 つのバイナリで動く**: 辞書を内蔵していて、ほかに入れるものはない

## ユースケース

- **用語をそろえる**: 「サインイン」と「ログイン」のような揺れを、文書全体でまとめて直す
- **くどい言い回しを減らす**: 「調査を実施する」を「調査する」にする。標準の規則だけで始められる
- **読みにくい文に気づく**: 長すぎる文、二重否定、「です・ます」と「だ・である」の混在を示す
- **曖昧な言葉に気づく**: 「早めに」と書いたら、「いつまでか」と問い返す
- **エージェントの文章をそろえる**: 書く前に規則を読ませ、書いた後に検査させる

誤字は、まだ調べない。

## インストール

```sh
brew install --cask kiki-ki/tap/katanuki
```

または `mise use -g github:kiki-ki/katanuki`。

## 使い方

```sh
katanuki check docs/                       # 規則から外れた箇所を示す
katanuki check --changed docs/             # git で変えた行だけを調べる
katanuki check --changed-since main docs/  # main から枝分かれしたあとに変えた行だけを調べる
katanuki fix docs/                         # 安全な箇所を直し、残りを示す
katanuki find '確認する' docs/             # 活用も含めて探す
```

標準入力やオプション、終了コードは `katanuki --help` で読める。

エージェントには `katanuki --skill` を実行させる。使い方と、そのプロジェクトで有効な規則が出る。

## 規則

デフォルトでは、分野を問わない[標準の規則](presets/standard.yaml)を使う。カスタマイズするときは、プロジェクトのルートに `katanuki.yaml` を置く。

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/kiki-ki/katanuki/main/katanuki.schema.json
version: 1
extends: standard

style:
  tone: polite # 「です・ます」にそろえる
  max-sentence-length: 80

rules:
  term-login: # 自動で直す
    match: サインインする
    replace: ログインする

  term-progress: # 候補を示す
    match: 進捗する
    replace: [はかどる, 順調に進む]

  vague-soon: # 書き手に問う
    match: 早めに
    ask: いつまでか

  verbose-jisshi: false # 標準の規則を外す
```

書ける項目は[スキーマ](katanuki.schema.json)にある。1 行目を書いておくと、エディタで補完と検査が効く。

## CI で使う

プルリクエストで変えた行の指摘だけを、その行に表示する。前からある指摘では失敗しない。

<!-- x-release-please-start-version -->

```yaml
on: pull_request

permissions:
  contents: read
  pull-requests: read

jobs:
  katanuki:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
        with:
          ref: ${{ github.event.pull_request.head.sha }}
      - uses: kiki-ki/katanuki@v0.3.0
        with:
          paths: docs/
```

<!-- x-release-please-end -->

規則は、手元と同じ `katanuki.yaml` で変えられる。CI での動きは、`with` の次の設定で変えられる。

| 設定 | デフォルト | 説明 |
|---|---|---|
| `paths` | `.` | 調べるファイルとディレクトリ。空白で区切る |
| `reporter` | `github-pr-annotations` | `github-pr-review` にすると、レビューのコメントを付ける。権限に `pull-requests: write` が要る |
| `filter-mode` | `added` | `nofilter` にすると、変えていない行の指摘も表示する |
| `fail-level` | `any` | `none` にすると、指摘があっても失敗させない |

`paths` 以外は、そのまま [reviewdog](https://github.com/reviewdog/reviewdog) に渡す。`github-pr-review` で使うときは、調べる場所を `paths` にまとめ、1 つのプルリクエストで 1 回だけ実行する。2 回実行すると、互いのコメントを消すことがある。

## 制約

- 意味は判断しない。文脈で意味が変わる言い換えは、`replace` に候補を複数書く
- 単語の区切りを誤ることがある。`fix` の後は差分を読む
- 「来る」のような不規則な動詞には、自動では直さない
- 内蔵の辞書は差し替えられない

## 利用技術

- [MeCab](https://taku910.github.io/mecab/): 文を単語に分け、品詞と活用形を調べる
- [go-mecab-wasm2go](https://github.com/mattn/go-mecab-wasm2go): MeCab を Go だけで動かす
- [IPA 辞書](https://pypi.org/project/ipadic/): MeCab が使う単語の辞書

## ライセンス

[MIT](LICENSE)。同梱する MeCab や IPA 辞書などのライセンス文は、配布物の `licenses/` にある。
