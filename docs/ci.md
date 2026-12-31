# CI で使う

GitHub Actions で、プルリクエストで変えた行だけを調べ、指摘をその行に表示する。前からある指摘では失敗しない。

`pull_request` で動くジョブの、`actions/checkout` の後に足す。`actions/checkout` には `ref` を指定しない。

```yaml
- uses: kiki-ki/katanuki@vX.Y.Z
  with:
    paths: docs/
```

文書全体を調べるには、`scope: all` を足す。この指定は、`push` で動くジョブでも使える。

規則は、手元と同じ [`katanuki.yaml`](rules.md) で変えられる。
