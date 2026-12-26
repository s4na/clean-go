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

## 各ルールが見る範囲

- `denyTypes` は指定した import パスとその配下を対象にします。パッケージ直下の関数、メソッド、型の宣言で、引数、戻り値、構造体のフィールドなどを検査します。非公開の宣言も対象です。別名、型引数、ラッパーの公開フィールドもたどります。関数本体だけの利用や、パッケージ変数の型は対象外です。依存自体を禁止したいときは `denyPackages` を使います。
- `localInterfaces` は同じモジュールの別パッケージで定義された interface を引数やフィールド、埋め込みで受け取ると指摘します。コールバックや匿名 interface のメソッドの引数も調べます。標準の `io.Reader`、外部モジュールの型、戻り値だけの使用や型パラメータの制約は対象外です。共有プロトコルは app の設定に `"interfaceProviders": ["example.org/shop/model"]` と指定できます。指定したパッケージだけを許可し、配下には広げません。
- `constructIn` は実装を置く層に指定します。実装と同じ層と、列挙した層で生成できます。対象は名前付き構造体のリテラル、組み込みの `new`、第1戻り値がその構造体かポインタであるパッケージ関数の直接呼び出しです。関数名は `New`、`Open`、またはその直後に大文字か数字が続くものです。メソッド、関数変数経由の呼び出し、interface を返す関数は対象外です。

これらの設定を有効にしたときだけ `go list -compiled -export` と `go/types` を使います。対象は現在のビルド条件で選ばれた本番コードです。コンパイルできない場合は検査を中止し、終了コード 2 を返します。

[ガイド一覧](README.ja.md)
