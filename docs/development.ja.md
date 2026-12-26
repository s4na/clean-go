# clean-go の開発に参加する

[English](development.md)

## 開発時の検証

文書とライセンスだけの変更を除き、PRの作成・更新時に [GitHub Actions](../.github/workflows/check.yml) が `ubuntu-slim` で次の4組を並列に実行します。手元でもリポジトリのルートで同じ検査項目を確認できます。

- `go` では `gofmt -l .` の出力が空であることを確認し、`go test ./...`、`go vet ./...`、`go build ./...` を実行します。コア版のテストと依存先も確認します。
- `lint` では `golangci-lint run ./...` で本体を検査します。`bash scripts/test-release-version.sh` で一時的な Git リポジトリを作り、リリース番号の決め方を検証します。`sh scripts/smoke.sh diagnostics` で間接依存とエラー時の挙動も確認します。
- `example` では `(cd testdata/shop && go test -gcflags='std=-N -l -dwarf=false' ./...)` を実行します。初回ビルドを短縮するため、Go 標準ライブラリの最適化、インライン化、デバッグ情報の生成を省きます。サンプル本体とテストには通常のコンパイラ設定を使います。
- `sample` では `CGO_ENABLED=0 GOFLAGS='"-gcflags=all=-N -l -dwarf=false"' sh scripts/smoke.sh shop` で在庫サンプルを一時ディレクトリにコピーし、CLI の動作を確認します。このジョブでは、すべてのパッケージでデバッグ情報の生成を省きます。

手元で CLI の検査をまとめて実行するには `sh scripts/smoke.sh` を使います。

依存経路の判定を変更したときは、[Lean の証明と Go の照合手順](../proofs/README.ja.md)に従って `go run ./proofs` を実行できます。Lean はこの照合でのみ使います。

[ミューテーションテスト](../scripts/mutation/README.ja.md)では、`go run ./scripts/mutation` で判定を一つずつ変更し、対応するテストが意図した理由で失敗するかを確認できます。対象の一覧は `go run ./scripts/mutation -list` で表示します。

## 設計検査だけのコア版をビルドする

通常版では Google Go Style と通常の lint が既定で有効です。実行時に省く場合は `googleStyle` と `generalLint` を `false` にします。追加機能のパッケージを実行ファイルから外す場合は、リポジトリのルートで次のコマンドを実行します。

```sh
go build -tags clean_go_core -o clean-go-core .
go test -tags clean_go_core .
go list -deps -tags clean_go_core .
```

依存先の一覧に `internal/optional/` 配下のパッケージが含まれないことを確認します。コア版も設計検査に golangci-lint を使います。`init` は両方の設定に `false` を書き込みます。既存の設定ファイルでも両方に `false` を明記してください。指定した検査が黙って省かれるのを防ぐため、コア版では `config --style` や[指示コメントの検査](source.ja.md)を指定するとエラーになります。

追加機能のライブラリは CLI の `extras.go` で組み込みます。層とパッケージの検査は、Google のスタイル、プロジェクト独自の lint 設定、コメントの規約に依存させません。

## GitHub で公開する

PR のマージを含め、`main` に push するたびに[公開ワークフロー](../.github/workflows/release.yml)が動きます。複数のコミットをまとめて push すると、最後のコミットを1回だけ公開します。初回は `v0.1.0` です。次回からは、正式版のタグのうち最も大きいバージョンのパッチ番号を1ずつ増やします。プレリリースのタグは無視し、最新の正式版に含まれるコミットは再公開しません。

公開前に CLI をインストールし、在庫サンプルで `init` を実行します。Markdown またはライセンスだけを変更した場合はこの検査を省きます。リポジトリへの書き込み権限は公開ジョブだけに付与します。`gh release create` に push されたコミットの SHA を指定して、[リリースノートとソースコード](https://github.com/s4na/clean-go/releases)を公開します。[インストール](getting-started.ja.md)の際に Go が CLI をビルドします。

一時的なエラーで失敗した場合は、最新のタグを取得し直すため、ワークフロー全体を再実行します。履歴が分岐していたら、最新のタグと `main` の履歴を確認してください。公開済みのタグは移動しません。

## 英語版と日本語版を同期する

`README.md` と `README.ja.md` の対応する節を同じ PR で更新してください。言語切り替えリンク、見出しの階層、コードブロックの例をそろえ、コミット前に `sh scripts/check-readmes.sh` を実行します。[README の検査](../.github/workflows/readmes.yml)では、`PLAN.md`、`REQUEST.md`、`docs/` のガイドと `proofs/`、`scripts/mutation/` の README も含めて PR 全体を比較します。訳の意味が一致するかはレビューで確認してください。

[ガイド一覧](README.ja.md)
