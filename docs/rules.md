# 規則の書き方

規則は、プロジェクトのルートに置く `katanuki.yaml` に書く。

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/kiki-ki/katanuki/main/katanuki.schema.json
version: 2
extends: standard

style:
  tone: polite # 「です・ます」にそろえる
  max-sentence-length: 80
  spelling: auto # 「ユーザ」と「ユーザー」のような混在を、多いほうにそろえる

rules:
  term-login: # 自動で直す
    match: サインインする
    replace: ログインする

  term-progress: # 候補を示す
    match: 進捗する
    suggest: [はかどる, 順調に進む]

  vague-tekigi: # 書き手に質問する
    match: 適宜
    ask: どんなときか

  verbose-jisshi: false # 標準の規則を無効にする
```

すべての項目は[スキーマ](../katanuki.schema.json)にある。1 行目を書いておくと、エディタで補完と検査が効く。

## 曖昧な言葉に気づく

手順書や依頼文には、[曖昧な言葉の規則](../presets/vague.yaml)を加える。「早めに」と書くと、いつまでかを尋ねる。

```yaml
extends: [standard, vague]
```

## ファイルを除外する

調べないファイルやフォルダーを `ignore` に書く。

```yaml
ignore: ["**/CHANGELOG.md", docs/generated]
```

## 制約

- 置き換え先が「来る」のような不規則な動詞だと、活用した箇所は自動で直さず、候補を示す
- 内蔵の辞書は差し替えられない
