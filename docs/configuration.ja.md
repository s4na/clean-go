# clean-go の設定

[English](configuration.md)

## 層と依存の設定

| 項目 | 指定する内容 |
| --- | --- |
| `module` | 対象の `go.mod` にあるモジュールパス |
| `layers.<name>.dirs` | モジュールからの相対パスの配列。子孫を含み、`.` だけは直下のファイルに限定 |
| `allow` | 直接 import できる別の層の名前。同じ層の中では常に許可 |
| `denyLayers` | 他の層や外部モジュールを経由しても到達してはいけない層 |
| `denyPackages` | 依存を禁止する import パス。サブパッケージも対象 |
| `forbid` | 層ごとに禁止する標準ライブラリの関数。例は `["time.Now", "os.Getenv"]` |
| `forbidGlobals` | `true` でパッケージ直下の変数宣言を制限 |
| `denyTypes` | 宣言で使用を禁止する型の提供元の import パス。配下を含む |
| `localInterfaces` | `true` で、同じモジュールの別パッケージが定義した interface の受け取りを検査 |
| `interfaceProviders` | `localInterfaces` の例外として認めるパッケージの完全な import パス |
| `constructIn` | この層の具象型を生成できる他の層の名前 |
| `features` | 最上位に指定する機能ごとのディレクトリと公開するパッケージ |
| `googleStyle` | 最上位に `true` を指定するとテストを含むスタイル検査も実行 |
| `buildTags` | 設定の最上位で指定するビルドタグの配列。例は `["production"]` |

[初期設定](../PLAN.ja.md) には domain、usecase、inbound、outbound、cmd の5層があります。使わない層のディレクトリは作らずに済みます。検査対象の各パッケージは必ず一つの層に割り当てます。

### 機能間の依存を制限する

同じ層にある注文と請求のコードを分離したいときは、`features` で機能ごとのディレクトリと公開するパッケージを指定します。機能の外からは、層のルールで許可されていても非公開パッケージを直接 import できません。[機能ごとの設定例](features.ja.md) を参照してください。

### 設計の矛盾を見つける

`domain` の `denyLayers` に `infra` がある場合、`domain → shared` と `shared → infra` を同時に許可すると、実装前でも `config` と `check` が `domain → shared → infra` を報告します。どちらの許可が不要かを確認してください。別の層を経由して元の層に戻る循環もエラーになります。

## lint の設定

初期設定では domain と usecase の `denyPackages` に `database/sql` と `net/http` を指定しています。サブパッケージも含め、直接・間接の両方の依存を禁止します。
現在時刻を呼び出し側から渡す設計にする場合は、domain の設定に `"forbid": ["time.Now"]` を追加します。別名で import しても検出し、`time.Time` 型は使えます。乱数、環境変数、ファイル操作やグローバル変数の扱いも[層ごとに設定できます](purity.ja.md)。

`clean-go config` は設計の検査に使う golangci-lint 設定をJSONで表示します。例えば、次の手順で設定の内容と形式を確認できます。

```sh
tmp=$(mktemp -d)
clean-go config > "$tmp/lint.json"
golangci-lint config verify -c "$tmp/lint.json"
```

`clean-go check` は同じ設定を一時ファイルに書き、検査が終わると削除します。モジュール直下の `.golangci.yml`、`.golangci.yaml`、`.golangci.toml`、`.golangci.json` のいずれかがあれば、その設定でも別に検査します。設計の検査と通常の検査のどちらで違反が見つかっても失敗します。自動修正とレポートのファイル出力は無効にします。既存設定がなければ標準のリンターも実行します。

## 型と実装の境界を検査する

`denyTypes` で DB などの型が引数や戻り値に現れる箇所を、`localInterfaces` で同じモジュールの別パッケージに定義した interface の受け取りを検査します。`constructIn` では実装を組み立てる層を指定できます。[設定例と検査範囲](contracts.ja.md)を参照してください。

## Google の Go スタイルガイドを使う

`.clean-go.json` の最上位に `"googleStyle": true` を加えると、`clean-go check` がテストコードも含めて、エラー処理、コンテキスト、命名、並行処理などを検査します。`clean-go config --style` で設定を確認できます。[検出例とレビューの観点](google-go.ja.md)に、設計意図を読んで判断する項目もまとめています。

## 検査の範囲と限界

- 設計の検査は一度に一つのモジュールを対象にします。`go.work` を使わず、`./...` とその依存を読み込みます。外部モジュールは層に割り当てず、禁止経路をたどるときに含めます。
- ビルド対象の生成コードを含み、`_test.go` は除きます。通常の lint は既存設定のテストや生成コードの指定に従います。対象が空の場合と読み込みに失敗した場合は検査が失敗します。
- `GOOS`、`GOARCH`、`CGO_ENABLED` と `GOFLAGS` のビルドタグを引き継ぎます。`buildTags` が空でないときはその指定を優先します。既存の lint 設定に独自のビルドタグがある場合、通常の lint にはそのタグも適用されます。手元とCIで同じ条件を使ってください。
- ソース上の依存からは、各層が担う責務の妥当性や、すべての実行経路で認可処理を通ることまでは判断できません。コードレビューや動作テストで確認してください。

[ガイド一覧](README.ja.md)
