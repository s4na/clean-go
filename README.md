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

初期値は [実装計画の表](PLAN.md) を参照してください。`check` は各パッケージが一つの層にだけ属するかを確かめます。未分類や複数の層に一致するパッケージがあれば、そのパスを報告します。

`denyLayers` には、他の層を経由しても到達してはいけない層を指定します。例えば次の設定では `domain → shared → infra` が許可と禁止の両方に当てはまります。該当する import がない段階でも、`clean-go config` と `clean-go check` が矛盾を報告します。

```json
{
  "module": "example.com/shop",
  "layers": {
    "domain": {"dirs": ["domain"], "allow": ["shared"], "denyLayers": ["infra"]},
    "shared": {"dirs": ["shared"], "allow": ["infra"]},
    "infra": {"dirs": ["infra"], "allow": []}
  }
}
```

例えば shared の `allow` を空にすると、矛盾がなくなります。異なる層をまたいで許可が循環する場合も、該当する経路が表示されます。

実行環境の `GOOS`、`GOARCH` と `GOFLAGS` のビルドタグを引き継ぎます。例えば `GOFLAGS=-tags=production clean-go check` で本番用のファイルを含めて検査できます。`.clean-go.json` の `buildTags` にタグを指定すると、そちらを優先します。

対象は現在のモジュールの `./...` とそこから import されるパッケージです。`go.work` は使いません。他のモジュールは層に割り当てません。設計の検査にはビルド対象の生成コードを含め、`_test.go` は除きます。対象が空の場合や読み込みに失敗した場合はエラーになります。

## lint の設定

初期設定では domain と usecase の `denyPackages` に `database/sql` と `net/http` を指定しています。サブパッケージも含め、直接・間接の両方の依存を禁止します。
時刻の取得を外から渡したい場合は、domain の設定に `"forbid": ["time.Now"]` を追加します。別名で import しても検出し、`time.Time` 型は使えます。

`clean-go config` は設計の検査に使う golangci-lint 設定をJSONで表示します。例えば、次の手順で設定の内容と形式を確認できます。

```sh
tmp=$(mktemp -d)
clean-go config > "$tmp/lint.json"
golangci-lint config verify -c "$tmp/lint.json"
```

`clean-go check` は同じ設定を一時ファイルに書き、検査が終わると削除します。モジュール直下の `.golangci.yml`、`.golangci.yaml`、`.golangci.toml`、`.golangci.json` のいずれかがあれば、その設定でも別に検査します。設計の検査と通常の検査のどちらで違反が見つかっても失敗します。自動修正とレポートのファイル出力は無効にします。既存設定がなければ標準のリンターも実行します。

## 違反経路を読む

`check` は Go が読み込んだパッケージの import をたどり、外部モジュールを経由する依存も調べます。禁止した層やパッケージへの経路が複数ある場合、起点とルールごとに最短の経路を一つ表示します。同じ長さなら import パスの辞書順で選びます。

[違反例](testdata/indirect) の domain では、プロフィールの表示名に shared の型を使っています。`clean-go check` を実行すると、次の経路が見つかります。

```text
layers.domain.denyPackages[database/sql]: example.com/indirect/domain → example.com/indirect/shared → database/sql
```

この例では、ニックネームを domain の型で表し、SQL の NULL との変換を infra に移すと依存を解消できます。`GOFLAGS=-tags=external clean-go check` で検査すると、別モジュールの `example.com/optional` を経由する経路が表示されます。

[正常例](testdata/shop) では usecase が在庫取得の interface を定義し、infra が実装します。cmd が実装を渡すので、実行時にDBを使っても usecase から infra への import は発生しません。

| 終了コード | 意味 |
| --- | --- |
| 0 | 検査に成功 |
| 1 | 設計または lint の違反 |
| 2 | 設定の不備、層の割り当て漏れや重複、対象なし、読み込みやツール実行の失敗 |

## 開発時の検証

文書とライセンスだけの変更を除き、PRの作成・更新時に [GitHub Actions](.github/workflows/check.yml) が `ubuntu-slim` で次の3組を並列に実行します。手元でもリポジトリのルートで同じ検証ができます。

- `gofmt -l .` の出力が空であることを確認し、`go test ./...`、`go vet ./...`、`go build ./...` を実行します。
- `golangci-lint run ./...` で本体を検査します。
- `sh scripts/smoke.sh` で一時ディレクトリにサンプルをコピーし、CLIの動作を確認します。
