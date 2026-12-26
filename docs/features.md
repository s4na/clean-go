# Choose which packages a feature exposes

[日本語](features.ja.md)

Billing and orders may share a layer, but billing should go through the public orders API. Restrict direct imports of the orders implementation so billing can keep using the same API when the implementation changes.

## Example configuration

Save this configuration as `.clean-go.json` in `example.com/shop`. Each feature has directories in both the domain and usecase layers.

```json
{
  "module": "example.com/shop",
  "layers": {
    "domain": {"dirs": ["internal/domain"], "allow": []},
    "usecase": {"dirs": ["internal/usecase"], "allow": ["domain"]},
    "cmd": {"dirs": ["cmd"], "allow": ["usecase", "domain"]}
  },
  "features": {
    "orders": {
      "dirs": ["internal/domain/orders", "internal/usecase/orders"],
      "public": ["internal/usecase/orders/api"]
    },
    "billing": {
      "dirs": ["internal/domain/billing", "internal/usecase/billing"],
      "public": ["internal/usecase/billing/api"]
    }
  }
}
```

The following table shows how `clean-go check` evaluates direct imports. Paths omit the module name.

| Importer | Imported package | Result |
| --- | --- | --- |
| `internal/usecase/billing` | `internal/usecase/orders/api` | Allowed. Billing uses the public orders API. |
| `internal/usecase/billing` | `internal/usecase/orders/api/detail` | Violation. The child of a public package remains private. |
| `internal/usecase/orders/api` | `internal/domain/orders` | Allowed. Both packages belong to orders and the layer rules permit the import. |
| `internal/domain/billing` | `internal/usecase/orders/api` | Violation. The domain layer cannot depend on usecase. |
| `cmd` | `internal/domain/orders` | Violation. A package outside orders imports its private implementation directly. |

## Add feature boundaries to an existing project

1. List the directories to protect in `features.<name>.dirs`. Paths are relative to `go.mod` and include descendants. The special path `.` covers only the package at the module root. Duplicate or nested directory entries are errors, even within one feature.
2. List the packages other features or `cmd` can use in `public`. Use paths relative to `go.mod` here too. Each package must be within the feature's `dirs`. Only the exact packages listed are public. If you omit `public`, all packages in the feature are private.
3. Run `clean-go check`. For a `features.orders.public` violation, follow the reported path and change the import to use the public API. If the application needs to wire up the feature at startup, expose a function in the public package to do that work.

The `features` setting is optional. Shared packages outside all features still obey layer rules. They also cannot import a feature's private packages directly.

Feature boundaries apply to direct imports inside the target module. A public API may depend on its own feature's internal implementation. To restrict indirect dependencies through shared packages or external modules, also use `denyLayers` or `denyPackages` in the [layer configuration](configuration.md#configure-layers-and-dependencies).

[All guides](README.md)
