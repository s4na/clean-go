# Configure clean-go

[日本語](configuration.ja.md)

## Configure layers and dependencies

| Setting | Meaning |
| --- | --- |
| `module` | Module path from the target `go.mod` |
| `layers.<name>.dirs` | Array of module-relative directories, including their descendants. The special value `.` covers only files at the module root. |
| `layers.<name>.exactDirs` | Module-relative directories. Each entry matches only the package in that directory. |
| `allow` | Other layers this layer may import directly. Layer rules always permit imports within a layer. |
| `denyLayers` | Layers this layer must never reach, even through other layers or external modules |
| `denyPackages` | Forbidden import paths, including their subpackages |
| `denyExactPackages` | Exact import paths forbidden as direct or indirect dependencies |
| `forbid` | Standard library functions forbidden in this layer, such as `["time.Now", "os.Getenv"]` |
| `forbidGlobals` | Set to `true` to restrict package-level variable declarations. |
| `denyTypes` | Import paths whose types cannot appear in declarations, including types from subpackages |
| `denyStructTags` | Struct tag keys forbidden in this layer, such as `["json", "gorm"]` |
| `narrowInterfaces` | Set to `true` to flag functions that use only some methods of an interface parameter from the same module. |
| `localInterfaces` | Set to `true` to flag inputs that use interfaces defined in other packages of the same module. |
| `interfaceProviders` | With `localInterfaces` enabled, allow a specific interface (`example.org/shop/model#Port`) or all interfaces defined in one package (`example.org/shop/model`). See [type boundaries](contracts.md#share-one-interface). |
| `constructIn` | Other layers allowed to construct concrete types from this layer |
| `features` | Top-level mapping of features to directories and public packages |
| `source` | Optional top-level [rules for direct imports, SQL placement and directive explanations](source.md) across build variants |
| `googleStyle` | Top-level switch for Google Go Style checks, including tests. Defaults to `true`. |
| `generalLint` | Top-level switch for the project’s lint configuration or the standard linters. Defaults to `true`. |
| `buildVariants` | Optional top-level list of [additional builds for paths and types](source.md). Lint uses the active build only. |
| `buildTags` | Top-level array of build tags, such as `["production"]` |

The [default configuration](../PLAN.md) defines five layers — domain, usecase, inbound, outbound, and cmd. You can omit directories for unused layers. Every package in the target module must match exactly one layer.

To use an existing layout, see the [transfer and user update examples](boundaries.md).

### Assign a parent package and its children to different layers

Suppose `api/ports` defines an interface and `api/ports/memory` implements it. The following configuration lets `usecase` import `api/ports` and blocks imports of `api/ports/memory`. The `cmd` layer wires them together.

```json
{
  "module": "example.com/shop",
  "layers": {
    "ports": {"exactDirs": ["api/ports"], "allow": []},
    "memory": {"dirs": ["api/ports/memory"], "allow": ["ports"]},
    "usecase": {
      "dirs": ["internal/usecase"],
      "allow": ["ports"],
      "denyExactPackages": ["example.org/price"]
    },
    "cmd": {"dirs": ["cmd"], "allow": ["usecase", "ports", "memory"]}
  }
}
```

Use `exactDirs` alone or alongside `dirs`. Assign child packages separately. Putting `api/ports` in `dirs` here would assign `api/ports/memory` to two layers. clean-go reports the overlap even when one path is more specific.

The `usecase` layer can import `example.org/price/v3`. If that package imports `example.org/price`, the check fails. To ban both paths, put `example.org/price` in `denyPackages`.

This example draws on Portainer ([zlib license](https://github.com/portainer/portainer/blob/8c2f7164747030c85ad0e183810e32e4cea38861/LICENSE)), which separates [interfaces](https://github.com/portainer/portainer/blob/8c2f7164747030c85ad0e183810e32e4cea38861/api/dataservices/interface.go#L95-L100) from [implementations in child packages](https://github.com/portainer/portainer/blob/8c2f7164747030c85ad0e183810e32e4cea38861/api/dataservices/edgestack/edgestack.go#L1-L26) and [blocks an old import while allowing its successor](https://github.com/portainer/portainer/blob/8c2f7164747030c85ad0e183810e32e4cea38861/.golangci.yaml#L76-L81).

### Restrict imports between features

To keep orders and billing separate even within a layer, use `features` to list each feature’s directories and public packages. Code outside a feature cannot directly import its private packages, even when the layer rules allow the import. See the [feature configuration example](features.md).

### Catch contradictory rules

Suppose the `domain` layer’s `denyLayers` list includes `infra`. If you allow both `domain → shared` and `shared → infra`, `config` and `check` report `domain → shared → infra` before you write any code. Review which permission you can remove. Both commands also reject cycles between layers.

## Configure lint checks

In the regular build, `clean-go init` sets `googleStyle` and `generalLint` to `true` in `.clean-go.json`. Both `check` and `baseline` treat each omitted option as `true`, even in existing files. Use JSON booleans for switches. A string or `null` is a configuration error.

| `googleStyle` | `generalLint` | Checks that run |
| --- | --- | --- |
| `true` | `true` | Architecture, Google Go Style and general lint |
| `true` | `false` | Architecture and Google Go Style |
| `false` | `true` | Architecture and general lint |
| `false` | `false` | Architecture only |

With `generalLint` enabled, clean-go looks for one of `.golangci.yml`, `.golangci.yaml`, `.golangci.toml` or `.golangci.json` in the module root. It runs the project’s checks separately if it finds a file. Otherwise it includes the `standard` linters in the generated configuration. Set `"generalLint": false` to skip the search and the `standard` set.

Even with both options off, clean-go still checks all configured architecture and source rules. The [core build](development.md) requires both options to be explicitly `false` and rejects `source.requireReasons`. clean-go requires golangci-lint for checks such as `depguard` for imports and `forbidigo` for prohibited calls.

By default, the `denyPackages` list for both the domain and usecase layers includes `database/sql` and `net/http`. This blocks direct and indirect dependencies on both packages and their subpackages.
To have callers supply the current time, add `"forbid": ["time.Now"]` to the domain layer. The check catches aliased imports and still allows `time.Time`. You can also [set rules per layer](purity.md) for randomness, environment variables, file access, and global variables.

`clean-go config` prints the generated golangci-lint configuration as JSON. To inspect and validate it, run the following commands.

```sh
tmp=$(mktemp -d)
clean-go config > "$tmp/lint.json"
golangci-lint config verify -c "$tmp/lint.json"
```

`clean-go check` uses temporary files for generated configurations and removes them after the check. A finding from any enabled check causes the command to fail. clean-go disables automatic fixes and writing reports to files.

## Check type and implementation boundaries

Use `denyTypes` to catch database types in parameters and return values. Enable `localInterfaces` to flag inputs that use interfaces defined in another package of the same module. Use `constructIn` to specify where to assemble concrete implementations. See the [configuration examples and scope](contracts.md).

## Use Google Go Style

The style checks cover error handling, contexts, naming and concurrency, including in tests. Run `clean-go config --style` to inspect the rules even when `googleStyle` is `false`. The [examples and code review guide](google-go.md) also cover decisions that require understanding the design.

## Scope and limitations

- Architecture checks cover one module at a time. clean-go ignores `go.work` and loads `./...` and its dependencies. It follows paths through external modules without assigning their packages to layers.
- Import graph and type checks include generated code selected by the build and skip `_test.go` files. The optional [source checks](source.md) also scan files outside the build and can require explanations in test files. Project lint checks honor the project settings for tests and generated code. The check fails if no packages match or if loading fails.
- clean-go inherits `GOOS`, `GOARCH`, `CGO_ENABLED`, and build tags from `GOFLAGS`. A nonempty `buildTags` setting takes precedence. Project lint checks also apply tags from the project’s own lint configuration. Use the same build settings locally and in CI.
- A dependency graph cannot tell you whether a responsibility belongs in a particular layer or whether every execution path enforces authorization. Use code review and behavioral tests for those questions.

[All guides](README.md)
