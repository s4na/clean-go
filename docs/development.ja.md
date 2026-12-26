# clean-go の開発に参加する

[English](development.md)

## 開発時の検証

文書とライセンスだけの変更を除き、PRの作成・更新時に [GitHub Actions](../.github/workflows/check.yml) が `ubuntu-slim` で次の4組を並列に実行します。手元でもリポジトリのルートで同じ検査項目を確認できます。

- `go` では `gofmt -l .` の出力が空であることを確認し、`go test ./...`、`go vet ./...`、`go build ./...` を実行します。`sh scripts/smoke.sh diagnostics` で間接依存とエラー時の挙動も確認します。
- `lint` では `golangci-lint run ./...` で本体を検査します。
- `example` では `(cd testdata/shop && go test -gcflags='std=-N -l' ./...)` を実行します。初回ビルドを短縮するため、Go 標準ライブラリの最適化とインライン化を省きます。サンプル本体とテストには通常のコンパイラ設定を使います。
- `sample` では `sh scripts/smoke.sh shop` で在庫サンプルを一時ディレクトリにコピーし、CLI の動作を確認します。

手元で CLI の検査をまとめて実行するには `sh scripts/smoke.sh` を使います。

依存経路の判定を変更したときは、[Lean の証明と Go の照合手順](../proofs/README.ja.md)に従って `go run ./proofs` を実行できます。Lean はこの照合でのみ使います。

[ミューテーションテスト](../scripts/mutation/README.ja.md)では、`go run ./scripts/mutation` で判定を一つずつ変更し、対応するテストが意図した理由で失敗するかを確認できます。対象の一覧は `go run ./scripts/mutation -list` で表示します。

## 英語版と日本語版を同期する

`README.md` と `README.ja.md` の対応する節を同じ PR で更新してください。言語切り替えリンク、見出しの階層、コードブロックの例をそろえ、コミット前に `sh scripts/check-readmes.sh` を実行します。[README の検査](../.github/workflows/readmes.yml)では、`PLAN.md`、`REQUEST.md`、`docs/` のガイドと `proofs/`、`scripts/mutation/` の README も含めて PR 全体を比較します。訳の意味が一致するかはレビューで確認してください。

[ガイド一覧](README.ja.md)
