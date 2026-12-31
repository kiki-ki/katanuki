---
name: katanuki
description: "日本語の文章を、katanuki の規則に従って校正する。「katanuki して」「校正して」と頼まれたときに使う。"
argument-hint: "[file|dir]..."
allowed-tools: Bash(katanuki --skill)
---

`katanuki --skill` を実行し、出力された手順に従う。実行できなければ、[導入方法](https://github.com/kiki-ki/katanuki)をユーザーに案内する。

校正する対象の指定がなければ、会話に出た文書から文脈に沿って選ぶ。選べなければ、ユーザーに尋ねる。
