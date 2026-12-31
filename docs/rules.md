# 規則の書き方

規則は、プロジェクトのルートに置く `katanuki.yaml` に記述する。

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

すべての項目は[スキーマ](../katanuki.schema.json)で定義している。1 行目を指定すると、エディタで補完と検査が有効になる。

## 曖昧な言葉を検出する

手順書や依頼文には、[曖昧な言葉の規則](../presets/vague.yaml)を追加できる。たとえば「早めに」には、「いつまでか」と質問する。

```yaml
extends: [standard, vague]
```

## ファイルを検査から除外する

除外するファイルやフォルダーを `ignore` に指定する。

```yaml
ignore: ["**/CHANGELOG.md", docs/generated]
```

## 制約

- 「来る」などの不規則な動詞に置き換える規則では、活用形を自動で修正せず、候補を示す
- 内蔵の辞書は変更できない
