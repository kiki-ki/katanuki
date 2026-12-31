# CI で使う

プルリクエストで変更した行だけを検査し、指摘をその行に表示する。既存の指摘では失敗しない。

GitHub Actions の、`pull_request` で動くジョブに追加する。位置は `actions/checkout` の後とする。`actions/checkout` には `ref` を指定しない。

```yaml
- uses: kiki-ki/katanuki@vX.Y.Z
  with:
    paths: docs/
```

文書全体を検査するには、`scope: all` を指定する。`push` で動くジョブでも利用できる。

規則は、ローカルと共通の [`katanuki.yaml`](rules.md) で設定する。
