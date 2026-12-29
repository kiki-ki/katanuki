# 📌 katanuki

A linter for Japanese wording that fixes conjugated forms too.

> *言葉のメンテナンスは、板菓子を針でくり抜く縁日の「[型抜き](https://ja.wikipedia.org/wiki/カタヌキ)」のように、息を詰める作業である。*

日本語の言葉づかいをそろえるリンター。活用に合わせて自動で直す。

```sh
$ katanuki check -e '確認する: 確かめる' docs/
docs/a.md:1:4: fix: 「確認すれ」→「確かめれ」
docs/a.md:3:4: fix: 「確認できる」→「確かめられる」
docs/a.md:5:5: suggest: 「確認する」→「確かめる」。前の語とひとまとまりの可能性がある
fix: katanuki fix で直る
suggest: 前後を読んで候補から選ぶ。どれも合わなければ直さない
```

## 特徴

- **活用に合わせて直す**: 規則は「確認する: 確かめる」の 1 つで済む。「確認すれば」は「確かめれば」に、「確認できる」は「確かめられる」になる
- **安全な箇所だけを自動で直す**: 前後の語まで見て、迷う箇所は候補か、書き手への問いとして示す
- **文章だけを調べる**: Markdown のコードや URL、かぎ括弧の中には触れない
- **1 つのバイナリで動く**: 辞書を内蔵していて、ほかに入れるものはない

## ユースケース

- **用語をそろえる**: 「サインイン」と「ログイン」のような揺れを、文書全体でまとめて直す
- **くどい言い回しを減らす**: 「調査を実施する」を「調査する」にする。標準の規則だけで始められる
- **曖昧な言葉に気づく**: 「早めに」と書いたら、「いつまでか」と問い返す
- **エージェントの文章をそろえる**: 書く前に規則を読ませ、書いた後に検査させる

誤字、文の長さ、敬体と常体の混在は調べない。

## インストール

```sh
brew install --cask kiki-ki/tap/katanuki
```

または `mise use -g github:kiki-ki/katanuki`。

## 使い方

```sh
katanuki check docs/               # 規則から外れた箇所を示す
katanuki check --changed docs/     # git で変えた行だけを調べる
katanuki fix docs/                 # 安全な箇所を直し、残りを示す
katanuki find '確認する' docs/     # 活用も含めて探す
```

標準入力やオプション、終了コードは `katanuki --help` で読める。

エージェントには `katanuki --skill` を実行させる。使い方と、そのプロジェクトで有効な規則が出る。

## 規則

何も置かなければ、分野を問わない文型だけの [標準の規則](presets/standard.yaml) を使う。足したり変えたりするときは、プロジェクトのルートに `katanuki.yaml` を置く。

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/kiki-ki/katanuki/main/katanuki.schema.json
version: 1
extends: standard # 同じ形式のファイルへの相対パスも書ける

rules:
  term-login: # 規則の ID。extends した規則と同じ ID なら上書きする
    match: サインインする
    replace: ログインする
    except: シングルサインインする # この語の中では使わない
    examples: # katanuki test で確かめる
      - {from: サインインした, to: ログインした}

  term-progress:
    match: 進捗する
    replace: [はかどる, 順調に進む] # 候補を示すだけで、自動では直さない

  vague-soon:
    match: 早めに
    ask: いつまでか # 書き手に聞く

  verbose-jikkou:
    match: <action>を実行する # 「調査」など、「する」が付く名詞に合う
    replace: <action>する

  verbose-jisshi: false # extends した規則を外す
```

`<action>` は、合った語がそのまま入る変数。ほかに `<noun>`（名詞）と `<number>`（数）がある。`match`、`except`、`extends` もリストで書ける。1 行目を書いておくと、VS Code などのエディタで補完と検査が効く。

## 制約

- 意味は判断しない。文脈で意味が変わる言い換えは、`replace` に候補を複数書く
- 単語の区切りを誤ることがある。`fix` の後は差分を読む
- 「来る」のような不規則な動詞には、自動では直さない
- 内蔵の辞書は差し替えられない

## 使っている技術

- [MeCab](https://taku910.github.io/mecab/): 文を単語に分け、品詞と活用形を調べる
- [go-mecab-wasm2go](https://github.com/mattn/go-mecab-wasm2go): MeCab を Go のコードに変換したもの。cgo なしで動く
- [IPA 辞書](https://pypi.org/project/ipadic/): MeCab が使う単語の辞書

## 開発

Go が必要。`make help` でコマンドの一覧が出る。

リリースするときは、`main` への変更から自動で作られるリリース PR をマージする。

## ライセンス

[MIT](LICENSE)。バイナリに入る MeCab や IPA 辞書などのライセンス文は、配布するアーカイブの `licenses/` にある。自分でビルドして配るときは、`make licenses` で集めて添える。
