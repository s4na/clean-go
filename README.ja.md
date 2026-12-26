# clean-go

[English](README.md)

clean-go は、Go でクリーンアーキテクチャを使うときの設計ルールを検査します。Go では、関連するコードをパッケージという単位にまとめます。どのパッケージがどれを使ってよいかは、自分で決められます。

例えば、データベースを切り替えても、プロフィールの表示名を決めるコード（`domain`）はそのまま使いたいとします。ところが、ニックネームに使った `shared` の型は、もともと Go の SQL パッケージの型でした。これで `domain` も間接的に SQL に依存します。

```text
domain → shared → database/sql
```

矢印は左のパッケージが右を取り込むこと（`import`）を表します。clean-go はルールに違反する最短の経路を示します。[この例](testdata/indirect)では、ニックネームを自分で定義した型で表し、データベースから読み出すときに変換すれば、依存を解消できます。

## 初めての検査

Go 1.27.4 と golangci-lint v2.16.0 を[準備](docs/getting-started.ja.md)します。`go.mod` があるディレクトリで次のコマンドを実行します。既に `.clean-go.json` があれば `init` は省いてください。

```sh
go install github.com/s4na/clean-go@latest
bin=$(go env GOBIN)
export PATH="${bin:-$(go env GOPATH)/bin}:$PATH"
clean-go --version
clean-go init
clean-go check
```

`init` は設計ルールを `.clean-go.json` に書き込みます。どの層にも当てはまらないフォルダがあれば、このファイルで担当する層に追加し、もう一度 `clean-go check` を実行します。検査でコードや既存の lint 設定が変わることはありません。

## 次に読むもの

- [最新版の変更点を確認する](https://github.com/s4na/clean-go/releases/latest)
- データベースなしで[在庫確認のサンプルを試す](docs/shop.ja.md)
- [検査結果の読み方](docs/troubleshooting.ja.md)を見て、直す場所を探す
- [ガイド一覧](docs/README.ja.md)からディレクトリ構成、ルール、CI の設定を調べる

[MIT ライセンス](LICENSE) · [Google Go Style の出典とライセンス](docs/google-go.ja.md#出典とライセンス)
