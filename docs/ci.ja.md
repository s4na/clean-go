# プルリクエストで設計を検査する

[English](ci.md)

## GitHub Actions で使う

対象モジュールがリポジトリ直下にある場合の例です。既に Go と golangci-lint を用意するジョブがあれば、最後の2ステップを追加できます。

検査の結果がリリースのたびに変わらないように、例では clean-go を `v0.1.0` に固定しています。更新するには、[リリースノート](https://github.com/s4na/clean-go/releases/latest)を確認し、新しいバージョンを手元で試してから、ワークフローのタグを書き換えます。

```yaml
name: architecture
on:
  pull_request:
    paths-ignore:
      - '**/*.md'
permissions:
  contents: read
concurrency:
  group: architecture-${{ github.ref }}
  cancel-in-progress: true
jobs:
  architecture:
    runs-on: ubuntu-slim
    steps:
      - uses: actions/checkout@v7.0.1
      - uses: actions/setup-go@v7.1.0
        with:
          go-version: '1.27.4'
          cache-dependency-path: go.mod
      - uses: golangci/golangci-lint-action@v10.0.0
        with:
          version: v2.16.0
          install-only: true
      - run: go install github.com/s4na/clean-go@v0.1.0
      - run: clean-go check
```

[ガイド一覧](README.ja.md)
