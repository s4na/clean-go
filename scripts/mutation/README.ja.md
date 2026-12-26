# テストが判定ミスを検出できるか確かめる

[English](README.md)

clean-go の判定を一つずつ変え、対応するテストが意図した理由で失敗するかを調べます。たとえば `package-prefix` は、禁止した `net/http` と名前が似た `net/http2` まで禁止してしまう変更です。

## 実行方法

[導入手順](../../docs/getting-started.ja.md#インストール) に記載した Go と golangci-lint を用意し、リポジトリのルートで実行します。変異を加える検証はローカルで任意に行います。通常の `go test ./...` と CI では、ツール自体の単体テストだけが動きます。

```sh
# List mutation IDs, target files, and tests
go run ./scripts/mutation -list

# Test only indirect dependencies and package name matching
go run ./scripts/mutation direct-only package-prefix

# Run all registered mutations
go run ./scripts/mutation
```

## 結果の読み方

まず対象テストが元のコードで通ることを確認します。次に一時ファイルと `go test -overlay` を使って変異を一つずつ適用します。作業ツリーのソースは書き換えません。

- `KILLED` は、指定したテストが失敗し、期待したエラーメッセージを確認できたことを表します。
- `SURVIVED` は、変更後もテストが通ったことを表します。テストで見落とした条件と、変更が実際に判定を変えるかを調べてください。
- 元のテストの失敗、対象の未実行、ビルド失敗、パニック、タイムアウト、想定外のエラーでは検証を中断します。テストの制限時間は1回につき1分、ビルドを含めて90秒です。

選択した変異をすべて検出した場合だけ、検証の終了コードが 0 になります。検出率の分母は選んだ変異の件数です。未登録の不具合に対する検出力は測れません。

## 変異の追加

[cases.go](cases.go) に項目を追加し、新しい ID を指定して実行します。

- `id` は一意の名前、`file` はルートからの相対パス、`test` は同じパッケージのトップレベルのテスト名です。
- `before` はファイル内で1か所だけに一致する文字列、`after` は変更後の文字列です。該当箇所がゼロまたは複数なら検証を中断します。
- `assertion` は期待した失敗に固有のメッセージの一部です。Go 1.27 の `go test -json` が `t.Error` や `t.Fatal` に付ける `OutputType: "error"` を確認します。通常のログや別のテストの出力は検出に含めません。
