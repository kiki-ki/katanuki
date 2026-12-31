---
name: katanuki
description: "日本語の文章を、katanuki の規則に従って校正する。「katanuki して」「校正して」と頼まれたときに使う。"
argument-hint: "[file|dir]..."
allowed-tools: Bash(katanuki --skill)
---

対象: $ARGUMENTS

対象の指定がなければ、会話に出た文書から文脈に沿って選ぶ。選べなければ、ユーザーに尋ねる。

!`katanuki --skill || echo 'katanuki を実行できない。未導入なら、導入方法をユーザーに案内する: https://github.com/kiki-ki/katanuki'`
