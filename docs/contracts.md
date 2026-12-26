# Check the types crossing a boundary and where dependencies are wired

[日本語](contracts.ja.md)

If the application receives a `sql.NullString` when it loads an order, switching databases can require changes to business logic. Keep conversions to and from database types in the infra layer. Use the app layer's own vocabulary for the values and operations it needs.

## Migrate an existing project in stages

This configuration lets you check for exposed types and misplaced constructors while app still imports infra. Once the migration is complete, remove infra from the `allow` list for app.

```json
{
  "module": "example.org/shop",
  "layers": {
    "app": {
      "dirs": ["app"],
      "allow": ["model", "infra"],
      "denyTypes": ["database/sql"],
      "localInterfaces": true
    },
    "model": {"dirs": ["model"]},
    "infra": {"dirs": ["infra"], "constructIn": ["cmd"]},
    "cmd": {"dirs": ["cmd"], "allow": ["infra", "app"]}
  }
}
```

Suppose model declares `type Text = sql.NullString` and `type Port interface{ Save() error }`. Running `clean-go check` reports three findings in this app function.

```go
func New(p model.Port) model.Text {
    _ = infra.NewStore()
    return model.Text{}
}
```

- `localInterfaces` flags `model.Port`. Define only the operations app needs in app and have the caller supply the implementation.
- `denyTypes` follows the return type alias to `database/sql.NullString`. If a missing value differs from an empty string, for example, convert the result to a type that captures that distinction in the business domain.
- `constructIn` flags `infra.NewStore()`. Move connection selection and dependency wiring into cmd.

## What each rule checks

- `denyTypes` covers the specified import paths and their subpackages. It checks parameters, results, struct fields, and other parts of package-level function, method, and type declarations, including unexported declarations. It follows type aliases, type arguments, and exported fields of wrapper types. It skips uses confined to function bodies and the types of package variables. To forbid the dependency itself, use `denyPackages`.
- `localInterfaces` flags interfaces defined in another package of the same module when used as parameters, fields, or embedded types. It also checks parameters of callbacks and anonymous interface methods. It excludes standard library types such as `io.Reader`, types from external modules, uses confined to return types, and type parameter constraints. To share a protocol, add `"interfaceProviders": ["example.org/shop/model"]` to the app layer. The exception applies only to the exact package listed, excluding its subpackages.
- Set `constructIn` on the layer that contains the implementation. Code can construct its types in that layer and the layers you list. The rule checks named struct literals, the built-in `new`, and direct calls to package functions whose first result is the struct or a pointer to it. The function name must be `New` or `Open`, or start with either followed by an uppercase letter or digit. The rule skips methods, calls through function variables, and functions that return an interface as their first result.

clean-go uses `go list -compiled -export` and `go/types` only when you enable one of these checks. It analyzes production code selected by the current build settings. If compilation fails, the check stops and returns exit status 2.

[All guides](README.md)
