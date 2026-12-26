# clean-go

Go のパッケージ間の依存が、チームで決めた層のルールに従っているかを検査するCLIです。例えば、domain が共通パッケージを通じて SQL に依存すると、`clean-go check` が次の経路と修正例を表示します。

```text
layers.domain.denyPackages[database/sql]: example.com/indirect/domain → example.com/indirect/shared → database/sql
```

導入例は[在庫確認のサンプル](docs/shop.md)にまとめています。層と機能の境界を決め、DB 型や現在時刻への依存を検査し、Google Go Style の追加検査も実行できます。

## 推奨するディレクトリ構成

[Go 公式のサーバー構成例](https://go.dev/doc/modules/layout)に合わせて、実行入口を `cmd/<コマンド名>`、サービス内の実装を `internal/` に置きます。その内側の5層は clean-go の初期設定です。最下層の[パッケージ名](https://go.dev/blog/package-names)は、利用する側から見て何を扱うかが伝わる名前にします。

```text
cmd/shop/                                 実行入口と実装の組み立て
internal/
  domain/stock/                           在庫の有無を決める業務ルール
  usecase/availability/                   在庫照会の手順と必要な interface
  adapter/
    inbound/stockhttp/                    HTTP リクエストから在庫照会を呼ぶ
    outbound/stocksql/                    SQL で在庫数を取得する
    outbound/stockmem/                    メモリ上の在庫数を返す
```

`inbound` と `outbound` は呼び出しの向きを示します。どちらも内側にある usecase に依存できます。usecase から実装を直接 import することはできません。例えばキューの購読処理は inbound、他サービスを呼ぶクライアントは outbound に置けます。

`clean-go init` は設定だけを作成します。既存の `internal/handler` と `internal/infra` もそれぞれ inbound と outbound として認識します。保存済みの設定は自動更新しません。

- 旧構成から少しずつ移す場合は、既存の `layers.handler.dirs` に `internal/adapter/inbound` を、`layers.infra.dirs` に `internal/adapter/outbound` を追加します。層名と依存ルールはそのまま使えます。
- 機能別の構成では、例えば `layers.domain.dirs` を `["internal/inventory/stock", "internal/orders/order"]` にすれば既存ファイルを移動せずに検査できます。

## インストール

Go 1.27.4 と golangci-lint v2.16.0 を用意し、両方を `PATH` に追加してください。他のバージョンの golangci-lint では検査を開始しません。clean-go は検査中にツールをインストールしません。

```sh
go version
golangci-lint version --short
go install github.com/s4na/clean-go@181ec26a8609
bin=$(go env GOBIN)
export PATH="${bin:-$(go env GOPATH)/bin}:$PATH"
clean-go --help
```

上のコマンドは検証したコミットを指定しています。このリポジトリの作業中のコードを使う場合は、リポジトリのルートで `go install .` を実行します。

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

既存の違反が多い場合は、`clean-go baseline` の出力を保存し、CI で `clean-go check --baseline .clean-go-baseline.json` を実行できます。[ベースラインの作成と更新](docs/baseline.md)に、新しい違反を誤って登録しないための手順をまとめています。

### 既存設定を残したまま試す

このリポジトリのルートで実行します。[在庫確認のサンプル](testdata/shop) をコピーして、自動修正を有効にした lint 設定を置きます。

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

## 層と依存の設定

| 項目 | 指定する内容 |
| --- | --- |
| `module` | 対象の `go.mod` にあるモジュールパス |
| `layers.<名前>.dirs` | モジュールからの相対パスの配列。子孫を含み、`.` だけは直下のファイルに限定 |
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

[初期設定](PLAN.md) には domain、usecase、inbound、outbound、cmd の5層があります。使わない層のディレクトリは作らずに済みます。検査対象の各パッケージは必ず一つの層に割り当てます。

### 機能間の依存を制限する

同じ層にある注文と請求のコードを分離したいときは、`features` で機能ごとのディレクトリと公開するパッケージを指定します。機能の外からは、層のルールで許可されていても非公開パッケージを直接 import できません。[機能ごとの設定例](docs/features.md) を参照してください。

### 設計の矛盾を見つける

`domain` の `denyLayers` に `infra` がある場合、`domain → shared` と `shared → infra` を同時に許可すると、実装前でも `config` と `check` が `domain → shared → infra` を報告します。どちらの許可が不要かを確認してください。別の層を経由して元の層に戻る循環もエラーになります。

## lint の設定

初期設定では domain と usecase の `denyPackages` に `database/sql` と `net/http` を指定しています。サブパッケージも含め、直接・間接の両方の依存を禁止します。
現在時刻を呼び出し側から渡す設計にする場合は、domain の設定に `"forbid": ["time.Now"]` を追加します。別名で import しても検出し、`time.Time` 型は使えます。乱数、環境変数、ファイル操作やグローバル変数の扱いも[層ごとに設定できます](docs/purity.md)。

`clean-go config` は設計の検査に使う golangci-lint 設定をJSONで表示します。例えば、次の手順で設定の内容と形式を確認できます。

```sh
tmp=$(mktemp -d)
clean-go config > "$tmp/lint.json"
golangci-lint config verify -c "$tmp/lint.json"
```

`clean-go check` は同じ設定を一時ファイルに書き、検査が終わると削除します。モジュール直下の `.golangci.yml`、`.golangci.yaml`、`.golangci.toml`、`.golangci.json` のいずれかがあれば、その設定でも別に検査します。設計の検査と通常の検査のどちらで違反が見つかっても失敗します。自動修正とレポートのファイル出力は無効にします。既存設定がなければ標準のリンターも実行します。

## 型と実装の境界を検査する

`denyTypes` で DB などの型が引数や戻り値に現れる箇所を、`localInterfaces` で別パッケージに定義した interface の受け取りを検査します。`constructIn` では実装を組み立てる層を指定できます。[設定例と検査範囲](docs/contracts.md)を参照してください。

## 違反経路を読む

`check` は Go が読み込んだパッケージの import をたどり、外部モジュールを経由する依存も調べます。禁止した層やパッケージへの経路が複数ある場合、起点とルールごとに最短の経路を一つ表示します。同じ長さなら import パスの辞書順で選びます。

[違反例](testdata/indirect) の domain では、プロフィールの表示名に shared の型を使っています。`clean-go check` を実行すると、冒頭の経路が見つかります。

この例では、ニックネームを domain の型で表し、SQL の NULL との変換を outbound に移すと依存を解消できます。`GOFLAGS=-tags=external clean-go check` で検査すると、別モジュールの `example.com/optional` を経由する経路が表示されます。

[正常例](testdata/shop) では availability が在庫取得の interface を定義し、stocksql と stockmem が実装します。cmd が実装を渡すので、availability から各実装への import は発生しません。

| 終了コード | 意味 |
| --- | --- |
| 0 | 検査に成功 |
| 1 | 設計または lint の違反 |
| 2 | 設定の不備、層の割り当て漏れや重複、対象なし、読み込みやツール実行の失敗 |

## エラーが出たら

| 診断 | 確認する箇所 |
| --- | --- |
| `no matching layer` | 表示されたパッケージのディレクトリを、担当する層の `dirs` に追加します。 |
| `multiple matching layers` | 例えば `internal` と `internal/domain` のように重なった指定を解消します。 |
| `cycle in allowed layers` | 表示された経路の `allow` を見直します。必要なら呼び出し側に interface を定義します。 |
| `depguard` | 報告された行の import を確認します。DB 固有の変換などを outbound へ移します。 |
| `forbidigo` | 現在時刻を呼び出し側から渡します。 |
| `go list` | モジュールのルート、依存の取得状況、対象の OS とビルドタグを確認します。 |
| `unsupported golangci-lint` | `golangci-lint version --short` が `2.16.0` になるように `PATH` を確認します。 |

## Google の Go スタイルガイドを使う

`.clean-go.json` の最上位に `"googleStyle": true` を加えると、`clean-go check` がテストコードも含めて、エラー処理、コンテキスト、命名、並行処理などを検査します。`clean-go config --style` で設定を確認できます。[検出例とレビューの観点](docs/google-go.md)に、設計意図を読んで判断する項目もまとめています。

## GitHub Actions で使う

対象モジュールがリポジトリ直下にある場合の例です。既に Go と golangci-lint を用意するジョブがあれば、最後の2ステップを追加できます。

```yaml
name: architecture
on:
  pull_request:
    paths-ignore:
      - '**/*.md'
permissions:
  contents: read
concurrency:
  group: architecture-${{ github.ref }}
  cancel-in-progress: true
jobs:
  architecture:
    runs-on: ubuntu-slim
    steps:
      - uses: actions/checkout@v7.0.1
      - uses: actions/setup-go@v7.1.0
        with:
          go-version: '1.27.4'
          cache-dependency-path: go.mod
      - uses: golangci/golangci-lint-action@v10.0.0
        with:
          version: v2.16.0
          install-only: true
      - run: go install github.com/s4na/clean-go@181ec26a8609
      - run: clean-go check
```

## 検査の範囲と限界

- 設計の検査は一度に一つのモジュールを対象にします。`go.work` を使わず、`./...` とその依存を読み込みます。外部モジュールは層に割り当てず、禁止経路をたどるときに含めます。
- ビルド対象の生成コードを含み、`_test.go` は除きます。通常の lint は既存設定のテストや生成コードの指定に従います。対象が空の場合と読み込みに失敗した場合は検査が失敗します。
- `GOOS`、`GOARCH`、`CGO_ENABLED` と `GOFLAGS` のビルドタグを引き継ぎます。`buildTags` が空でないときはその指定を優先します。既存の lint 設定に独自のビルドタグがある場合、通常の lint にはそのタグも適用されます。手元とCIで同じ条件を使ってください。
- ソース上の依存からは、各層が担う責務の妥当性や、すべての実行経路で認可処理を通ることまでは判断できません。コードレビューや動作テストで確認してください。

## 開発時の検証

文書とライセンスだけの変更を除き、PRの作成・更新時に [GitHub Actions](.github/workflows/check.yml) が `ubuntu-slim` で次の4組を並列に実行します。手元でもリポジトリのルートで同じ検査項目を確認できます。

- `go` では `gofmt -l .` の出力が空であることを確認し、`go test ./...`、`go vet ./...`、`go build ./...` を実行します。`sh scripts/smoke.sh diagnostics` で間接依存とエラー時の挙動も確認します。
- `lint` では `golangci-lint run ./...` で本体を検査します。
- `example` では別モジュールのサンプルを `(cd testdata/shop && go test ./...)` でテストします。
- `sample` では `sh scripts/smoke.sh shop` で在庫サンプルを一時ディレクトリにコピーし、CLI の動作を確認します。

手元で CLI の検査をまとめて実行するには `sh scripts/smoke.sh` を使います。

依存経路の判定を変更したときは、[Lean の証明と Go の照合手順](proofs/README.md)に従って `go run ./proofs` を実行できます。Lean はこの照合でのみ使います。

[ミューテーションテスト](scripts/mutation/README.md)では、`go run ./scripts/mutation` で判定を一つずつ変更し、対応するテストが意図した理由で失敗するかを確認できます。対象の一覧は `go run ./scripts/mutation -list` で表示します。
