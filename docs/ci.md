# CI での利用

GitHub Actions で、プルリクエストの変更行だけを検査し、該当行に指摘を表示する。既存の指摘では失敗しない。

`pull_request` で動くジョブの、`actions/checkout` の後に追加する。`actions/checkout` には `ref` を指定しない。

```yaml
- uses: kiki-ki/katanuki@vX.Y.Z
  with:
    paths: docs/
```

文書全体の検査には `scope: all` を指定する。この指定は、`push` で動くジョブでも利用できる。

規則は、ローカルと共通の [`katanuki.yaml`](rules.md) で設定する。
