# CI で使う

プルリクエストで変えた行の指摘だけを、その行に表示する。前からある指摘では失敗しない。

`pull_request` で動く GitHub Actions のジョブで、`actions/checkout` のあとに足す。`actions/checkout` に `ref` は指定しない。

```yaml
- uses: kiki-ki/katanuki@vX.Y.Z
  with:
    paths: docs/
```

変えた行だけでなく、文書全体を調べるときは `scope: all` を足す。`push` で動くジョブでも使える。

規則は、手元と同じ [`katanuki.yaml`](rules.md) で変えられる。
