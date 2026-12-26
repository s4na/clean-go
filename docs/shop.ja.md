# 在庫確認のサンプルで設計ルールを試す

[English](shop.md)

[サンプル](../testdata/shop) では HTTP リクエストから在庫を確認します。DB を呼び出す流れと Go の import の向きが異なる点に注目してください。

- [availability](../testdata/shop/internal/usecase/availability/catalog.go) が在庫数の取得に必要な `Inventory` を定義し、[stock](../testdata/shop/internal/domain/stock/stock.go) に在庫の有無を判断させます。
- [stockmem](../testdata/shop/internal/adapter/outbound/stockmem/inventory.go) と [stocksql](../testdata/shop/internal/adapter/outbound/stocksql/inventory.go) はそれぞれメモリと SQL から在庫数を取得する実装です。availability はどちらも import しません。
- [cmd/shop](../testdata/shop/cmd/shop/main.go) が stockmem の実装を生成し、[stockhttp](../testdata/shop/internal/adapter/inbound/stockhttp/handler.go) のハンドラーを登録します。

## 準備

[インストール手順](getting-started.ja.md#インストール)に従い、リポジトリのルートでサンプルを一時ディレクトリにコピーします。DB の起動は不要です。

```sh
tmp=$(mktemp -d)
cp -R testdata/shop "$tmp/shop"
cd "$tmp/shop"
```

次の内容をコピー先の `.clean-go.json` として保存します。

```json
{
  "module": "example.com/shop",
  "googleStyle": true,
  "layers": {
    "domain": {
      "dirs": ["internal/domain"],
      "allow": [],
      "denyLayers": ["outbound"],
      "denyPackages": ["database/sql", "net/http"],
      "forbid": ["time.Now", "math/rand/v2.IntN", "os.Getenv", "os.ReadFile"],
      "forbidGlobals": true
    },
    "usecase": {
      "dirs": ["internal/usecase"],
      "allow": ["domain"],
      "denyLayers": ["outbound"],
      "denyPackages": ["database/sql", "net/http"],
      "denyTypes": ["database/sql", "net/http"],
      "localInterfaces": true
    },
    "inbound": {"dirs": ["internal/adapter/inbound"], "allow": ["usecase"]},
    "outbound": {
      "dirs": ["internal/adapter/outbound"],
      "allow": ["usecase", "domain"],
      "constructIn": ["cmd"]
    },
    "cmd": {"dirs": ["cmd"], "allow": ["inbound", "outbound", "usecase"]}
  },
  "features": {
    "inventory": {
      "dirs": ["internal/domain", "internal/usecase"],
      "public": ["internal/usecase/availability"]
    }
  }
}
```

この例では在庫機能の外から使えるのは availability だけです。通常の層の制限で outbound から domain への依存が許されていても、在庫機能の非公開パッケージに直接依存すると `features.inventory.public` が指摘します。

## 時計を使うコードを追加する

最初に、サンプルが検査を通ることを確認します。次に domain に現在時刻を取得する関数を追加します。

```sh
clean-go check
clean-go baseline > "$tmp/baseline.json"
printf 'package stock\n\nimport "time"\n\nfunc Now() time.Time { return time.Now() }\n' > internal/domain/stock/clock.go
clean-go check --baseline "$tmp/baseline.json"
```

最後のコマンドは `clock.go` の5行目の `time.Now` を指摘し、`1 new, 0 known, 0 resolved` と表示して終了コード 1 を返します。例えば、期限の判定が目的なら現在時刻を引数に取ります。

```sh
printf 'package stock\n\nimport "time"\n\nfunc Expired(deadline, now time.Time) bool { return !now.Before(deadline) }\n' > internal/domain/stock/clock.go
clean-go check --baseline "$tmp/baseline.json"
clean-go check
```

これで両方の検査が通ります。テストから期限の直前や期限と同じ時刻を渡せるようになります。

## HTTP で試す

コピー先で `go test ./...` を実行すると、在庫あり、在庫なし、未登録、取得失敗の各応答を確認できます。`go run ./cmd/shop` でローカルのサーバーが起動します。別のターミナルで次のコマンドを実行してください。

```sh
curl -I http://127.0.0.1:8080/stock/tea
curl -I http://127.0.0.1:8080/stock/coffee
```

在庫のある tea は 204、在庫のない coffee は 404 です。確認後は起動したターミナルで Ctrl+C を押して終了します。SQL の実装は差し替え例です。実際に接続する場合は、利用する DB に対応したドライバーと接続先、テーブルを用意し、SQL のプレースホルダーをドライバーに合わせてください。

## 自分のプロジェクトに適用する

設定を移すときは `module` とディレクトリを合わせ、どの機能に公開 API が必要かを決めます。既にある違反は[ベースライン](baseline.ja.md)で管理できます。型と実装の境界を段階的に修正する例は[型の検査](contracts.ja.md)、設計意図を踏まえて判断する観点は[Google Go Style の活用例](google-go.ja.md)を参照してください。

[ガイド一覧](README.ja.md)
