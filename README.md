# clean-go

Go モジュール内の層ごとに、直接 import できるパッケージを検査します。Go 1.27.4 と golangci-lint v2.16.0 を使います。

## 試す

このリポジトリのルートで実行します。サンプルは一時ディレクトリにコピーします。

```sh
tmp=$(mktemp -d)
go build -o "$tmp/clean-go" .
cp -R testdata/shop "$tmp/shop"
cd "$tmp/shop"
"$tmp/clean-go" init
"$tmp/clean-go" check
printf 'package domain\n\nimport _ "example.com/shop/internal/infra"\n' > internal/domain/probe.go
"$tmp/clean-go" check
rm internal/domain/probe.go
"$tmp/clean-go" check
```

2回目の検査で `internal/domain/probe.go` の3行目が報告されます。追加したファイルを削除すると、再び検査が通ります。

## プロジェクトに合わせる

対象の `go.mod` があるディレクトリで `clean-go init` を実行します。既存の `.clean-go.json` は上書きしません。
`layers` の各層に、モジュールからの相対パスを `dirs`、直接 import できる別の層の名前を `allow` に指定します。各ディレクトリは子孫を含み、`.` だけは直下のファイルに限ります。同じ層の中では自由に import できます。

初期値は [実装計画の表](PLAN.md) を参照してください。現在は通常の標準 lint と depguard による直接 import の検査に対応しています。`denyLayers` は禁止経路の指定で、間接依存の検査は今後追加します。

実行環境の `GOOS`、`GOARCH` と `GOFLAGS` のビルドタグを引き継ぎます。例えば `GOFLAGS=-tags=production clean-go check` で本番用のファイルを含めて検査できます。`.clean-go.json` の `buildTags` にタグを指定すると、そちらを優先します。

## 開発時の検証

文書とライセンスだけの変更を除き、PRの作成・更新時に [GitHub Actions](.github/workflows/check.yml) が `ubuntu-slim` で次の3組を並列に実行します。手元でもリポジトリのルートで同じ検証ができます。

- `gofmt -l .` の出力が空であることを確認し、`go test ./...`、`go vet ./...`、`go build ./...` を実行します。
- `golangci-lint run ./...` で本体を検査します。
- `sh scripts/smoke.sh` で一時ディレクトリにサンプルをコピーし、CLIの動作を確認します。
