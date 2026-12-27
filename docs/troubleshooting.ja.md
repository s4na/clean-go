# 検査結果の読み方

[English](troubleshooting.md)

```text
layers.domain.denyPackages[database/sql]: example.com/indirect/domain → example.com/indirect/shared → database/sql
```

## 違反経路を読む

`check` は Go が読み込んだパッケージの import をたどり、外部モジュールを経由する依存も調べます。禁止した層やパッケージへの経路が複数ある場合、起点とルールごとに最短の経路を一つ表示します。同じ長さなら import パスの辞書順で選びます。

[違反例](../testdata/indirect) の domain では、プロフィールの表示名に shared の型を使っています。`clean-go check` を実行すると、冒頭の経路が見つかります。

この例では、ニックネームを domain の型で表し、SQL の NULL との変換を outbound に移すと依存を解消できます。`GOFLAGS=-tags=external clean-go check` で検査すると、別モジュールの `example.com/optional` を経由する経路が表示されます。

[正常例](../testdata/shop) では availability が在庫取得の interface を定義し、stocksql と stockmem が実装します。cmd が実装を渡すので、availability から各実装への import は発生しません。

| 終了コード | 意味 |
| --- | --- |
| 0 | 検査に成功 |
| 1 | 設計または lint の違反 |
| 2 | 設定の不備、層の割り当て漏れや重複、対象なし、読み込みやツール実行の失敗 |

## エラーが出たら

| 診断 | 確認する箇所 |
| --- | --- |
| `clean-go` が見つからない、または古いバージョンが表示される | `command -v clean-go` で実行ファイルの場所を確認します。[インストール手順](getting-started.ja.md#インストール)に従って Go の実行ファイルの配置先を `PATH` の先頭に追加し、`clean-go --version` で確認します。 |
| `no matching layer` | 表示されたパッケージだけを指定する場合は `exactDirs` に、配下も含める場合は `dirs` にディレクトリを追加します。 |
| `multiple matching layers` | 親と子が別の層に属する場合は、[親のディレクトリを `exactDirs` に移します](configuration.ja.md#親と子のパッケージを別の層に割り当てる)。 |
| `cycle in allowed layers` | 表示された経路の `allow` を見直します。必要なら呼び出し側に interface を定義します。 |
| `depguard` | 報告された行の import を確認します。DB 固有の変換などを outbound へ移します。 |
| `forbidigo` | 現在時刻を呼び出し側から渡します。 |
| `unsupported active build` または `unsupported build` | `go env GOOS GOARCH CGO_ENABLED` と追加条件を `go tool dist list -json` で確認し、OS、CPU、cgo の組み合わせを修正します。 |
| `cannot load type information` または `typecheck` | ソースの文字列がコンパイラのエラーに含まれる場合があるため、型情報取得時のエラーや lint の JSON に含まれる型エラーは全文を表示しません。手元で同じ OS、CPU、cgo、タグを指定し、診断にある Go コマンドを実行してください。 |
| `go list` | モジュールのルート、依存の取得状況、対象の OS とビルドタグを確認します。 |
| `unsupported golangci-lint` | `golangci-lint version --short` が `2.16.0` になるように `PATH` を確認します。 |

[ガイド一覧](README.ja.md)
