# CI で使う

GitHub Actions で、プルリクエストで変更した行だけを検査し、その行に指摘を表示する。既存の指摘では失敗しない。

`pull_request` で動くジョブの、`actions/checkout` の後に追加する。`actions/checkout` には `ref` を指定しない。

```yaml
- uses: kiki-ki/katanuki@vX.Y.Z
  with:
    paths: docs/
```

文書全体を検査するには、`scope: all` を指定する。この指定は、`push` で動くジョブでも利用できる。

規則は、ローカルと共通の [`katanuki.yaml`](rules.md) で設定する。
