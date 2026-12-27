# Check Go files across build variants

[日本語](source.ja.md)

An import used only on Windows can go unnoticed in a Linux build. Add `source` to `.clean-go.json` to check direct imports across platforms, keep SQL in storage code or require explanations for directives. Choose any of these checks. Omit `source` to skip the scan.

## Example

In this shop, `internal/orders/store` imports `internal/orders`. One maintenance file still contains `"VACUUM"` while the team moves SQL into storage. Run `clean-go check` from the module root with this configuration. clean-go checks these rules itself, so they do not appear in the golangci-lint output of `clean-go config`.

```json
{
  "module": "example.com/shop",
  "googleStyle": false,
  "generalLint": false,
  "layers": {
    "orders": {"exactDirs": ["internal/orders"]},
    "storage": {"dirs": ["internal/orders/store"], "allow": ["orders"]},
    "app": {"dirs": ["internal/app"], "allow": ["orders", "storage"]}
  },
  "source": {
    "packageRoot": "internal",
    "packages": {"orders": [], "orders/store": ["orders"]},
    "openPackages": ["app"],
    "sqlLayers": ["storage"],
    "sqlExceptions": ["internal/app/maintenance.go"],
    "requireReasons": ["declscope:shared", "declscope:ignore"]
  }
}
```

## Keep import permissions up to date

`packageRoot` is relative to `go.mod`. Under it, list every production package in `packages` or `openPackages`. Use exact directory names relative to `packageRoot` on both sides of each rule. Use `.` for the root itself.

- The empty list prevents `orders` from importing any other package under `internal`. The rule leaves imports such as `time` outside this tree unrestricted.
- If `orders/store` stops importing `orders` in production code, clean-go flags the unused permission. Remove it from the list.
- `app` can wire the packages together. `openPackages` skips only the outgoing import list for that package. [Layer rules](configuration.md) still apply.

## Keep SQL in allowed layers

`sqlLayers` names the layers allowed to contain SQL in production Go files anywhere in the module. Move a query such as `"SELECT id FROM orders"` from `internal/orders` to `internal/orders/store`. For a temporary exception, list the exact file relative to `go.mod` in `sqlExceptions`. Remove the entry when the file or its last SQL statement goes away.

The check recognizes common SQL prefixes in string literals and concatenations of literals. It skips comments and struct tags. It can mistake prose for SQL and cannot reconstruct runtime queries or read external SQL files.

## Explain directives

List exact directive names without the first `//` in `requireReasons`. Add a second `//` and an explanation on the same line.

```go
//declscope:shared // Both order handlers use the same timeout.
```

A reason needs at least one Unicode letter. Arguments and numbers alone do not count. clean-go never executes commands from comments. Reviewers decide whether the reason makes sense. The [core build](development.md) supports package and SQL checks and rejects `requireReasons`.

## Check architecture rules in selected builds

Add `buildVariants` at the top level of `.clean-go.json`. It works independently of `source`. For example, on Linux/amd64 with cgo off and no custom tags, run `clean-go check` with these settings to check two additional builds.

```json
{
  "module": "example.org/shop",
  "googleStyle": false,
  "generalLint": false,
  "layers": {
    "domain": {"dirs":["domain"], "allow":["shared"], "denyPackages":["example.org/shop/db"], "denyTypes":["example.org/shop/db"]},
    "shared": {"dirs":["shared"], "allow":["db"]},
    "db": {"dirs":["db"]}
  },
  "buildVariants": [
    {"goos":"windows", "goarch":"amd64"},
    {"goos":"linux", "goarch":"amd64", "buildTags":["licensed"]}
  ]
}
```

Suppose `domain.Save` takes a `shared.Text`. The following examples show why the same declaration needs to be inspected more than once.

| Build | Selected code | Result |
| --- | --- | --- |
| Linux without tags | `type Text = string` | Neither rule fires |
| Windows/amd64 | `shared/db_windows_amd64.go` imports `db` and declares `type Text = db.Text` | Both `domain → shared → db` and the type in `Save` violate the rules |
| Linux with `licensed` | `shared` imports `db` only in a file guarded by `//go:build linux && licensed`. The alias stays `string`. | Only the dependency path violates the rules |

Now suppose only `use_linux.go` imports `shared` from `domain`, and only `db_windows.go` imports `db` from `shared`. Neither build contains the whole path. Combining edges would produce a false alarm. Each build gets its own graph, shortest paths and compiler exports.

- Specify `goos` and `goarch` from `go tool dist list -json`. Each entry defaults to `cgo: false` and no custom tags. Its tags replace both the top-level tags and those from `GOFLAGS`. Other flags still apply. A cgo build may require a target C compiler and libraries.
- In CI, list only the combinations you ship that the active build misses. clean-go validates the OS, architecture and cgo combination for the active build and every entry against Go's supported targets. For N entries it runs N additional sequential `go list -deps` calls for the graphs. These calls use `-compiled -export` only for [type rules](contracts.md). Reuse Go's build cache.
- [Prohibited functions and globals](purity.md) require one extra golangci-lint run per applicable build. The example above needs none. The source scan runs once. Project lint, standard linters, Google Go Style and depguard run only for the active build.
- The active build keeps its original diagnostics. Additional builds include the platform, cgo and sorted tags in the rule and [baseline](baseline.md). Duplicate entries are rejected. Repeating the active build as an entry counts it separately. Keep the same active settings and list in CI and when generating a baseline.
- Unsupported targets, empty builds and loading or type errors stop the check with exit code 2. No partial baseline is written to stdout. Unlisted combinations, tests and runtime behavior are outside these graph and type checks. No cross-compiled binary is executed.

## Scope and results

The scan includes generated Go files and ignores platform and build tags. It skips filenames starting with `.` or `_`, symbolic links, nested modules, hidden directories, `vendor`, `dist` and `node_modules`. Only the directive check includes `_test.go`. By default, dependency paths and type checks use the active build.

Without a [baseline](baseline.md), `clean-go check` returns exit code 1 for any finding, including unused permissions and exceptions. With a baseline, only new findings trigger this code. Invalid settings or a failure to parse a file return exit code 2.

The SQL matcher adapts [s4na’s archlint in Kifu](https://github.com/s4na/kifu/tree/402f751487c8ba318a08376de287c72f747502cf/backend/internal/archlint) ([MIT license](https://github.com/s4na/kifu/blob/402f751487c8ba318a08376de287c72f747502cf/LICENSE)). clean-go uses configured layer names and tracks unused file exceptions.

[All guides](README.md)
