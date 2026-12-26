# Review changes with Google Go Style

[日本語](google-go.ja.md)

[Go Style Best Practices](https://google.github.io/styleguide/go/best-practices.html) helps you choose designs and coding practices for a particular situation. clean-go uses golangci-lint to detect some problems covered by the guide. Other questions still require reading the callers, such as whether to export an interface.

## Configure style checks

`clean-go check` and `clean-go baseline` include style checks by default. To skip them, set `"googleStyle": false` at the top level of `.clean-go.json`.

If CI already runs general lint, the following example keeps the style and architecture checks and skips general lint in clean-go.

```json
{
  "module": "example.com/orders",
  "googleStyle": true,
  "generalLint": false,
  "layers": {
    "domain": {"dirs": ["internal/domain"], "allow": []}
  }
}
```

Run `clean-go config --style` from the module root to inspect the rules even when style checks are disabled. Style and [general lint](configuration.md#configure-lint-checks) run separately. If both run the same linter, such as `errcheck`, a finding can appear twice. Disabling one set of checks leaves the other intact.

The style checks honor `buildTags` and analyze `_test.go` files. Run `go test ./...` to execute the tests. Files with a standard Go `// Code generated ... DO NOT EDIT.` marker are exempt from style findings. Generated code must still pass type checking.

## Examples of automated checks

| Area | Checks | What they flag |
| --- | --- | --- |
| Naming | revive `exported`, staticcheck `ST1012` | Exported functions or types that repeat the package name, such as `orders.OrdersLoad`. Package variables initialized with `errors.New` or similar calls whose names do not start with `Err` or `err`. |
| Imports and formatting | goimports, staticcheck `ST1019` | Import ordering, whitespace, and duplicate imports of the same package under different names. |
| Contexts | revive `context-as-argument`, staticcheck `SA1012`, govet `lostcancel` | Parameters before `context.Context`, passing `nil` as the first context argument, and missing calls to cancellation functions. |
| Error handling | errcheck, staticcheck `SA4006`, `SA5001` | Ignoring returned errors, overwriting values before reading them, and calling `defer f.Close()` before checking the error. |
| Error inspection | govet `errorsas`, staticcheck `SA1032` | An invalid second argument to `errors.As` and reversed arguments to `errors.Is`. |
| Variables and concurrency | staticcheck `SA5000`, govet `copylocks` | Writing to a nil map and copying a value that contains a lock. |
| Tests and examples | govet `tests`, `testinggoroutine` | Invalid test signatures, incorrect references in `Example` names, and calls such as `t.Fatal` from a goroutine started by a test. |
| Format strings | govet `printf` | Mismatches between format verbs and arguments in calls such as `fmt.Errorf` and `t.Errorf`. |

The argument order follows [Contexts in Go Style Decisions](https://google.github.io/styleguide/go/decisions.html#contexts). Because revive checks for the spelling `context.Context`, importing the package under an alias can cause it to miss a violation.

With style checks enabled, `clean-go check` reports goimports findings and leaves files unchanged. Check project-specific [import groups](https://google.github.io/styleguide/go/decisions.html#import-grouping), such as Protocol Buffers, during review.

For example, calling `t.Fatal` from a worker goroutine after a failed save leaves the main test goroutine running. Here the test receives the result of `Save(ctx context.Context, id int) error` and decides whether to continue.

```go
func TestSave(t *testing.T) {
	ctx := t.Context()
	result := make(chan error, 1)
	go func() { result <- Save(ctx, 42) }()
	if err := <-result; err != nil {
		t.Fatalf("Save(42) = %v, want nil", err)
	}
}
```

If concurrency is irrelevant to the test, call `Save` directly from the test goroutine.

## Questions for code review

### Names, package size, and imports

- Can a caller tell what an operation does and what it returns? If `util.Parse` leaves the input unclear, a name such as `invoice.Parse` identifies the package's responsibility. Distinguish test doubles by behavior, for example `OutOfStock`.
- Do callers always import two packages together? If you export internal types just to keep packages separate, consider placing the code in different files within one package.
- Do import aliases make the references clear? For example, use `orderpb` and `ordergrpc` when working with both order messages and an RPC client.

### Errors and logging

- Can callers identify a missing order without matching error text? Translate database-specific errors into domain errors in the storage adapter so the usecase layer can use `errors.Is`.
- Should callers be able to inspect the cause? Decide whether the underlying error is part of the API contract before choosing `%w`. If it is, add the operation and identifier, as in `fmt.Errorf("load order %d: %w", id, err)`.
- Do multiple layers log the same error? Do the logs contain personal information? Return configuration errors to the CLI with instructions for correcting them. Libraries should let the caller decide how to handle a temporary network failure, keeping the process alive.
- Is it safe to report success if closing an output file fails? This errcheck configuration skips explicitly discarded errors such as `_ = f.Close()`.

### Public API documentation, arguments, and variables

- Can readers tell from `go doc` and the examples who closes resources and when concurrent calls are safe? Check the result of cancellation and which errors callers can inspect. Watch for operations that look like reads but update a cache.
- Could callers easily swap adjacent arguments of the same type? A configuration struct lets them name frequently specified fields. Variadic options can help if callers usually omit most settings. Pass the context separately on each call.
- Does a branch declare `ctx, cancel := ...` and leave subsequent code using the original `ctx`? Some short-lived shadowing is intentional, so clean-go leaves the `govet` analyzer `shadow` disabled by default.
- Is the zero value usable? Initialize maps before writing. If capacity is unknown, measure the benefit of preallocation. For a function returning a channel, consider whether a receive-only `<-chan` is sufficient.

### CLI commands and strings

- Can subcommands share the business logic? Keep argument parsing and exit status handling in the CLI and pass the command's context to the operation.
- Which form is easiest to read? Consider `+` for short concatenations, `fmt.Sprintf` for formatted output, and `strings.Builder` for repeated appends. When the destination implements `io.Writer`, you can write directly with `fmt.Fprintf`.

### Tests

- Does a failure show the input, actual result, and expected result? In table-driven tests, name fields when several values have the same type. Use `t.Fatal` when setup fails and `t.Error` when independent comparisons can continue.
- Is setup limited to the tests that need it? Use `t.Helper` to identify the failing call and `t.Cleanup` to register cleanup. Verify that the result is the same when running a test in isolation.
- Do interchangeable storage implementations honor the same contract? Run shared acceptance tests with the same inputs against each implementation. For HTTP integration tests, connect the production client to an `httptest.Server` to exercise request and response conversions.

### Global state and interfaces

- Can two stores share a process without changes to one's clock or connection affecting the other? Supply dependencies per instance and avoid mutating variables shared between tests. To restrict package-level variables in a layer, use [`forbidGlobals`](purity.md).
- If a use case only reads stock levels, can it define a small interface containing just the methods it needs? Consider whether it needs every operation the adapter supports. When an existing concrete type or standard interface suffices and there is no reason to swap implementations, use it.
- Can the provider expose a concrete return type? If it returns an interface because it selects an implementation on each call, document and test the behavior every implementation must provide.

## Sources and licenses

This guide summarizes and reorganizes selected recommendations from Google’s [Go Style Best Practices](https://google.github.io/styleguide/go/best-practices.html) and [Go Style Decisions](https://google.github.io/styleguide/go/decisions.html) as lint checks and review questions. The Japanese edition translates this adaptation. The source text and the adapted guidance are available under [Creative Commons Attribution 3.0 Unported](https://creativecommons.org/licenses/by/3.0/).

[Google’s licensing notice](https://google.github.io/styleguide/) places the code samples in its guides under the [Apache License 2.0](https://www.apache.org/licenses/LICENSE-2.0). The configuration and Go example on this page were written for clean-go. They and the clean-go implementation use the [MIT License](../LICENSE). No endorsement by Google is implied.

[All guides](README.md)
