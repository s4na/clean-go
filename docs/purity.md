# Limit access to time and external state by layer

[日本語](purity.ja.md)

When the domain layer reads the clock to check an order's expiration, the result depends on when the code runs. Passing in the current time lets you test the moments just before and after the deadline.

```go
func Expired(deadline, now time.Time) bool {
	return !now.Before(deadline)
}
```

## Example configuration

Set `forbid` and `forbidGlobals` on individual layers under `layers` in `.clean-go.json`. Both settings are optional. In this example, reading the current time is a violation in domain and allowed in infra.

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

`clean-go check` inspects the specified directories and their descendants. The special path `.` covers only files at the module root. To inspect the generated golangci-lint configuration, run `clean-go config`.

## Check additional builds

[`buildVariants`](source.md) applies the same rules to additional builds. Suppose only `internal/domain/clock_windows.go` declares `var Clock = time.Now`. Adding Windows exposes two violations, a prohibited function reference and a global variable. Both the regular and core binaries check these rules.

- An additional lint run needs either a direct import of the prohibited function's package in a layer with `forbid`, or a selected package in a layer with `forbidGlobals`. Even if both apply, the build needs just one run.
- As with the active architecture lint run, the scope is production code in `./...`. Only the configured subset of `forbidigo` and `gochecknoglobals` runs on additional builds. The linters may load type information.
- Findings are distinct per additional build. Review newly detected violations before updating the [baseline](baseline.md). A type error that prevents the check stops the command with exit code 2.

## Specify functions

Use the form `import/path.Function` for each entry in `forbid`. For instance, use `math/rand/v2.IntN` even if the code declares `import r "math/rand/v2"`. Names are case-sensitive. Unsupported names and regular expressions cause configuration errors.

| Import path | Supported functions |
| --- | --- |
| `time` | After, AfterFunc, NewTicker, NewTimer, Now, Since, Sleep, Tick, Until |
| `math/rand` | ExpFloat64, Float32, Float64, Int, Int31, Int31n, Int63, Int63n, Intn, NormFloat64, Perm, Read, Seed, Shuffle, Uint32, Uint64 |
| `math/rand/v2` | ExpFloat64, Float32, Float64, Int, Int32, Int32N, Int64, Int64N, IntN, N, NormFloat64, Perm, Shuffle, Uint, Uint32, Uint32N, Uint64, Uint64N, UintN |
| `crypto/rand` | Int, Prime, Read, Text |
| `os` environment functions | Clearenv, Environ, ExpandEnv, Getenv, LookupEnv, Setenv, Unsetenv |
| `os` file and directory functions | Chdir, Chmod, Chown, Chtimes, CopyFS, Create, CreateTemp, DirFS, Getwd, Lchown, Link, Lstat, Mkdir, MkdirAll, MkdirTemp, Open, OpenFile, OpenInRoot, OpenRoot, ReadDir, ReadFile, Readlink, Remove, RemoveAll, Rename, Stat, Symlink, TempDir, Truncate, UserCacheDir, UserConfigDir, UserHomeDir, WriteFile |
| `io/ioutil` | ReadDir, ReadFile, TempDir, TempFile, WriteFile |

`forbidigo` uses Go type information to identify references to these functions. It checks calls such as `time.Now()` and assignments such as `clock := time.Now`. It ignores functions with the same name in other packages and methods on a random number generator passed as an argument.

The check can miss calls through other layers and cannot detect every side effect. To prohibit a dependency on `os` altogether, for example, add `os` to that layer's `denyPackages` list.

## Restrict global variables

Set `forbidGlobals` to `true` to have `gochecknoglobals` inspect package-level variable declarations. For example, `var cache = map[string]int{}` is a violation. When code needs state, store it in a struct field and pass the instance in from the caller.

Local variables and constants are outside the scope of this check. The linter also exempts variables whose names start with `Err` or `err` and whose types implement `error`, variables initialized with `regexp.MustCompile`, targets of `//go:embed`, `version`, and `_`, among others.

[All guides](README.md)
