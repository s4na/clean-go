# clean-go の設定

[English](configuration.md)

## 層と依存の設定

| 項目 | 指定する内容 |
| --- | --- |
| `module` | 対象の `go.mod` にあるモジュールパス |
| `layers.<name>.dirs` | モジュールからの相対パスの配列。子孫を含み、`.` だけは直下のファイルに限定 |
| `layers.<name>.exactDirs` | モジュールからの相対パスの配列。各ディレクトリ直下のパッケージだけが対象 |
| `allow` | 直接 import できる別の層の名前。同じ層の中では常に許可 |
| `denyLayers` | 他の層や外部モジュールを経由しても到達してはいけない層 |
| `denyPackages` | 依存を禁止する import パス。サブパッケージも対象 |
| `denyExactPackages` | 直接・間接の依存を禁止する import パス。完全一致だけが対象 |
| `forbid` | 層ごとに禁止する標準ライブラリの関数。例は `["time.Now", "os.Getenv"]` |
| `forbidGlobals` | `true` でパッケージ直下の変数宣言を制限 |
| `denyTypes` | 宣言で使用を禁止する型の提供元の import パス。配下を含む |
| `denyStructTags` | この層の構造体で禁止するタグのキー。例は `["json", "gorm"]` |
| `narrowInterfaces` | `true` で、同じモジュールの interface を引数に取り、その一部のメソッドだけを使う関数を検出 |
| `localInterfaces` | `true` で、同じモジュールの別パッケージが定義した interface の受け取りを検査 |
| `interfaceProviders` | `localInterfaces` が有効な場合、指定した interface（`example.org/shop/model#Port`）か、パッケージ（`example.org/shop/model`）で定義したすべての interface を許可。[型の境界](contracts.ja.md#一つの-interface-だけを共有する)を参照。 |
| `constructIn` | この層の具象型を生成できる他の層の名前 |
| `features` | 最上位に指定する機能ごとのディレクトリと公開するパッケージ |
| `source` | 最上位で指定する任意の設定。ビルド条件を問わず[直接の import、SQL の配置、指示コメントを検査](source.ja.md) |
| `googleStyle` | テストを含む Google Go Style の検査を最上位で指定。既定値は `true` |
| `generalLint` | プロジェクトの lint 設定または標準リンターによる検査を最上位で指定。既定値は `true` |
| `buildVariants` | 最上位で指定する[追加ビルド条件](source.ja.md)の配列。依存経路、型、禁止関数、グローバル変数のルールを適用 |
| `buildTags` | 設定の最上位で指定するビルドタグの配列。例は `["production"]` |

[初期設定](../PLAN.ja.md) には domain、usecase、inbound、outbound、cmd の5層があります。使わない層のディレクトリは作らずに済みます。検査対象の各パッケージは必ず一つの層に割り当てます。

既存の構成を使う場合は、[送金とユーザー更新の設定例](boundaries.ja.md)を参考にしてください。

### 親と子のパッケージを別の層に割り当てる

`api/ports` で interface を定義し、`api/ports/memory` で実装するとします。次の設定では、`usecase` は `api/ports` を import できますが、`api/ports/memory` を直接 import すると違反になります。`cmd` が実装を選んで渡します。

```json
{
  "module": "example.com/shop",
  "layers": {
    "ports": {"exactDirs": ["api/ports"], "allow": []},
    "memory": {"dirs": ["api/ports/memory"], "allow": ["ports"]},
    "usecase": {
      "dirs": ["internal/usecase"],
      "allow": ["ports"],
      "denyExactPackages": ["example.org/price"]
    },
    "cmd": {"dirs": ["cmd"], "allow": ["usecase", "ports", "memory"]}
  }
}
```

`exactDirs` は単独でも `dirs` と併用しても使えます。子パッケージは別途指定します。この例で `api/ports` を `dirs` に入れると、`api/ports/memory` が二つの層に当てはまります。片方のパスがより具体的でも、clean-go は重複を報告します。

`usecase` は `example.org/price/v3` を import できます。ただし、そのパッケージが `example.org/price` を import すると違反になります。両方を禁止するには `denyPackages` に `example.org/price` を指定します。

この例では Portainer（[zlib ライセンス](https://github.com/portainer/portainer/blob/8c2f7164747030c85ad0e183810e32e4cea38861/LICENSE)）の構成を参考にしました。[親パッケージで interface を定義](https://github.com/portainer/portainer/blob/8c2f7164747030c85ad0e183810e32e4cea38861/api/dataservices/interface.go#L95-L100)し、[子パッケージで実装](https://github.com/portainer/portainer/blob/8c2f7164747030c85ad0e183810e32e4cea38861/api/dataservices/edgestack/edgestack.go#L1-L26)しています。lint では[旧版の import だけを禁止し、後継版を許可](https://github.com/portainer/portainer/blob/8c2f7164747030c85ad0e183810e32e4cea38861/.golangci.yaml#L76-L81)しています。

### 機能間の依存を制限する

同じ層にある注文と請求のコードを分離したいときは、`features` で機能ごとのディレクトリと公開するパッケージを指定します。機能の外からは、層のルールで許可されていても非公開パッケージを直接 import できません。[機能ごとの設定例](features.ja.md) を参照してください。

### 設計の矛盾を見つける

`domain` の `denyLayers` に `infra` がある場合、`domain → shared` と `shared → infra` を同時に許可すると、実装前でも `config` と `check` が `domain → shared → infra` を報告します。どちらの許可が不要かを確認してください。別の層を経由して元の層に戻る循環もエラーになります。

## lint の設定

通常版の `clean-go init` は `.clean-go.json` に `"googleStyle": true` と `"generalLint": true` を書き込みます。既存のファイルでも、`check` と `baseline` は省略された項目をそれぞれ `true` と扱います。設定には JSON の真偽値を使ってください。文字列や `null` を指定すると設定エラーになります。

| `googleStyle` | `generalLint` | 実行する検査 |
| --- | --- | --- |
| `true` | `true` | 設計、Google Go Style、通常の lint |
| `true` | `false` | 設計と Google Go Style |
| `false` | `true` | 設計と通常の lint |
| `false` | `false` | 設計のみ |

`generalLint` が有効なときは、モジュール直下の `.golangci.yml`、`.golangci.yaml`、`.golangci.toml`、`.golangci.json` のいずれかを探します。見つかれば、その設定で別途検査します。なければ、生成する設定に標準リンター（`standard`）を含めます。`"generalLint": false` を指定すると、既存設定の探索も `standard` の検査も省きます。

両方を無効にしても、設計ルールと `source` で指定した検査はすべて実行します。[コア版](development.ja.md)では両方に `false` を明示する必要があります。`source.requireReasons` を指定すると設定エラーになります。`depguard` による import の制限や `forbidigo` による禁止関数の検査に使うため、golangci-lint は引き続き必要です。

初期設定では domain と usecase の `denyPackages` に `database/sql` と `net/http` を指定しています。サブパッケージも含め、直接・間接の両方の依存を禁止します。
現在時刻を呼び出し側から渡す設計にする場合は、domain の設定に `"forbid": ["time.Now"]` を追加します。別名で import しても検出し、`time.Time` 型は使えます。乱数、環境変数、ファイル操作やグローバル変数の扱いも[層ごとに設定できます](purity.ja.md)。

`clean-go config` は設計の検査に使う golangci-lint 設定をJSONで表示します。例えば、次の手順で設定の内容と形式を確認できます。

```sh
tmp=$(mktemp -d)
clean-go config > "$tmp/lint.json"
golangci-lint config verify -c "$tmp/lint.json"
```

`clean-go check` は生成した設定を一時ファイルに書き、検査が終わると削除します。有効にした検査のどれか一つでも違反を検出すると失敗します。自動修正とレポートのファイル出力は無効にします。

## 型と実装の境界を検査する

`denyTypes` で DB などの型が引数や戻り値に現れる箇所を、`localInterfaces` で同じモジュールの別パッケージに定義した interface の受け取りを検査します。`constructIn` では実装を組み立てる層を指定できます。[設定例と検査範囲](contracts.ja.md)を参照してください。

## Google の Go スタイルガイドを使う

テストコードも含めて、エラー処理、コンテキスト、命名、並行処理などを検査します。`googleStyle` が `false` でも `clean-go config --style` でルールを確認できます。[検出例とレビューの観点](google-go.ja.md)に、設計意図を読んで判断する項目もまとめています。

## 検査の範囲と限界

- 設計の検査は一度に一つのモジュールを対象にします。`go.work` を使わず、`./...` とその依存を読み込みます。外部モジュールは層に割り当てず、禁止経路をたどるときに含めます。
- 依存グラフと型の検査にはビルド対象の生成コードを含め、`_test.go` は除きます。任意で指定する [`source` の検査](source.ja.md)はビルド対象外のファイルも読み、テストファイルでも指示コメントに理由があるか確認できます。通常の lint は既存設定のテストや生成コードの指定に従います。対象が空の場合と読み込みに失敗した場合は検査が失敗します。
- `GOOS`、`GOARCH`、`CGO_ENABLED` と `GOFLAGS` のビルドタグを引き継ぎます。`buildTags` が空でないときはその指定を優先します。既存の lint 設定に独自のビルドタグがある場合、通常の lint にはそのタグも適用されます。手元とCIで同じ条件を使ってください。
- ソース上の依存からは、各層が担う責務の妥当性や、すべての実行経路で認可処理を通ることまでは判断できません。コードレビューや動作テストで確認してください。

[ガイド一覧](README.ja.md)
