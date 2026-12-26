# clean-go を使い始める

[English](getting-started.md)

## インストール

[Go 1.27.4](https://go.dev/dl/#go1.27.4) と [golangci-lint v2.16.0](https://github.com/golangci/golangci-lint/releases/tag/v2.16.0) を用意し、両方を `PATH` に追加してください。他のバージョンの golangci-lint では検査を開始しません。clean-go は検査中にツールをインストールしません。

```sh
go version
golangci-lint version --short
go install github.com/s4na/clean-go@latest
bin=$(go env GOBIN)
export PATH="${bin:-$(go env GOPATH)/bin}:$PATH"
clean-go --version
clean-go --help
```

[最新版の変更点](https://github.com/s4na/clean-go/releases/latest)を確認してから、上の `go install` をもう一度実行すると更新できます。`clean-go --version` でインストールしたバージョンを確認してください。

[CI](ci.ja.md) と手元で同じバージョンを使うには、`go install github.com/s4na/clean-go@v0.1.0` のようにタグを指定します。このリポジトリの作業中のコードを使う場合は、リポジトリのルートで `go install .` を実行します。

## 新しいモジュールで試す

一時ディレクトリに注文の業務ルールと永続化処理を持つモジュールを作ります。

```sh
cd "$(mktemp -d)"
go mod init example.com/orders
mkdir -p internal/domain/order internal/adapter/outbound/ordersql
printf 'package order\n' > internal/domain/order/order.go
printf 'package ordersql\n' > internal/adapter/outbound/ordersql/store.go
clean-go init
clean-go check
```

次に、order から ordersql への import を一つ追加します。2回目の検査は終了コード `1` になり、`probe.go` の3行目が報告されます。ファイルを削除すると再び成功します。

```sh
printf 'package order\n\nimport _ "example.com/orders/internal/adapter/outbound/ordersql"\n' > internal/domain/order/probe.go
clean-go check
rm internal/domain/order/probe.go
clean-go check
```

## 既存のプロジェクトに導入する

1. `go.mod` があるディレクトリで `clean-go init` を実行します。既に `.clean-go.json` があれば上書きせずに終了します。
2. 生成したファイルの `layers` を実際のディレクトリ構成に合わせます。既存の lint 設定はそのまま使えます。
3. `clean-go check` の指摘を解消し、`.clean-go.json` をリポジトリにコミットします。CIでは `check` だけを実行します。

**既存の設定でアップグレードする場合**は、[lint の設定](configuration.ja.md#lint-の設定)を確認してください。どちらの項目も省略時は `true` になります。これまで `googleStyle` を省略していて従来の動作を保つ場合は、最上位に `"googleStyle": false` を指定します。CI で通常の lint を別に実行している場合は、`"generalLint": false` にすることもできます。

例えば `example.com/store` で、業務ロジックが `core`、DB アクセスが `storage` にある場合は、次の設定を使えます。

```json
{
  "module": "example.com/store",
  "layers": {
    "domain": {"dirs": ["core"], "allow": [], "denyLayers": ["infra"], "denyPackages": ["database/sql"]},
    "infra": {"dirs": ["storage"], "allow": ["domain"]}
  }
}
```

### 新しい違反だけを検出する

既存の違反が多い場合は、`clean-go baseline` の出力を保存し、CI で `clean-go check --baseline .clean-go-baseline.json` を実行できます。[ベースラインの作成と更新](baseline.ja.md)に、新しい違反を誤って登録しないための手順をまとめています。

### 既存設定を残したまま試す

このリポジトリのルートで実行します。[在庫確認のサンプル](../testdata/shop) をコピーして、自動修正を有効にした lint 設定を置きます。

```sh
tmp=$(mktemp -d)
cp -R testdata/shop "$tmp/shop"
cd "$tmp/shop"
printf 'version: "2"\nissues:\n  fix: true\n' > .golangci.yml
cp .golangci.yml "$tmp/lint.before"
cp go.mod "$tmp/mod.before"
clean-go init
clean-go check
printf 'package stock\n\nimport _ "example.com/shop/internal/adapter/outbound/stocksql"\n' > internal/domain/stock/probe.go
clean-go check
rm internal/domain/stock/probe.go
clean-go check
cmp "$tmp/lint.before" .golangci.yml
cmp "$tmp/mod.before" go.mod
```

2回目だけが違反になり、最後の `cmp` はどちらも何も表示せずに成功します。

## 推奨するディレクトリ構成

[Go 公式のサーバー構成例](https://go.dev/doc/modules/layout)に合わせて、実行入口を `cmd/<name>`、サービス内の実装を `internal/` に置きます。その内側の5層は clean-go の初期設定です。[パッケージ名](https://go.dev/blog/package-names)は、利用する側から見て何を扱うかが伝わる名前にします。

| ディレクトリ | 役割 |
| --- | --- |
| `cmd/shop/` | サービスを起動し、依存する実装を組み立てる |
| `internal/domain/stock/` | 在庫の有無を決める |
| `internal/usecase/availability/` | 在庫照会の手順と在庫数の取得に必要な interface を定義する |
| `internal/adapter/inbound/stockhttp/` | 在庫照会の HTTP リクエストを処理する |
| `internal/adapter/outbound/stocksql/` | SQL で在庫数を取得する |
| `internal/adapter/outbound/stockmem/` | メモリ上の在庫数を返す |

`inbound` と `outbound` は呼び出しの向きを示します。どちらも内側にある usecase に依存できます。usecase から実装を直接 import することはできません。例えばキューの購読処理は inbound、他サービスを呼ぶクライアントは outbound に置けます。

`clean-go init` は設定だけを作成します。既存の `internal/handler` と `internal/infra` もそれぞれ inbound と outbound として認識します。保存済みの設定は自動更新しません。

- 旧構成から少しずつ移す場合は、`internal/adapter/inbound` を既存の `layers.handler.dirs` に、`internal/adapter/outbound` を `layers.infra.dirs` に追加します。層名と依存ルールはそのまま使えます。
- 機能別の構成では、例えば `layers.domain.dirs` を `["internal/inventory/stock", "internal/orders/order"]` にすれば既存ファイルを移動せずに検査できます。

[ガイド一覧](README.ja.md)
