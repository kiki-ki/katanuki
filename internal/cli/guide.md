# katanuki

日本語の文章を、下の「有効な規則」にそろえる。

1. 規則に沿って書く
2. `katanuki check --changed <ファイル>` を実行する。`--changed` は、git で前のコミットから変えた行だけを調べる。ファイルにしない文は `katanuki check -` に渡す
3. 出力の最後に出る直し方に従い、もう一度 `check` する。直さなかった指摘は、理由をユーザーに伝える

ユーザーが言葉づかいの決まりを示したら、プロジェクトの `katanuki.yaml` に次の形で足し、`katanuki test` を通す。

```yaml
# yaml-language-server: $schema=https://raw.githubusercontent.com/kiki-ki/katanuki/main/katanuki.schema.json
version: 1
extends: standard

style: # 文書全体の書き方。どれも false で外せる
  tone: plain # polite（です・ます）か、auto（文書の中で多いほう）も書ける
  max-sentence-length: 80

rules: # 言い回し
  term-login: # 規則の ID。標準の規則と同じ ID なら上書きする
    match: サインインする
    replace: ログインする # リストにすると、候補を示すだけで自動では直さない
    except: シングルサインインする
    examples:
      - {from: サインインした, to: ログインした}

  vague-soon:
    match: 早めに
    ask: いつまでか # 書き手に聞く

  verbose-jikkou:
    match: <action>を実行する # 変数は <action>（「する」が付く名詞）、<noun>、<number>
    replace: <action>する

  verbose-jisshi: false # 標準の規則を外す
```
