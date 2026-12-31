---
name: katanuki
description: "日本語の言葉づかいを、決めた規則にそろえる。「katanuki して」「校正して」と頼まれたときに使う。"
argument-hint: "[ファイルかフォルダー]"
allowed-tools: Bash(katanuki --skill), Bash(katanuki check *)
---

# katanuki

`katanuki --skill` を実行し、出力された手引きに従う。

対象は、引数のファイルかフォルダーにする。引数がなければこの会話で書いた文章にし、それもなければユーザーに聞く。

コマンドがなければ、検査できないことと[導入方法](https://github.com/kiki-ki/katanuki#インストール)をユーザーに伝える。
