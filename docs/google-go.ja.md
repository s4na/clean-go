# Google Go Style を使って変更をレビューする

[English](google-go.md)

[Go Style Best Practices](https://google.github.io/styleguide/go/best-practices.html) は、状況に応じて設計や書き方を選ぶためのガイドです。clean-go では、一部の推奨事項に関連する問題を golangci-lint で検出できます。検査が通っても、例えば「この interface を公開する必要があるか」は、呼び出し側を読んで判断します。

## スタイル検査を設定する

`clean-go check` と `clean-go baseline` は既定でスタイル検査を実行します。無効にするには `.clean-go.json` の最上位に `"googleStyle": false` を指定します。

CI で通常の lint を別に実行している場合は、次の例のように clean-go でスタイルと設計だけを検査できます。

```json
{
  "module": "example.com/orders",
  "googleStyle": true,
  "generalLint": false,
  "layers": {
    "domain": {"dirs": ["internal/domain"], "allow": []}
  }
}
```

スタイル検査が無効でも、モジュール直下で `clean-go config --style` を実行するとルールを確認できます。スタイル検査と[通常の lint](configuration.ja.md#lint-の設定) は別々に実行します。両方が `errcheck` などの同じリンターを使うと、同じ指摘が2回表示されることがあります。片方を無効にしても、もう片方の検査は続きます。

スタイル検査は `buildTags` を引き継ぎ、`_test.go` も解析します。テスト自体の実行には `go test ./...` を使います。Go の規約に沿った `// Code generated ... DO NOT EDIT.` があるファイルはスタイルの指摘から除きます。生成コードも型検査に通る必要があります。

## 自動で検出する例

| 対象 | 診断名 | 確認する箇所 |
| --- | --- | --- |
| 命名 | revive `exported`、staticcheck `ST1012` | `orders.OrdersLoad` のようにパッケージ名を繰り返す公開関数・型、`errors.New` などで作ったパッケージ変数で `Err` または `err` で始まらない名前 |
| import と整形 | goimports、staticcheck `ST1019` | import の並びや空白などの整形、同じパッケージの別名による重複 import |
| コンテキスト | revive `context-as-argument`、staticcheck `SA1012`、govet `lostcancel` | `context.Context` より前に別の引数がある宣言、第1引数の Context に渡す `nil`、キャンセル関数の呼び忘れ |
| エラー処理 | errcheck、staticcheck `SA4006`、`SA5001` | 返されたエラーの無視、読む前に上書きした値、エラーを確認する前の `defer f.Close()` |
| エラーの判定 | govet `errorsas`、staticcheck `SA1032` | `errors.As` の不適切な第2引数、`errors.Is` の引数の取り違え |
| 変数と並行処理 | staticcheck `SA5000`、govet `copylocks` | nil の map への書き込み、ロックを含む値のコピー |
| テストと使用例 | govet `tests`、`testinggoroutine` | テスト関数のシグネチャや `Example` の参照先の誤り、テストが起動した別の goroutine からの `t.Fatal` など |
| 書式文字列 | govet `printf` | `fmt.Errorf` や `t.Errorf` などの書式指定と引数の不一致 |

Context の引数順は [Go Style Decisions の Contexts](https://google.github.io/styleguide/go/decisions.html#contexts) に従います。revive は `context.Context` という表記を検査するため、別名で import すると見逃す場合があります。

スタイル検査が有効なときは、`clean-go check` が goimports の指摘を表示し、ファイルは変更しません。[import のグループ分け](https://google.github.io/styleguide/go/decisions.html#import-grouping) のうち、Protocol Buffers などプロジェクト固有の区分はレビューで確認します。

例えば、保存の失敗を別の goroutine で検出した場合、その場で `t.Fatal` を呼ぶと、テスト本体の処理が続いてしまいます。次の例では `Save(ctx context.Context, id int) error` の結果をテスト本体が受け取り、後続の検証に進めるかを判断します。

```go
func TestSave(t *testing.T) {
	ctx := t.Context()
	result := make(chan error, 1)
	go func() { result <- Save(ctx, 42) }()
	if err := <-result; err != nil {
		t.Fatalf("Save(42) = %v, want nil", err)
	}
}
```

並行実行がテストの目的に関係しない場合は、テスト本体から直接 `Save` を呼べます。

## レビューで判断すること

### 名前、パッケージの大きさ、import

- 呼び出し側から読んで、処理内容や取得する値が分かるか。`util.Parse` で何を解析するか分からないなら、`invoice.Parse` のように責務をパッケージ名に表します。テスト用の代替実装が複数あれば、`OutOfStock` など挙動で区別します。
- 利用者がいつも二つのパッケージを一緒に import していないか。分割のためだけに内部の型を公開しているなら、同じパッケージの別ファイルに置けないか検討します。
- import の別名から参照先を区別できるか。例えば注文のメッセージと RPC のクライアントを同じ場所で使うなら、`orderpb` と `ordergrpc` のように書き分けます。

### エラー処理とログ

- 注文が見つからないとき、呼び出し側はメッセージの文字列に頼らず判定できるか。infra で DB 固有のエラーを業務上のエラーに変換し、usecase が `errors.Is` で判定できるようにします。
- 原因を呼び出し側の判定に使わせるなら、`fmt.Errorf("load order %d: %w", id, err)` のように操作と識別子を補います。原因を API の契約に含めるかを決めてから `%w` を選びます。
- 同じエラーを各層で記録していないか。ログに個人情報が混じらないか。設定の不備は修正方法とともに CLI へ返し、一時的な通信障害でライブラリがプロセス全体を終了しないようにします。
- `_ = f.Close()` のように明示的に捨てたエラーは今回の errcheck の対象外です。書き込み先を閉じる段階でエラーが返った場合も成功扱いでよいか確認します。

### 公開 API の文書、引数、変数

- リソースを閉じる責任の所在や、並行して呼べる条件が `go doc` と使用例から分かるか。キャンセル時の戻り値や、判定できるエラーの種類も確認します。特に、読み取りに見えてキャッシュを更新する操作には注意します。
- 同じ型の引数が続き、順番を間違えやすくないか。頻繁に指定する項目は設定構造体のフィールドにまとめると、呼び出し側で名前を指定できます。大半の呼び出しで省略する項目が多ければ、可変長引数でオプションを渡す方法もあります。Context は設定に入れず、呼び出しごとに渡します。
- 条件分岐の中で `ctx, cancel := ...` と宣言し、分岐を抜けた後に元の `ctx` を使っていないか。短い範囲での意図的な再宣言もあるため、`govet` の `shadow` は一律には有効にしていません。
- ゼロ値で使える変数か。map は書き込み前に初期化し、必要な容量が分からない場合の事前確保は計測して判断します。チャネルを返すときは、受信専用の `<-chan` で足りるか確認します。

### CLI と文字列の組み立て

- 複数のサブコマンドで業務処理を共有できるか。引数の解釈と終了コードへの変換は CLI に置き、処理にはコマンドが受け取った Context を渡します。
- 短い連結は `+`、書式を指定する場合は `fmt.Sprintf`、繰り返し追記する場合は `strings.Builder` が読みやすいか検討します。出力先が `io.Writer` なら `fmt.Fprintf` で直接書けます。

### テスト

- 失敗した入力、実際の結果、期待値がテスト本体で分かるか。表形式のテストでは、同じ型の値が並ぶときにフィールド名を付けます。準備に失敗したら `t.Fatal`、独立した比較を続けられるなら `t.Error` を選びます。
- 準備は必要なテストだけで行い、`t.Helper` と `t.Cleanup` を使って失敗箇所と後始末を明確にします。特定のテストだけを実行しても、結果が変わらないか確かめます。
- 保存先を差し替えても同じ契約を守れるか。共通の受け入れテストで各実装に同じ入力を渡します。HTTP の結合テストでは、本番用クライアントと `httptest.Server` をつないで、送受信の変換も検証します。

### グローバルな状態と interface

- 同じプロセスで二つの店舗を動かしたとき、片方の接続先や時計を変えても、もう片方の動作が変わらないか。接続先や時計はインスタンスごとに渡し、テスト間で共有する変数の書き換えを避けます。特定の層で変数の宣言自体を制限する場合は [`forbidGlobals`](purity.ja.md) を使えます。
- usecase が在庫数を読むだけなら、必要なメソッドだけを持つ interface を usecase に定義できるか。infra の全操作を写す必要があるか見直します。実装を差し替える理由がなく、既存の具体型や標準の interface で足りる場合は、それを使います。
- 実装を返す側は、具体型を公開しても問題がないか。呼び出しごとに実装を選ぶなどの理由で interface を返すなら、各実装が守るべき振る舞いを文書とテストに残します。

## 出典とライセンス

このガイドでは、Google の [Go Style Best Practices](https://google.github.io/styleguide/go/best-practices.html) と [Go Style Decisions](https://google.github.io/styleguide/go/decisions.html) から推奨事項を選んで要約し、lint の検査項目とレビュー時の質問にまとめました。日本語版はその内容を翻訳したものです。原文と、それをもとにまとめた解説には [クリエイティブ・コモンズ 表示 3.0 非移植](https://creativecommons.org/licenses/by/3.0/) が適用されます。

[Google のライセンス表記](https://google.github.io/styleguide/)によると、Google のガイドに掲載されたコード例は [Apache License 2.0](https://www.apache.org/licenses/LICENSE-2.0) の対象です。このページの設定例と Go のコード例は clean-go 用に作成しました。これらの例と clean-go 本体には [MIT ライセンス](../LICENSE) が適用されます。Google がこのプロジェクトを推奨していることを示すものではありません。

[ガイド一覧](README.ja.md)
