# Try the architecture rules on an inventory service

[日本語](shop.ja.md)

The [shop example](../testdata/shop) checks stock in response to an HTTP request. Notice how the direction of the runtime call to storage differs from the direction of the Go imports.

- [availability](../testdata/shop/internal/usecase/availability/catalog.go) defines the `Inventory` interface for looking up quantities and asks [stock](../testdata/shop/internal/domain/stock/stock.go) to decide whether an item is in stock.
- [stockmem](../testdata/shop/internal/adapter/outbound/stockmem/inventory.go) and [stocksql](../testdata/shop/internal/adapter/outbound/stocksql/inventory.go) retrieve quantities from memory and SQL, respectively. The availability package imports neither implementation.
- [cmd/shop](../testdata/shop/cmd/shop/main.go) creates the stockmem implementation and registers the [stockhttp](../testdata/shop/internal/adapter/inbound/stockhttp/handler.go) handler.

## Set up the example

Follow the [installation instructions](getting-started.md#installation). From the repository root, copy the example to a temporary directory. You can run it without a database.

```sh
tmp=$(mktemp -d)
cp -R testdata/shop "$tmp/shop"
cd "$tmp/shop"
```

In the copy, save the following configuration as `.clean-go.json`.

```json
{
  "module": "example.com/shop",
  "googleStyle": true,
  "layers": {
    "domain": {
      "dirs": ["internal/domain"],
      "allow": [],
      "denyLayers": ["outbound"],
      "denyPackages": ["database/sql", "net/http"],
      "forbid": ["time.Now", "math/rand/v2.IntN", "os.Getenv", "os.ReadFile"],
      "forbidGlobals": true
    },
    "usecase": {
      "dirs": ["internal/usecase"],
      "allow": ["domain"],
      "denyLayers": ["outbound"],
      "denyPackages": ["database/sql", "net/http"],
      "denyTypes": ["database/sql", "net/http"],
      "localInterfaces": true
    },
    "inbound": {"dirs": ["internal/adapter/inbound"], "allow": ["usecase"]},
    "outbound": {
      "dirs": ["internal/adapter/outbound"],
      "allow": ["usecase", "domain"],
      "constructIn": ["cmd"]
    },
    "cmd": {"dirs": ["cmd"], "allow": ["inbound", "outbound", "usecase"]}
  },
  "features": {
    "inventory": {
      "dirs": ["internal/domain", "internal/usecase"],
      "public": ["internal/usecase/availability"]
    }
  }
}
```

Only availability is public outside the inventory feature. Even though the layer rules allow outbound to depend on domain, importing a private inventory package directly from outside the feature triggers `features.inventory.public`.

## Introduce a clock dependency

First verify that the example passes and save the baseline. Then add a function in the domain layer that reads the current time.

```sh
clean-go check
clean-go baseline > "$tmp/baseline.json"
printf 'package stock\n\nimport "time"\n\nfunc Now() time.Time { return time.Now() }\n' > internal/domain/stock/clock.go
clean-go check --baseline "$tmp/baseline.json"
```

The last command flags `time.Now` on line 5 of `clock.go`, reports `1 new, 0 known, 0 resolved`, and exits with status 1. If the goal is to check a deadline, pass the current time as an argument.

```sh
printf 'package stock\n\nimport "time"\n\nfunc Expired(deadline, now time.Time) bool { return !now.Before(deadline) }\n' > internal/domain/stock/clock.go
clean-go check --baseline "$tmp/baseline.json"
clean-go check
```

Both checks now pass. Tests can supply a time just before the deadline or exactly at the deadline.

## Try the HTTP endpoint

Run `go test ./...` in the copy to check the responses for an item in stock, an item out of stock, an unknown item, and a failed lookup. Start the local server with `go run ./cmd/shop`. In a separate terminal, run the following commands.

```sh
curl -I http://127.0.0.1:8080/stock/tea
curl -I http://127.0.0.1:8080/stock/coffee
```

The service returns 204 for tea, which is in stock, and 404 for coffee, which is out of stock. Press Ctrl+C in the server terminal when you're done. The SQL implementation illustrates how to swap out the storage backend. To use a real database, supply its driver, connection details, and table, and adapt the query placeholders to the driver.

## Apply the rules to your project

Adjust `module` and the directories to match your project. Decide which features need a public API. Use a [baseline](baseline.md) to track existing violations. For a gradual migration, see [type and dependency checks](contracts.md). For review questions that depend on design intent, see [Google Go Style](google-go.md).

[All guides](README.md)
