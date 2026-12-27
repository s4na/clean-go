# Lean で依存のルールを証明し、Go の実装と照合する

[English](README.md)

例えば、`domain → shared` と `shared → infra` を許可しながら、`domain` から `infra` への依存を禁止すると、実際のコードに import がなくても設計に矛盾があります。ここでは、こうした経路を判定する仕様を Lean で証明します。Go の実装については、小さなグラフを全通り生成して仕様と結果を照合します。

## 手元で実行する

Lean 4.20.0 の `lean` と Go を `PATH` に追加し、リポジトリのルートで実行します。Lean の標準ライブラリだけを使います。clean-go の利用や通常の Go のテストに Lean は不要です。

```sh
lean --version
go run ./proofs
```

[照合プログラム](compare.go) は各ファイルの証明を検査し、その場で仕様を実行します。結果が一致すると次のように表示します。

```text
proofs/Design.lean: 64 graphs agree
proofs/Shortest.lean: 4096 graphs agree
proofs/Shortest.lean variants: 64 graphs agree
```

個別のグラフの結果は次のコマンドで確認できます。警告もエラーとして扱うため、未完の証明が残っていると検査に失敗します。

```sh
lean -DwarningAsError=true --run proofs/Design.lean
lean -DwarningAsError=true --run proofs/Shortest.lean
lean -DwarningAsError=true --run proofs/Shortest.lean variants
```

## 層の設計とパッケージの依存

[Design.lean](Design.lean) では、同じ層内の import を認め、異なる層の間にだけ `allow` の辺を張ります。経路は少なくとも1本の辺を通るものとします。

- `reach_iff` と `valid_iff` は、全ての層を列挙すると、設計の判定が次の3条件と一致することを示します。自分の層を禁止していないこと、層間の依存が循環しないこと、許可された依存をたどって禁止先に届かないことです。
- `project` と `noForbiddenPath` は、有効な設計で、全パッケージがそれぞれ一つの層に属し、全ての層間 import が `allow` に従えば、`denyLayers` で禁止した層には到達できないことを示します。同じ層内で何回 import をたどっても成立します。

層を割り当てていない外部パッケージを通る経路には、この証明を適用できません。そのため、clean-go は実際の import も検査します。

[ValidateDesign](../internal/policy/design.go) との照合では、`domain`、`shared`、`infra` の間の6本の辺について、全64通りを調べます。各行はグラフの番号、禁止なしで設計が有効か、`domain → infra` を禁止しても有効かを順に表します。冒頭の例は `9 true false` です。

## 違反までの最短経路

[Shortest.lean](Shortest.lean) では、禁止対象に届くまでの import の回数を距離とします。出発点自体が禁止対象に一致しても、違反の判定では少なくとも1回は import をたどります。

- `within_iff` と `firstHop_none` は、指定した距離以内に経路が存在するかを判定できることを示します。
- `firstHop_spec` は、返した最初の依存先から実際に禁止対象に届き、その経路が最短であることを示します。最短経路が複数あれば、依存先の一覧で先に現れるものを選びます。
- `finite_none` は、出発点が禁止対象に含まれない有限グラフでは、頂点数から1を引いた距離まで探索すれば、到達できるかどうかが確定することを示します。循環があっても、最短経路は同じ頂点を二度通りません。最初の1辺は別に調べるため、4頂点なら残りの探索範囲は2辺です。

[Graph.Violations](../internal/packages/paths.go) との照合では、`0` から `3` までの4頂点で、自己辺を除く12本の辺の全4,096通りを調べます。依存先は昇順です。各行はグラフの番号、`0` から `3` までの距離、最初の依存先を表します。到達不能なら後ろの2項目は `-1 -1` です。

さらに各グラフで、`0` から `3/v3` への直接の import を追加し、`denyExactPackages` の判定を照合します。`3/v3` は何も import しないため、`3` までの距離と最初の依存先は変わりません。

どちらのグラフも、出発点ごとに上記の頂点順で自分以外の行き先を並べ、辺の有無を番号の下位ビットから順に割り当てます。証明の対象は Lean の仕様です。Go のコード全体、設定の読み込み、パッケージの分類、診断文の正しさは証明の対象外です。

## ビルド条件を分けて判定する

[Shortest.lean](Shortest.lean) の `allClear_iff` は、選択したビルドごとに `finite_none` を適用します。頂点一覧がグラフ全体を含み、出発点が禁止対象の外にあるとします。検査で違反がないことと、全ビルドで禁止対象までの1辺以上の経路がなく、かつ型の違反もないことが同値だと示します。経路上のすべての辺は同じビルドに属します。

下位3ビットで最初のビルドの `0 → 1`、`1 → 2`、型違反の有無を順に表し、次の3ビットで2番目のビルドを表します。全64通りで [Results.Add](../internal/packages/variants.go) と Lean の違反の有無を照合します。番号17には違反がありません。辺を混ぜると長さ2の経路を誤検出することも、Lean の二つの例で確認します。

証明には型違反の有無を入力として渡します。Go のファイル選択、コンパイラ、型の解決、CLI、ベースラインは証明の対象外です。実際のファイル選択と型別名は [Go のテスト](../internal/packages/variants_test.go)で検査します。選択していないビルドについては保証しません。
