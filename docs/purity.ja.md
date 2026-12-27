# 時刻や外部の状態に依存する処理を層ごとに制限する

[English](purity.md)

例えば、注文の期限を判定するたびに domain で現在時刻を取得すると、同じ注文を渡しても検査する時刻によって結果が変わります。時刻を引数で受け取るようにすると、期限の直前や直後をテストできます。

```go
func Expired(deadline, now time.Time) bool {
	return !now.Before(deadline)
}
```

## 設定例

`.clean-go.json` の `layers` で、対象の層に `forbid` と `forbidGlobals` を指定します。両方とも任意です。次の例では domain が現在時刻を取得すると違反になります。infra での時刻の取得は許可しています。

```json
{
  "module": "example.com/orders",
  "layers": {
    "domain": {
      "dirs": ["internal/domain"],
      "allow": [],
      "forbid": ["time.Now", "math/rand/v2.IntN", "os.Getenv", "os.ReadFile"],
      "forbidGlobals": true
    },
    "infra": {
      "dirs": ["internal/infra"],
      "allow": ["domain"],
      "forbid": ["os.Getenv"]
    }
  }
}
```

`clean-go check` は指定したディレクトリとその配下を検査します。`.` だけはモジュール直下のファイルに限ります。`clean-go config` で生成された golangci-lint の設定を確認できます。

## 追加のビルド条件で検査する

[`buildVariants`](source.ja.md) を使うと、上のルールを追加条件にも適用します。例えば `internal/domain/clock_windows.go` だけに `var Clock = time.Now` がある場合、Windows を追加すると禁止関数の参照とグローバル変数の2件が見つかります。通常版とコア版の両方で動作します。

- `forbid` を設定した層のパッケージが対象の関数のパッケージを直接 import する場合か、`forbidGlobals` を設定した層のパッケージが選ばれた場合に限り、追加の lint を実行します。両方に該当しても1回です。
- 対象は通常の設計用 lint と同じく `./...` の本番コードです。追加条件では `forbidigo` と `gochecknoglobals` のうち設定したものだけを使います。リンターによる型情報の読み込みが発生する場合があります。
- 追加条件ごとに指摘を区別します。更新後に初めて見つかった違反は、[ベースライン](baseline.ja.md)を更新する前に確認してください。型エラーで検査できない場合は終了コード 2 で停止します。

## 関数を指定する

`forbid` の要素は `import パス.関数名` の形式で書きます。例えば、コードで `import r "math/rand/v2"` と書いた場合も、指定する名前は `math/rand/v2.IntN` です。大文字と小文字を区別します。未対応の名前や正規表現を指定すると、設定エラーになります。

| import パス | 選べる関数名 |
| --- | --- |
| `time` | After, AfterFunc, NewTicker, NewTimer, Now, Since, Sleep, Tick, Until |
| `math/rand` | ExpFloat64, Float32, Float64, Int, Int31, Int31n, Int63, Int63n, Intn, NormFloat64, Perm, Read, Seed, Shuffle, Uint32, Uint64 |
| `math/rand/v2` | ExpFloat64, Float32, Float64, Int, Int32, Int32N, Int64, Int64N, IntN, N, NormFloat64, Perm, Shuffle, Uint, Uint32, Uint32N, Uint64, Uint64N, UintN |
| `crypto/rand` | Int, Prime, Read, Text |
| `os` の環境変数操作 | Clearenv, Environ, ExpandEnv, Getenv, LookupEnv, Setenv, Unsetenv |
| `os` のファイル操作など | Chdir, Chmod, Chown, Chtimes, CopyFS, Create, CreateTemp, DirFS, Getwd, Lchown, Link, Lstat, Mkdir, MkdirAll, MkdirTemp, Open, OpenFile, OpenInRoot, OpenRoot, ReadDir, ReadFile, Readlink, Remove, RemoveAll, Rename, Stat, Symlink, TempDir, Truncate, UserCacheDir, UserConfigDir, UserHomeDir, WriteFile |
| `io/ioutil` | ReadDir, ReadFile, TempDir, TempFile, WriteFile |

`forbidigo` は Go の型情報を使って、指定した関数への参照を調べます。`time.Now()` の呼び出しも `clock := time.Now` という代入も対象です。別パッケージの同名関数や、引数で渡された乱数生成器のメソッドは対象外です。

別の層の関数を経由した呼び出しや、すべての副作用を検出できるわけではありません。例えば `os` への依存自体を禁止する場合は、その層の `denyPackages` に `os` を追加します。

## グローバル変数を制限する

`forbidGlobals` を `true` にすると、`gochecknoglobals` がパッケージ直下の変数宣言を検査します。例えば `var cache = map[string]int{}` は違反です。状態を持つ必要がある場合は、構造体のフィールドに移し、利用する側がインスタンスを渡すようにします。

関数内の変数や定数は対象外です。リンターの仕様に従い、`Err` または `err` で始まり `error` を実装する変数、`regexp.MustCompile` で初期化した変数、`//go:embed` の対象、`version`、`_` なども除外されます。

[ガイド一覧](README.ja.md)
