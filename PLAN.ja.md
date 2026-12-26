# clean-go の実装計画

[English](PLAN.md)

Go のクリーンアーキテクチャで、どの層からどの層に依存できるかを CI で検査する。利用者はプロジェクトの構成を一度設定し、以降はローカルでも CI でも `clean-go check` を実行する。

第1〜6節には初回リリースまでの内容を、第7節にはその後に追加した検査を記載する。作業方針は [AGENTS.md](AGENTS.md) を参照する。

## 1. 最小の構成で直接依存の違反を検出する

- [x] Go モジュール `github.com/s4na/clean-go` と CLI を作り、サポートする Go と golangci-lint v2 のバージョンを決める。CI では検証したバージョンを固定する。
- [x] `clean-go init` で対象の `go.mod` を読み、`.clean-go.json` に層とディレクトリの対応、許可する依存先、禁止する経路を書き出す。既存ファイルは上書きしない。
- [x] `clean-go check` でサンプルの正常例を通し、`domain` に `outbound` の import を一つ加えると該当行で失敗することを確認する。最初の実装 PR では、この例に必要な範囲の設定生成までを含める。

初期設定では、同じ層の中での import を許可する。別の層への直接 import は次の表に従う。これは変更可能な初期値で、表の対象は同じ Go モジュール内のパッケージとする。

| 層 | ディレクトリの例 | 直接 import できる別の層 |
| --- | --- | --- |
| domain | `internal/domain` | なし |
| usecase | `internal/usecase` | domain |
| inbound | `internal/adapter/inbound`、`internal/handler` | usecase |
| outbound | `internal/adapter/outbound`、`internal/infra` | usecase、domain |
| cmd | `cmd` | inbound、outbound、usecase、domain |

## 2. golangci-lint の設定を自動生成する

- [x] 層の定義から `depguard` のルールを生成する。直下と子ディレクトリを検査し、`domain` と `domain2` を区別する。
- [x] 初期設定では domain と usecase から `database/sql` と `net/http` およびその配下への依存を禁止する。標準ライブラリの一括許可で禁止が無効にならないことをテストする。
- [x] 必要なプロジェクトでは domain の `time.Now` を `forbidigo` で禁止できるようにする。別名で import しても検出し、`time.Time` は許可する。
- [x] `clean-go config` で生成した設定を標準出力に出す。`check` でも同じ生成処理を使い、一時ファイルを `golangci-lint run -c` に渡す。設定内のパスは対象モジュールを基準に解決し、終了時に一時ファイルを片付ける。
- [x] `generalLint` が有効なら、既存の golangci-lint 設定で別途検査する。設定がなければ標準の検査を含める。無効なら既存設定の探索も標準の検査も省く。有効な検査で違反があれば失敗させる。既存設定で自動修正が有効でも、`--fix=false` を指定してソースと設定が変わらないことを確かめる。
- [x] 生成した設定を `golangci-lint config verify -c <file>` と実際の `run` で検証する。既存設定だけで見つかる違反と、生成した設定だけで見つかる違反をそれぞれ用意する。

## 3. 設計ルール自体を検証する

- [x] 対象パッケージを必ず一つの層に割り当てる。未分類、複数の層への一致、未知の層名や設定キーはエラーにし、問題のパスや項目名を表示する。
- [x] 「直接 import できる層」と「間接的にも依存してはいけない層」を別々に指定できるようにする。初期設定では domain と usecase から outbound への経路を禁止する。
- [x] 許可された依存をたどり、禁止した層に到達する経路と、異なる層をまたぐ循環を検出する。実装に該当する import がまだなくても、矛盾した設定は拒否する。
- [x] テスト用に domain、shared、infra の 3 層を定義し、domain から infra への経路を禁止する。`domain → shared` と `shared → infra` だけを許可すると、反例として経路全体が表示されることを確かめる。片方の許可を取り消すと通ることも確認する。
- [x] 3 層の間で許可する直接依存の組み合わせ全 64 通りを試す。経路と循環を列挙して求めた期待値と検証処理の判定が一致することを確かめる。

## 4. 実際のコードから間接依存を見つける

- [x] `go list -deps -json ./...` の `Imports` からパッケージごとの依存グラフを作る。層の分類には対象モジュールのパッケージを使い、外部パッケージを経由する禁止経路も調べる。
- [x] テスト用に shared 層を追加し、domain から shared への依存と、shared から `database/sql` への直接 import を許可する。domain から SQL への依存を禁止すると、最短の違反経路 `domain → shared → database/sql` が表示されることを確認する。
- [x] `usecase` が定義した interface を `outbound` が実装し、`cmd` で組み立てる例は通す。実行時に DB が呼ばれることと、ソースコード上の依存方向を区別する。
- [x] 初版は Go モジュール一つを対象にする。OS、CPU、ビルドタグをそろえて検査し、テスト用コード、生成コード、別モジュールの扱いを明記する。対象が空の場合や読み込みに失敗した場合は成功扱いにしない。

## 5. CI で結果を再現できるようにする

- [x] 終了コードは `0` を成功、`1` を設計や lint の違反、`2` を設定不備や実行失敗とする。golangci-lint が未導入の場合や非対応のバージョンの場合も区別できるメッセージを出す。
- [x] 間接依存の診断にルール名、対象パッケージ、違反経路、修正例を含める。複数の最短経路があれば辞書順で選び、同じ入力で診断の順序が変わらないことをテストする。
- [x] `testdata` に正常例と違反例を置く。ビルドタグの切り替え、設定の再生成、既存ファイルの保護、ツールの異常終了も CLI 経由で検査する。
- [x] GitHub Actions で整形、単体テスト、`go vet`、ビルド、golangci-lint、サンプルを使った一連の操作を検証する。

### 実務で使うための追加検査

- [x] [ディレクトリと import パスの完全一致](docs/configuration.ja.md#親と子のパッケージを別の層に割り当てる)を使い、親パッケージと配下の実装を別の層に分ける。旧版だけを禁止して後継版を許可する。
- [x] [層ごとの制限](docs/purity.ja.md)で時刻、乱数、環境変数、ファイル操作、グローバル変数の使用を検査する。
- [x] [機能の公開範囲](docs/features.ja.md)を定義し、機能の外から非公開パッケージに直接依存する箇所を検出する。
- [x] [型の受け渡しと依存の組み立て](docs/contracts.ja.md)で、DB 型の露出、interface の定義元、具象型の生成場所を検査する。
- [x] [共有する interface の例外](docs/contracts.ja.md#一つの-interface-だけを共有する)をパッケージ名と型名で指定し、同じパッケージのほかの interface は引き続き検査する。
- [x] [Google Go Style](docs/google-go.ja.md) の検査と通常の lint は設定を省略しても既定で有効にする。`check` と `baseline` で[設定の組み合わせ](docs/configuration.ja.md#lint-の設定)を4通りとも検証する。設計ルールは常に適用し、コードレビューで確認する項目を整理する。
- [x] [ベースライン](docs/baseline.ja.md)を使って、新しい違反と既存の違反を区別する。
- [x] [Lean の証明](proofs/README.ja.md)を検査し、3層の全64通りと4頂点の全4,096通りで Go と照合する。
- [x] [ミューテーションテスト](scripts/mutation/README.ja.md)で判定を変え、登録した29件をすべて検出する。

## 6. 初回リリースの完了条件

- [x] [README](README.ja.md) にインストール方法と最初の検査の例を簡潔にまとめる。最小の設定例、既存プロジェクトへの導入手順、CI の例、エラーの直し方は[ドキュメント一覧](docs/README.ja.md)から参照できるようにする。
- [x] README と[導入ガイド](docs/getting-started.ja.md)に沿って、新規と既存のプロジェクトで `init` と `check` を実行し、違反の追加、検出、修正、成功を再現する。既存の設定に差分が出ないことを確認する。
- [x] 検証の限界を明記する。依存グラフの検査だけでは、責務の妥当性や、すべての実行経路で認可処理を通ることまでは保証できない。
- [x] Go 標準ライブラリと golangci-lint だけで利用できることを確認する。本体のビルドに不要な依存が入っていないか、`go list -m all` で確認する。
- [x] 対応バージョンと既知の制約を明記して [v0.1.0](https://github.com/s4na/clean-go/releases/tag/v0.1.0) を公開した。`go install github.com/s4na/clean-go@v0.1.0` でインストールし、`clean-go --version` でバージョンを確認した。[在庫サンプル](testdata/shop)で検査に成功し、禁止した import を追加すると失敗し、取り除くと再び成功した。

## 7. 初回リリース後に追加した検査

- [x] [二つのディレクトリ構成](docs/boundaries.ja.md)を CLI で検証した。ユースケースが HTTP に依存する原因となる構造体タグと、使用するメソッドを絞れる interface 引数を検出した。タグを移し、引数の型を絞ると指摘が解消することも確認した。
- [x] 値が空のタグを見逃す変更と、別の関数に渡す interface も絞れると誤判定する変更をミューテーションテストに追加し、全31件を検出した。
