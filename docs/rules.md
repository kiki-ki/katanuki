# 規則の書き方

プロジェクトのルートの `katanuki.yaml` に記述。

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

全項目の説明は[スキーマ](../katanuki.schema.json)を参照。1 行目の指定により、エディタでの補完と検査が有効。

## 曖昧な言葉の検出

手順書や依頼文向けに、[曖昧な言葉の規則](../presets/vague.yaml)を用意。「早めに」に対して「いつまでか」を質問。

```yaml
extends: [standard, vague]
```

## 検査対象の除外

除外するファイルやフォルダーを `ignore` に指定。

```yaml
ignore: ["**/CHANGELOG.md", docs/generated]
```

## 制約

- 不規則な動詞「来る」などへの置き換えでは、活用形は自動修正の対象外。候補のみ提示
- 内蔵辞書の差し替えには非対応
