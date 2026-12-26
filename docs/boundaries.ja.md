# Go の二つのディレクトリ構成に層のルールを当てはめる

[English](boundaries.md)

HTTP ハンドラーはユースケースを呼び、ユースケースは interface を通じてデータを保存します。DB の実装側が、その interface を定義したパッケージを import します。ディレクトリ構成が違っても、この依存の向きを保てるようにする設定例を二つ紹介します。

この設定には clean-go `v0.1.2` 以降が必要です。[CI](ci.ja.md) で古いバージョンに固定している場合は、先にバージョンを更新してください。

どちらかの例を `.clean-go.json` に保存し、`module` を自分の `go.mod` にあるパスに置き換えます。ディレクトリをプロジェクトに合わせて `clean-go check` を実行してください。以下の設定は、各記事の構成を参考に、チームで採用するルールの例として独自に作成しました。

## 送金処理で HTTP と DB のアダプターを分ける

CastingONE Tech Blog の清水さんは[「Go言語によるクリーンアーキテクチャの実装例紹介」](https://zenn.dev/castingone_dev/articles/77ecac84226521)で送金 API を紹介しています。この構成では HTTP と DB のパッケージがどちらも `adapter` 配下にあります。ディレクトリ全体を同じ層に割り当てると、両者の間の import を許してしまいます。

```json
{
  "module": "example.org/transfers",
  "layers": {
    "domain": {
      "dirs": ["domain"],
      "denyPackages": ["database/sql", "net/http"],
      "denyStructTags": ["json", "db"]
    },
    "usecase": {
      "dirs": ["usecase"],
      "allow": ["domain"],
      "denyPackages": ["database/sql", "net/http"],
      "denyStructTags": ["json", "validate"],
      "narrowInterfaces": true
    },
    "http": {
      "dirs": ["adapter/api", "adapter/presenter"],
      "allow": ["usecase", "domain", "support"],
      "denyLayers": ["repository"],
      "denyPackages": ["database/sql"]
    },
    "support": {"dirs": ["adapter/logger", "adapter/validator"]},
    "repository": {"dirs": ["adapter/repository"], "allow": ["domain"]},
    "drivers": {
      "dirs": ["infrastructure/database", "infrastructure/log", "infrastructure/validation"],
      "allow": ["repository", "support"]
    },
    "wiring": {
      "exactDirs": [".", "infrastructure"],
      "dirs": ["infrastructure/router"],
      "allow": ["drivers", "http", "repository", "support", "usecase"]
    }
  }
}
```

`adapter/api/action` から `adapter/repository` を直接 import すると検査に失敗します。リポジトリを生成してユースケースに渡す処理は、`infrastructure/router` に移します。ルーターは `wiring` 層に属するので両方のパッケージを import できます。

この例では HTTP アダプターでリクエスト用の構造体を定義し、`json` と `validate` のタグを付けます。そこからユースケースの入力に値を移します。入出力の構造体は、層の間でデータを受け渡すための型（DTO）です。この例では二つの interface で操作を定義します。ハンドラーは入力ポートを通じて送金を開始します。ユースケースは出力ポートを通じて結果をプレゼンターに渡します。

## ユーザー情報の更新でリポジトリの定義と実装を分ける

e-dash Tech Blog の takeuchi さんは[「Golang開発者のためのクリーンアーキテクチャ」](https://zenn.dev/edash_tech_blog/articles/b4629f9cd73240)で、リポジトリの interface を `domain/repositories` に、実装を `infrastructure/repositories` に置いています。同じ名前のパッケージでもパスで区別できます。

```json
{
  "module": "example.org/users",
  "layers": {
    "entities": {
      "dirs": ["domain/entities"],
      "denyPackages": ["database/sql", "net/http"],
      "denyStructTags": ["db", "gorm", "json"],
      "forbid": ["time.Now"]
    },
    "ports": {"dirs": ["domain/repositories"], "allow": ["entities"]},
    "services": {"dirs": ["domain/services"], "allow": ["entities", "ports"]},
    "usecase": {
      "dirs": ["usecases"],
      "allow": ["entities", "ports", "services"],
      "denyPackages": ["database/sql", "net/http"],
      "denyStructTags": ["json", "validate"],
      "narrowInterfaces": true
    },
    "http": {
      "dirs": ["controllers", "presenters", "api"],
      "allow": ["usecase", "entities"],
      "denyLayers": ["storage"],
      "denyPackages": ["database/sql"]
    },
    "storage": {
      "dirs": ["infrastructure/models", "infrastructure/repositories"],
      "allow": ["entities", "ports"]
    },
    "wiring": {
      "exactDirs": [".", "infrastructure"],
      "allow": ["http", "storage", "usecase", "services"]
    }
  }
}
```

`usecases/input` と `usecases/output` はどちらも `usecase` 層に属します。DB の行をエンティティに変換する処理は `infrastructure/repositories` に置きます。エンティティが自分で変換するために `infrastructure/models` を import すると検査に失敗します。年齢を計算する場合は、テストで基準日を指定できるよう、日付をエンティティに渡します。

どちらの構成でも、ユーザーを検索するだけの関数なら、呼び出しに必要なメソッドだけを持つ interface を利用側で定義できます。多くのメソッドを持つ interface を引数で受け取り、検索メソッドだけを呼ぶ場合は、`narrowInterfaces` で検出できます。[型の検査範囲](contracts.ja.md)も参照してください。

[ガイド一覧](README.ja.md)
