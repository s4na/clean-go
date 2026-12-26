# clean-go のガイド一覧

[English](README.md)

[初めての検査](../README.ja.md)から始めるか、目的に合ったガイドを選んでください。

## プロジェクトに導入する

- [インストールして、ディレクトリ構成を決めるか既存の構成に合わせる](getting-started.ja.md)
- [在庫確認のサンプルを動かし、違反を直す](shop.ja.md)
- [GitHub Actions でプルリクエストを検査する](ci.ja.md)
- [依存経路、終了コード、よくあるエラーの読み方を調べる](troubleshooting.ja.md)
- [ベースラインを使って新しい違反だけを報告する](baseline.ja.md)

## ルールを決める

- [層、lint、ビルドタグを設定する](configuration.ja.md)
- [送金とユーザー更新の例で、HTTP・業務ルール・DB の境界を設定する](boundaries.ja.md)
- [機能ごとに公開するパッケージを決める](features.ja.md)
- [ビルド条件を問わず import、SQL の配置、指示コメントを検査する](source.ja.md)
- [業務ルールから時計、ファイル、グローバル変数への依存を取り除く](purity.ja.md)
- [型、インターフェース、実装を組み立てる場所を検査する](contracts.ja.md)
- [Google Go Style の自動検査とコードレビューを組み合わせる](google-go.ja.md)

## clean-go を開発する

- [検査を実行し、翻訳を更新する](development.ja.md)
- [Go の実装と Lean の仕様を照合する](../proofs/README.ja.md)
- [判定を意図的に変え、テストが誤りを検出するか調べる](../scripts/mutation/README.ja.md)
- [実装計画を確認する](../PLAN.ja.md)
