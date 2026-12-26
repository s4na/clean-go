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

## Scope and results

The scan includes generated Go files and ignores platform and build tags. It skips filenames starting with `.` or `_`, symbolic links, nested modules, hidden directories, `vendor`, `dist` and `node_modules`. Only the directive check includes `_test.go`. Dependency paths and type checks still use the current build.

Without a [baseline](baseline.md), `clean-go check` returns exit code 1 for any finding, including unused permissions and exceptions. With a baseline, only new findings trigger this code. Invalid settings or a failure to parse a file return exit code 2.

The SQL matcher adapts [s4na’s archlint in Kifu](https://github.com/s4na/kifu/tree/402f751487c8ba318a08376de287c72f747502cf/backend/internal/archlint) ([MIT license](https://github.com/s4na/kifu/blob/402f751487c8ba318a08376de287c72f747502cf/LICENSE)). clean-go uses configured layer names and tracks unused file exceptions.

[All guides](README.md)
