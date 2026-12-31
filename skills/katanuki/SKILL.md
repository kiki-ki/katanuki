---
name: katanuki
description: "日本語の文章を、katanuki の規則に従って校正する。「katanuki して」「校正して」と頼まれたときに使う。"
argument-hint: "[file|dir]..."
allowed-tools: Bash(katanuki --skill)
---

対象: $ARGUMENTS（空なら、会話に出た文書から文脈で選ぶ。選べなければユーザーに尋ねる）

!`katanuki --skill || echo '検査できない。導入方法をユーザーに伝える: https://github.com/kiki-ki/katanuki'`
