# ビルド条件を問わず Go ファイルを検査する

[English](source.md)

Windows だけで使う import は、Linux でビルドすると見落とすことがあります。`.clean-go.json` に `source` を追加すると、OS を問わず直接の import を検査できます。SQL を置ける場所や、指示コメントに理由を添えるルールも指定できます。必要な検査だけを選んでください。`source` を省略すると、これらの検査は行いません。

## 設定例

この例では、`internal/orders/store` が `internal/orders` を import します。SQL をストレージ層に移す途中で、保守用のファイル一つに `"VACUUM"` が残っています。次の設定で、モジュールのルートから `clean-go check` を実行します。`source` は clean-go 自身が検査するため、`clean-go config` で出力する golangci-lint の設定には含まれません。

```json
{
  "module": "example.com/shop",
  "googleStyle": false,
  "generalLint": false,
  "layers": {
    "orders": {"exactDirs": ["internal/orders"]},
    "storage": {"dirs": ["internal/orders/store"], "allow": ["orders"]},
    "app": {"dirs": ["internal/app"], "allow": ["orders", "storage"]}
  },
  "source": {
    "packageRoot": "internal",
    "packages": {"orders": [], "orders/store": ["orders"]},
    "openPackages": ["app"],
    "sqlLayers": ["storage"],
    "sqlExceptions": ["internal/app/maintenance.go"],
    "requireReasons": ["declscope:shared", "declscope:ignore"]
  }
}
```

## import の許可を最新に保つ

`packageRoot` は `go.mod` からの相対パスです。配下の本番用パッケージはすべて `packages` か `openPackages` に登録します。import する側とされる側の両方を、`packageRoot` からの相対パスで指定します。ディレクトリ名は完全一致で照合し、基点そのものには `.` を使います。

- `orders` の許可リストは空なので、`internal` 配下のほかのパッケージは import できません。`time` など、配下にないパッケージはこのルールの対象外です。
- `orders/store` が本番コードで `orders` を import しなくなると、使っていない許可として報告します。そのときは許可も削除します。
- `app` では各パッケージを組み合わせます。`openPackages` に登録すると、そのパッケージからの import は許可リストの検査を省きます。[層のルール](configuration.ja.md)は引き続き適用します。

## SQL を置ける層を決める

`sqlLayers` には、モジュール内の本番用 Go ファイルに SQL を書いてよい層の名前を指定します。例えば、`internal/orders` にある `"SELECT id FROM orders"` を `internal/orders/store` に移します。一時的に許可するファイルは、`go.mod` からの相対パスで `sqlExceptions` に指定します。ファイルを削除したときや最後の SQL を取り除いたときは、例外も削除します。

文字列リテラルやリテラル同士の連結を調べ、代表的な SQL 文の書き出しを検出します。コメントと構造体タグは対象外です。自然文を SQL と誤認する場合があります。実行時に組み立てるクエリや外部の SQL ファイルは追跡しません。

## コメントに指示の理由を添える

`requireReasons` には先頭の `//` を除いた指示名を指定します。名前が完全に一致する指示には、同じ行にもう一つ `//` を書き、その後に理由を添えます。

```go
//declscope:shared // Both order handlers use the same timeout.
```

理由には、漢字や英字などを少なくとも1文字含めます。文字の判定には Unicode の分類を使います。指示の引数や数字だけでは理由になりません。clean-go はコメント内のコマンドを実行しません。理由が妥当かどうかはレビューで判断します。[コア版](development.ja.md)ではパッケージと SQL を検査でき、`requireReasons` を指定すると設定エラーになります。

## 対象範囲と検査結果

生成した Go ファイルも含め、OS やビルドタグを問わず検査します。ファイル名が `.` または `_` で始まるファイル、シンボリックリンク、入れ子のモジュール、隠しディレクトリ、`vendor`、`dist`、`node_modules` は除きます。`_test.go` は指示の理由だけを検査します。依存経路と型の検査は引き続き現在のビルド条件に従います。

通常の `clean-go check` は、未使用の許可や例外を含め、違反があれば終了コード 1 を返します。[ベースライン](baseline.ja.md)を指定した場合は、新しい違反があるときだけ 1 を返します。設定が不正な場合や、構文エラーなどで検査できない場合は終了コード 2 を返します。

SQL の検出処理は [s4na による棋譜の archlint](https://github.com/s4na/kifu/tree/402f751487c8ba318a08376de287c72f747502cf/backend/internal/archlint)（[MIT ライセンス](https://github.com/s4na/kifu/blob/402f751487c8ba318a08376de287c72f747502cf/LICENSE)）を基にしています。clean-go では設定した層の名前で SQL の配置を指定し、使われていないファイルの例外も検出します。

[ガイド一覧](README.ja.md)
