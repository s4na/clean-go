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

## Share one interface

To share only `model.Port`, keep `"localInterfaces": true` and add `"interfaceProviders": ["example.org/shop/model#Port"]` to the app layer above. Other interfaces in model still trigger findings. The example now reports just the database type and the constructor.

Use the package path and name from the original declaration, even when the caller uses a type alias. For a generic interface, omit the type arguments. To allow every interface in model, use `"interfaceProviders": ["example.org/shop/model"]`. Both forms apply only to the configured layer and exclude subpackages. The `allow` and `denyTypes` checks still apply.

For example, Portainer’s `edgestacks` package ([zlib license](https://github.com/portainer/portainer/blob/8c2f7164747030c85ad0e183810e32e4cea38861/LICENSE)) uses both [`dataservices.DataStore`](https://github.com/portainer/portainer/blob/8c2f7164747030c85ad0e183810e32e4cea38861/api/http/handler/edgestacks/handler.go#L20-L28) and [`dataservices.EndpointService`](https://github.com/portainer/portainer/blob/8c2f7164747030c85ad0e183810e32e4cea38861/api/http/handler/edgestacks/endpoints.go#L11-L19). In a project with this layout, appending `#EndpointService` to the package path lets you share that smaller interface while still flagging inputs that require the entire store.

## Keep inputs small

Enable either rule on the consuming layer. Both are off by default. Try them on the `usecase` layer in the [layout examples](boundaries.md).

- `"denyStructTags": ["json", "validate"]` checks struct fields declared in this layer. Put these tags on the HTTP request type and pass the values the use case needs. The rule includes unexported fields and anonymous structs inside functions. Keys are case sensitive and match even when the value is empty or `-`. Use `go vet` to check tag syntax.
- `"narrowInterfaces": true` names the methods a function or method uses when it needs only part of an interface parameter. For example, a [lookup in Portainer](https://github.com/portainer/portainer/blob/8c2f7164747030c85ad0e183810e32e4cea38861/api/http/handler/edgestacks/endpoints.go#L19-L32) calls just `Endpoint` out of [12 methods on `EndpointService`](https://github.com/portainer/portainer/blob/8c2f7164747030c85ad0e183810e32e4cea38861/api/dataservices/interface.go#L118-L134). A one-method interface at the call site also makes test doubles easier to write.

The second rule covers named interfaces defined in the same module. It follows aliases and embedded methods and counts method values and uses inside closures. It skips parameters with no method use or with other uses that obscure which methods are needed, such as passing the value on, storing it or asserting its type. An `interfaceProviders` exception affects only `localInterfaces`. Before changing a signature, check whether it must match an existing interface or caller.

## What each rule checks

- `denyTypes` covers the specified import paths and their subpackages. It checks parameters, results, struct fields, and other parts of package-level function, method, and type declarations, including unexported declarations. It follows type aliases, type arguments, and exported fields of wrapper types. It skips uses confined to function bodies and the types of package variables. To forbid the dependency itself, use `denyPackages`.
- `localInterfaces` flags interfaces defined in another package of the same module when used as parameters, fields, or embedded types. It also checks parameters of callbacks and anonymous interface methods. It excludes standard library types such as `io.Reader`, types from external modules, uses confined to return types, and type parameter constraints.
- Set `constructIn` on the layer that contains the implementation. Code can construct its types in that layer and the layers you list. The rule checks named struct literals, the built-in `new`, and direct calls to package functions whose first result is the struct or a pointer to it. The function name must be `New` or `Open`, or start with either followed by an uppercase letter or digit. The rule skips methods, calls through function variables, and functions that return an interface as their first result.

Checking struct tags alone requires no type information. Enabling `narrowInterfaces` or any of the three rules above uses `go list -compiled -export` and `go/types`. It analyzes production code separately for the active build and each [additional build](source.md). If compilation fails, the check stops and returns exit status 2.

[All guides](README.md)
