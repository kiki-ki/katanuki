# 規則の書き方

設定例を示す。すべての項目は[スキーマ](../katanuki.schema.json)で定義している。

```yaml
# エディターで補完と検査を有効にする
# yaml-language-server: $schema=https://raw.githubusercontent.com/kiki-ki/katanuki/main/katanuki.schema.json
version: 2
extends: [standard, vague] # 標準の規則に、曖昧な言葉の規則を加える
ignore: ["**/CHANGELOG.md", docs/generated] # 検査から除外する

style:
  tone: polite # 「です・ます」に統一する
  max-sentence-length: 100
  spelling: auto # 「ユーザ」と「ユーザー」のような表記揺れを、多いほうに統一する

rules:
  term-server: # 自動で修正する
    match: サーバ
    replace: サーバー

  term-progress: # 候補を示す
    match: 進捗する
    suggest: [はかどる, 順調に進む]

  vague-tekigi: # 書き手に質問する
    match: 適宜
    ask: どんなときか

  verbose-jisshi: false # 継承した規則を無効にする
```

## 制約

- 「来る」などの不規則な動詞に置き換える規則では、活用形を自動で修正せず、候補を示す
- 内蔵の辞書は変更できない
