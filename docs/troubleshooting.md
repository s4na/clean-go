# Understand a check result

[日本語](troubleshooting.ja.md)

```text
layers.domain.denyPackages[database/sql]: example.com/indirect/domain → example.com/indirect/shared → database/sql
```

## Read a dependency path

`check` follows imports in the packages Go loads, including paths through external modules. For each source package and rule, it reports one shortest path to a forbidden layer or package. It breaks ties by comparing import paths lexicographically.

In the [indirect dependency example](../testdata/indirect), the domain package uses a type from shared for a profile nickname. Running `clean-go check` there reveals the path shown at the top of this page.

To remove that dependency, represent the nickname with a domain type and move the SQL NULL conversion to the outbound layer. Running `GOFLAGS=-tags=external clean-go check` shows a path through `example.com/optional` in a separate module.

In the [inventory example](../testdata/shop), availability defines the inventory interface. Both stocksql and stockmem implement it. The cmd layer supplies the implementation, so availability never imports either package.

| Exit status | Meaning |
| --- | --- |
| 0 | All checks passed |
| 1 | Architecture or lint violation |
| 2 | Invalid configuration, missing or overlapping layer assignments, no packages to check, or a failure loading packages or running a tool |

## Troubleshooting

| Diagnostic | What to check |
| --- | --- |
| `clean-go` is missing or shows an older version | Run `command -v clean-go` to see which binary your shell finds. Follow the [installation steps](getting-started.md#installation) to put the Go bin directory first on `PATH`, then check `clean-go --version`. |
| `no matching layer` | Use `exactDirs` for the reported package alone or `dirs` for the whole subtree. |
| `multiple matching layers` | If a parent package belongs to a different layer than its children, [move the parent to `exactDirs`](configuration.md#assign-a-parent-package-and-its-children-to-different-layers). |
| `cycle in allowed layers` | Review `allow` along the reported path. Consider defining an interface in the calling package. |
| `depguard` | Check the import on the reported line. Move database-specific conversions to the outbound layer. |
| `forbidigo` | Have the caller supply the current time. |
| `unsupported active build` or `unsupported build` | Compare `go env GOOS GOARCH CGO_ENABLED` and the additional builds with `go tool dist list -json`. Correct the OS, architecture or cgo setting. |
| `cannot load type information` or `typecheck` | Compiler errors can quote source literals, so clean-go omits full errors from export loading and type errors from lint JSON. Run the suggested Go command locally with the same OS, architecture, cgo and tags. |
| `go list` | Check the module root, available dependencies, target OS, and build tags. |
| `unsupported golangci-lint` | Check that `golangci-lint version --short` prints `2.16.0`. Adjust your `PATH` if necessary. |

[All guides](README.md)
