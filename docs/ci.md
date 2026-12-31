# CI での利用

GitHub Actions でプルリクエストを検査し、指摘を該当行に表示する。指摘があれば、ジョブは失敗する。

```yaml
on: pull_request

jobs:
  katanuki:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@vX.Y.Z
      - uses: kiki-ki/katanuki@vX.Y.Z
        with:
          paths: docs/
```

検査には、ローカルと同じ [`katanuki.yaml`](rules.md) を使用する。

## 入力

| 名前 | 既定値 | 内容 |
|---|---|---|
| `paths` | `.` | 検査するファイルとフォルダー。空白で区切る |
| `scope` | `changed` | 検査する範囲。`changed` は変更した行、`all` は全文 |

## 制約

- Linux と macOS のランナーで動作する
- `scope: changed` では、`actions/checkout` に `ref` を指定できない
- `pull_request` 以外のイベントでは、`scope: all` を指定する
