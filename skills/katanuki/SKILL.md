---
name: katanuki
description: "日本語の言葉づかいを、決めた規則にそろえる。「katanuki して」「校正して」と頼まれたときに使う。"
argument-hint: "[file|dir]..."
allowed-tools: Bash(katanuki --skill)
---

対象: $ARGUMENTS（空なら、この会話で書いた文章）

!`katanuki --skill || echo '検査できない。導入方法をユーザーに伝える: https://github.com/kiki-ki/katanuki#インストール'`
