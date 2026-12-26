# Configure clean-go

[日本語](configuration.ja.md)

## Configure layers and dependencies

| Setting | Meaning |
| --- | --- |
| `module` | Module path from the target `go.mod` |
| `layers.<name>.dirs` | Array of module-relative directories, including their descendants. The special value `.` covers only files at the module root. |
| `allow` | Other layers this layer may import directly. Layer rules always permit imports within a layer. |
| `denyLayers` | Layers this layer must never reach, even through other layers or external modules |
| `denyPackages` | Forbidden import paths, including their subpackages |
| `forbid` | Standard library functions forbidden in this layer, such as `["time.Now", "os.Getenv"]` |
| `forbidGlobals` | Set to `true` to restrict package-level variable declarations. |
| `denyTypes` | Import paths whose types cannot appear in declarations, including types from subpackages |
| `localInterfaces` | Set to `true` to flag inputs that use interfaces defined in other packages of the same module. |
| `interfaceProviders` | Full import paths of packages exempt from `localInterfaces` |
| `constructIn` | Other layers allowed to construct concrete types from this layer |
| `features` | Top-level mapping of features to directories and public packages |
| `googleStyle` | Set to `true` at the top level to check style in production and test code. |
| `buildTags` | Top-level array of build tags, such as `["production"]` |

The [default configuration](../PLAN.md) defines five layers — domain, usecase, inbound, outbound, and cmd. You can omit directories for unused layers. Every package in the target module must match exactly one layer.

### Restrict imports between features

To keep orders and billing separate even within a layer, use `features` to list each feature’s directories and public packages. Code outside a feature cannot directly import its private packages, even when the layer rules allow the import. See the [feature configuration example](features.md).

### Catch contradictory rules

Suppose the `domain` layer’s `denyLayers` list includes `infra`. If you allow both `domain → shared` and `shared → infra`, `config` and `check` report `domain → shared → infra` before you write any code. Review which permission you can remove. Both commands also reject cycles between layers.

## Configure lint checks

By default, the `denyPackages` list for both the domain and usecase layers includes `database/sql` and `net/http`. This blocks direct and indirect dependencies on both packages and their subpackages.
To have callers supply the current time, add `"forbid": ["time.Now"]` to the domain layer. The check catches aliased imports and still allows `time.Time`. You can also [set rules per layer](purity.md) for randomness, environment variables, file access, and global variables.

`clean-go config` prints the generated golangci-lint configuration as JSON. To inspect and validate it, run the following commands.

```sh
tmp=$(mktemp -d)
clean-go config > "$tmp/lint.json"
golangci-lint config verify -c "$tmp/lint.json"
```

`clean-go check` writes the same configuration to a temporary file and removes it after the check. If the module root contains `.golangci.yml`, `.golangci.yaml`, `.golangci.toml`, or `.golangci.json`, clean-go runs those checks separately. Findings from either run cause the check to fail. clean-go disables automatic fixes and writing reports to files. If no project configuration exists, it also runs the standard linters.

## Check type and implementation boundaries

Use `denyTypes` to catch database types in parameters and return values. Enable `localInterfaces` to flag inputs that use interfaces defined in another package of the same module. Use `constructIn` to specify where to assemble concrete implementations. See the [configuration examples and scope](contracts.md).

## Use Google Go Style

In `.clean-go.json`, add `"googleStyle": true` at the top level. Then `clean-go check` inspects error handling, contexts, naming, concurrency, and more, including in tests. Run `clean-go config --style` to inspect these checks. The [examples and code review guide](google-go.md) also cover decisions that require understanding the design.

## Scope and limitations

- Architecture checks cover one module at a time. clean-go ignores `go.work` and loads `./...` and its dependencies. It follows paths through external modules without assigning their packages to layers.
- Architecture checks include generated code selected by the build and skip `_test.go` files. Project lint checks honor the project settings for tests and generated code. The check fails if no packages match or if loading fails.
- clean-go inherits `GOOS`, `GOARCH`, `CGO_ENABLED`, and build tags from `GOFLAGS`. A nonempty `buildTags` setting takes precedence. Project lint checks also apply tags from the project’s own lint configuration. Use the same build settings locally and in CI.
- A dependency graph cannot tell you whether a responsibility belongs in a particular layer or whether every execution path enforces authorization. Use code review and behavioral tests for those questions.

[All guides](README.md)
