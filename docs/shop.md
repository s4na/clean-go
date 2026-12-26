# 在庫確認のサンプルで設計ルールを試す

[サンプル](../testdata/shop) では HTTP リクエストから在庫を確認します。DB を呼び出す流れと Go の import の向きが異なる点に注目してください。

- [usecase](../testdata/shop/internal/usecase/catalog.go) は在庫数の取得に必要な `Inventory` を定義し、[domain](../testdata/shop/internal/domain/stock.go) に在庫の有無を判断させます。
- [infra](../testdata/shop/internal/infra/inventory.go) が SQL で取得する処理を実装します。usecase は infra を import しません。
- [cmd](../testdata/shop/cmd/shop.go) が実装を生成して usecase に渡し、[handler](../testdata/shop/internal/handler/stock.go) を HTTP の経路に登録します。

## 準備

[インストール手順](../README.md#インストール)に従い、リポジトリのルートでサンプルを一時ディレクトリにコピーします。DB の起動は不要です。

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
      "denyLayers": ["infra"],
      "denyPackages": ["database/sql", "net/http"],
      "forbid": ["time.Now", "math/rand/v2.IntN", "os.Getenv", "os.ReadFile"],
      "forbidGlobals": true
    },
    "usecase": {
      "dirs": ["internal/usecase"],
      "allow": ["domain"],
      "denyLayers": ["infra"],
      "denyPackages": ["database/sql", "net/http"],
      "denyTypes": ["database/sql", "net/http"],
      "localInterfaces": true
    },
    "handler": {"dirs": ["internal/handler"], "allow": ["usecase"]},
    "infra": {
      "dirs": ["internal/infra"],
      "allow": ["usecase", "domain"],
      "constructIn": ["cmd"]
    },
    "cmd": {"dirs": ["cmd"], "allow": ["handler", "infra", "usecase"]}
  },
  "features": {
    "inventory": {
      "dirs": ["internal/domain", "internal/usecase"],
      "public": ["internal/usecase"]
    }
  }
}
```

この例では在庫機能の外から使えるのは usecase だけです。通常の層の制限で infra から domain への依存が許されていても、在庫機能の非公開パッケージに直接依存すると `features.inventory.public` が指摘します。

## 時計を使うコードを追加する

最初に、サンプルが検査を通ることを確認します。次に domain に現在時刻を取得する関数を追加します。

```sh
clean-go check
clean-go baseline > "$tmp/baseline.json"
printf 'package domain\n\nimport "time"\n\nfunc Now() time.Time { return time.Now() }\n' > internal/domain/clock.go
clean-go check --baseline "$tmp/baseline.json"
```

最後のコマンドは `clock.go` の5行目の `time.Now` を指摘し、`1 new, 0 known, 0 resolved` と表示して終了コード 1 を返します。例えば、期限の判定が目的なら現在時刻を引数に取ります。

```sh
printf 'package domain\n\nimport "time"\n\nfunc Expired(deadline, now time.Time) bool { return !now.Before(deadline) }\n' > internal/domain/clock.go
clean-go check --baseline "$tmp/baseline.json"
clean-go check
```

これで両方の検査が通ります。テストから期限の直前や期限と同じ時刻を渡せるようになります。

## 自分のプロジェクトに適用する

設定を移すときは `module` とディレクトリを合わせ、どの機能に公開 API が必要かを決めます。既にある違反は[ベースライン](baseline.md)で管理できます。型と実装の境界を段階的に修正する例は[型の検査](contracts.md)、設計意図を踏まえて判断する観点は[Google Go Style の活用例](google-go.md)を参照してください。
