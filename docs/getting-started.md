# Get started with clean-go

[日本語](getting-started.ja.md)

## Installation

Install [Go 1.27.4](https://go.dev/dl/#go1.27.4) and [golangci-lint v2.16.0](https://github.com/golangci/golangci-lint/releases/tag/v2.16.0) and put both on your `PATH`. clean-go requires this exact version of golangci-lint. It never installs tools during a check.

```sh
go version
golangci-lint version --short
go install github.com/s4na/clean-go@latest
bin=$(go env GOBIN)
export PATH="${bin:-$(go env GOPATH)/bin}:$PATH"
clean-go --version
clean-go --help
```

To upgrade, read the [latest release notes](https://github.com/s4na/clean-go/releases/latest) and run the same `go install` command again. Check the installed version with `clean-go --version`.

To use the same version locally and in [CI](ci.md), specify a tag with a command like `go install github.com/s4na/clean-go@v0.1.0`. To install from your working tree, run `go install .` at the repository root.

## Try it in a new module

Create a temporary module with packages for order rules and SQL storage.

```sh
cd "$(mktemp -d)"
go mod init example.com/orders
mkdir -p internal/domain/order internal/adapter/outbound/ordersql
printf 'package order\n' > internal/domain/order/order.go
printf 'package ordersql\n' > internal/adapter/outbound/ordersql/store.go
clean-go init
clean-go check
```

Add an import from order to ordersql. The next check exits with status `1` and reports line 3 of `probe.go`. Delete the file and the check passes again.

```sh
printf 'package order\n\nimport _ "example.com/orders/internal/adapter/outbound/ordersql"\n' > internal/domain/order/probe.go
clean-go check
rm internal/domain/order/probe.go
clean-go check
```

## Adopt clean-go in an existing project

1. In the directory containing `go.mod`, run `clean-go init`. If `.clean-go.json` already exists, the command exits without overwriting it.
2. Edit `layers` in the generated file to match your directory structure. Keep your existing lint configuration.
3. Address the findings from `clean-go check` and commit `.clean-go.json`. In CI, run only the `check` command.

**When upgrading**, review the [lint options](configuration.md#configure-lint-checks). Both default to `true` when omitted. If you previously omitted `googleStyle`, set `"googleStyle": false` at the top level to keep the previous behavior. If CI already handles general lint separately, you can also set `"generalLint": false`.

For example, the module `example.com/store` can use the following configuration if its business logic lives in `core` and its database access code lives in `storage`.

```json
{
  "module": "example.com/store",
  "layers": {
    "domain": {"dirs": ["core"], "allow": [], "denyLayers": ["infra"], "denyPackages": ["database/sql"]},
    "infra": {"dirs": ["storage"], "allow": ["domain"]}
  }
}
```

### Report only new violations

If the project already has many violations, save the output of `clean-go baseline` and run `clean-go check --baseline .clean-go-baseline.json` in CI. See [Creating and updating a baseline](baseline.md) for how to keep new violations out of the baseline.

### Try it with an existing lint configuration

From the root of this repository, copy the [inventory example](../testdata/shop) and give it a lint configuration that enables automatic fixes.

```sh
tmp=$(mktemp -d)
cp -R testdata/shop "$tmp/shop"
cd "$tmp/shop"
printf 'version: "2"\nissues:\n  fix: true\n' > .golangci.yml
cp .golangci.yml "$tmp/lint.before"
cp go.mod "$tmp/mod.before"
clean-go init
clean-go check
printf 'package stock\n\nimport _ "example.com/shop/internal/adapter/outbound/stocksql"\n' > internal/domain/stock/probe.go
clean-go check
rm internal/domain/stock/probe.go
clean-go check
cmp "$tmp/lint.before" .golangci.yml
cmp "$tmp/mod.before" go.mod
```

Only the second check should fail. Both `cmp` commands should succeed without printing anything.

## Recommended project layout

Following [Go’s guidance for server projects](https://go.dev/doc/modules/layout), put each executable in `cmd/<name>` and keep the service implementation in `internal/`. The five layers below are clean-go defaults. Choose [package names](https://go.dev/blog/package-names) that tell callers what each package does.

| Directory | Responsibility |
| --- | --- |
| `cmd/shop/` | Start the service and wire its dependencies |
| `internal/domain/stock/` | Decide whether an item is in stock |
| `internal/usecase/availability/` | Coordinate stock queries and define the interface for retrieving quantities |
| `internal/adapter/inbound/stockhttp/` | Handle HTTP requests for stock information |
| `internal/adapter/outbound/stocksql/` | Read stock quantities from SQL |
| `internal/adapter/outbound/stockmem/` | Read stock quantities from memory |

`inbound` and `outbound` describe the direction of a call. Both can import the usecase layer. The usecase layer cannot import either adapter. For example, a queue consumer belongs in inbound, and a client for another service belongs in outbound.

`clean-go init` creates a configuration file and leaves your source tree alone. It also recognizes `internal/handler` as inbound and `internal/infra` as outbound. It leaves existing configurations unchanged.

- To migrate gradually, add `internal/adapter/inbound` to `layers.handler.dirs` and `internal/adapter/outbound` to `layers.infra.dirs`. You can keep your layer names and dependency rules.
- If you organize code by feature, set `layers.domain.dirs` to an array such as `["internal/inventory/stock", "internal/orders/order"]`. You can run the checks without moving files.

[All guides](README.md)
