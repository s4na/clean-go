# 型の受け渡しと依存の組み立てを検査する

[English](contracts.md)

例えば、アプリケーションが注文を読み込むとき、空欄を表す `sql.NullString` を受け取ると、DB を替えるために業務処理まで変更することがあります。DB との相互変換は infra に置き、app が必要とする値と操作を app の言葉で表します。

## 既存の構成を段階的に直す例

次の設定なら、app から infra への import が残っていても、型の露出と生成場所を先に検査できます。移行が済んだら app の `allow` から infra を外します。

```json
{
  "module": "example.org/shop",
  "layers": {
    "app": {
      "dirs": ["app"],
      "allow": ["model", "infra"],
      "denyTypes": ["database/sql"],
      "localInterfaces": true
    },
    "model": {"dirs": ["model"]},
    "infra": {"dirs": ["infra"], "constructIn": ["cmd"]},
    "cmd": {"dirs": ["cmd"], "allow": ["infra", "app"]}
  }
}
```

例えば model に `type Text = sql.NullString` と `type Port interface{ Save() error }` があるとします。app の次の関数に対して、`clean-go check` は3か所を指摘します。

```go
func New(p model.Port) model.Text {
    _ = infra.NewStore()
    return model.Text{}
}
```

- `localInterfaces` が `model.Port` を指摘します。app に必要な操作だけを定義し、呼び出し側から実装を渡します。
- `denyTypes` が戻り値の別名をたどって `database/sql.NullString` を見つけます。例えば空欄と空文字を区別する必要があれば、業務上の意味を表す型に変換します。
- `constructIn` が `infra.NewStore()` を指摘します。接続先の選択や実装の組み立てを cmd に移します。

## 一つの interface だけを共有する

`model.Port` だけを共有するには、上の app 層で `"localInterfaces": true` のまま `"interfaceProviders": ["example.org/shop/model#Port"]` を追加します。model のほかの interface は引き続き検査対象です。上の例では、DB の型と実装の生成場所の2か所が指摘されます。

型の別名を使っていても、元の宣言のパッケージパスと型名を指定します。ジェネリックな interface の型引数は省きます。model のすべての interface を許可するには、`"interfaceProviders": ["example.org/shop/model"]` と書きます。どちらの例外も設定した層だけに適用され、サブパッケージには及びません。`allow` と `denyTypes` の検査は引き続き有効です。

例えば、Portainer（[zlib ライセンス](https://github.com/portainer/portainer/blob/8c2f7164747030c85ad0e183810e32e4cea38861/LICENSE)）の `edgestacks` パッケージは、[`dataservices.DataStore`](https://github.com/portainer/portainer/blob/8c2f7164747030c85ad0e183810e32e4cea38861/api/http/handler/edgestacks/handler.go#L20-L28) と [`dataservices.EndpointService`](https://github.com/portainer/portainer/blob/8c2f7164747030c85ad0e183810e32e4cea38861/api/http/handler/edgestacks/endpoints.go#L11-L19) の両方を使います。同じ構成でパッケージパスの末尾に `#EndpointService` を付けると、必要な操作に絞った interface を共有しながら、ストア全体を受け取る箇所を検出できます。

## 入力の型と使うメソッドを絞る

次の二つの設定は、必要な層で個別に有効にします。既定ではどちらも無効です。[設定例](boundaries.ja.md)の `usecase` 層で試せます。

- `"denyStructTags": ["json", "validate"]` は、この層で宣言した構造体のフィールドを調べます。HTTP のリクエスト用の型にタグを付け、ユースケースには必要な値だけを渡します。非公開フィールドや関数内の無名構造体も対象です。キーは大文字と小文字を区別し、空の値や `-` でも検出します。タグの書式は `go vet` で確認してください。
- `"narrowInterfaces": true` は、関数やメソッドが引数の interface から一部のメソッドだけを使う場合に、その名前を表示します。例えば Portainer の[検索処理](https://github.com/portainer/portainer/blob/8c2f7164747030c85ad0e183810e32e4cea38861/api/http/handler/edgestacks/endpoints.go#L19-L32)は [`EndpointService` の12メソッド](https://github.com/portainer/portainer/blob/8c2f7164747030c85ad0e183810e32e4cea38861/api/dataservices/interface.go#L118-L134)のうち `Endpoint` だけを呼びます。利用側にそのメソッドだけを持つ interface を定義すれば、テスト用の実装も一つのメソッドで済みます。

対象は同じモジュールで定義した名前付き interface です。別名や埋め込んだメソッドをたどり、クロージャー内の参照やメソッドを値として取り出す箇所も数えます。引数自体を別の関数に渡す、保存する、型アサーションを行うなど、必要なメソッドを特定できない場合や、メソッドを一つも使わない場合は指摘しません。`interfaceProviders` の例外は `localInterfaces` だけに適用します。引数の型を変える前に、実装すべき interface や既存の呼び出し側がその型を要求していないか確認してください。

## 各ルールが見る範囲

- `denyTypes` は指定した import パスとその配下を対象にします。パッケージ直下の関数、メソッド、型の宣言で、引数、戻り値、構造体のフィールドなどを検査します。非公開の宣言も対象です。別名、型引数、ラッパーの公開フィールドもたどります。関数本体だけの利用や、パッケージ変数の型は対象外です。依存自体を禁止したいときは `denyPackages` を使います。
- `localInterfaces` は同じモジュールの別パッケージで定義された interface を引数やフィールド、埋め込みで受け取ると指摘します。コールバックや匿名 interface のメソッドの引数も調べます。標準の `io.Reader`、外部モジュールの型、戻り値だけの使用や型パラメータの制約は対象外です。
- `constructIn` は実装を置く層に指定します。実装と同じ層と、列挙した層で生成できます。対象は名前付き構造体のリテラル、組み込みの `new`、第1戻り値がその構造体かポインタであるパッケージ関数の直接呼び出しです。関数名は `New`、`Open`、またはその直後に大文字か数字が続くものです。メソッド、関数変数経由の呼び出し、interface を返す関数は対象外です。

構造体タグだけの検査には型情報が不要です。`narrowInterfaces` または上記の三つのルールのいずれかを有効にすると `go list -compiled -export` と `go/types` を使います。現在のビルドと[追加したビルド条件](source.ja.md)ごとに本番コードを検査します。コンパイルできない場合は検査を中止し、終了コード 2 を返します。

[ガイド一覧](README.ja.md)
