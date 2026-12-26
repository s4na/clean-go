# 機能ごとに公開パッケージを決める

[English](features.md)

注文と請求のコードが同じ層にあっても、請求から注文の内部実装を直接 import できないようにします。注文の公開パッケージを通せば、請求側は注文の実装が変わっても同じ API を使えます。

## 設定例

`example.com/shop` の `.clean-go.json` を次のように設定します。ここでは機能ごとのディレクトリが domain と usecase の両方にあります。

```json
{
  "module": "example.com/shop",
  "layers": {
    "domain": {"dirs": ["internal/domain"], "allow": []},
    "usecase": {"dirs": ["internal/usecase"], "allow": ["domain"]},
    "cmd": {"dirs": ["cmd"], "allow": ["usecase", "domain"]}
  },
  "features": {
    "orders": {
      "dirs": ["internal/domain/orders", "internal/usecase/orders"],
      "public": ["internal/usecase/orders/api"]
    },
    "billing": {
      "dirs": ["internal/domain/billing", "internal/usecase/billing"],
      "public": ["internal/usecase/billing/api"]
    }
  }
}
```

`clean-go check` では、次のように直接 import を判定します。表ではモジュール名を省略しています。

| 呼び出し元 | import 先 | 判定と理由 |
| --- | --- | --- |
| `internal/usecase/billing` | `internal/usecase/orders/api` | 許可。注文の公開 API を使う |
| `internal/usecase/billing` | `internal/usecase/orders/api/detail` | 違反。公開パッケージの子は非公開 |
| `internal/usecase/orders/api` | `internal/domain/orders` | 許可。同じ機能で、層のルールにも従っている |
| `internal/domain/billing` | `internal/usecase/orders/api` | 違反。domain から usecase への依存は禁止 |
| `cmd` | `internal/domain/orders` | 違反。機能の外から内部実装を直接参照している |

## 既存のプロジェクトに加える

1. まず、保護したい機能のディレクトリを `features.<機能名>.dirs` に並べます。すべて `go.mod` からの相対パスで、子孫を含みます。`.` だけはルート直下のパッケージを指します。指定の重複や親子関係は同じ機能内でもエラーになります。
2. 他の機能や `cmd` に使わせるパッケージだけを `public` に書きます。こちらも `go.mod` からの相対パスです。`dirs` の範囲内で、指定したパッケージだけを公開します。`public` を省略するとすべて非公開になります。
3. `clean-go check` を実行します。`features.orders.public` の違反が出たら、表示された経路の import 先を公開 API に切り替えます。起動時に機能の組み立てが必要なら、公開パッケージに組み立て用の関数を用意します。

`features` の指定は任意です。どの機能にも含めなかった共通パッケージには、従来どおり層のルールが適用されます。ただし、共通パッケージからも他の機能の非公開パッケージは直接 import できません。

機能の境界では、対象モジュール内の直接の import を調べます。公開 API が内部実装に依存することは許可されます。共通パッケージや外部モジュールを経由する依存まで禁止したい場合は、[層の設定](configuration.ja.md#層と依存の設定) の `denyLayers` や `denyPackages` も使ってください。

[ガイド一覧](README.ja.md)
