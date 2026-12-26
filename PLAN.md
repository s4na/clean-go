# clean-go implementation plan

[日本語](PLAN.ja.md)

Use CI to check which layers can depend on one another in a Go project that follows Clean Architecture. Configure the project once, then run `clean-go check` locally and in CI.

Sections 1–6 cover the first release. Section 7 records later checks. See [AGENTS.md](AGENTS.md) for contribution guidelines.

## 1. Detect direct dependency violations with a minimal configuration

- [x] Create the `github.com/s4na/clean-go` Go module and CLI. Choose supported versions of Go and golangci-lint v2 and pin the tested versions in CI.
- [x] Have `clean-go init` read the project's `go.mod` and write the directory mappings, allowed dependencies, and forbidden paths to `.clean-go.json`. Preserve any existing file.
- [x] Verify that `clean-go check` passes on the example and flags the offending line after adding a single import from `domain` to `outbound`. Include enough configuration generation to run this example in the first implementation PR.

The defaults allow imports within each layer. The table shows which other layers a package in the same Go module can import directly. Projects can customize these defaults.

| Layer | Example directories | Other layers it can import directly |
| --- | --- | --- |
| domain | `internal/domain` | None |
| usecase | `internal/usecase` | domain |
| inbound | `internal/adapter/inbound`, `internal/handler` | usecase |
| outbound | `internal/adapter/outbound`, `internal/infra` | usecase, domain |
| cmd | `cmd` | inbound, outbound, usecase, domain |

## 2. Generate the golangci-lint configuration

- [x] Generate `depguard` rules from the layer definitions. Check each directory and its descendants, distinguishing `domain` from `domain2`.
- [x] By default, forbid dependencies from domain and usecase on `database/sql`, `net/http`, and their subpackages. Test that allowing the standard library as a whole cannot override these restrictions.
- [x] Let projects ban `time.Now` in domain with `forbidigo`. Detect aliased imports and allow `time.Time`.
- [x] Have `clean-go config` write the generated configuration to standard output. Use the same generator in `check` and pass a temporary file to `golangci-lint run -c`. Resolve paths relative to the target module and remove the temporary file on exit.
- [x] With `generalLint` enabled, run the project’s golangci-lint configuration separately or include the standard linters if no configuration exists. When disabled, skip both the configuration search and the standard set. Fail on findings from any enabled check. Pass `--fix=false` and verify that source files and configuration stay unchanged even when the project enables automatic fixes.
- [x] Validate the generated configuration with `golangci-lint config verify -c <file>` and an actual `run`. Include one violation that only the project's configuration catches and one that only the generated configuration catches.

## 3. Validate the design rules

- [x] Assign each target package to exactly one layer. Report the offending path or key when a package matches zero or multiple layers, a layer name is unknown, or a setting is unrecognized.
- [x] Configure direct import permissions separately from bans that also cover indirect dependencies. By default, forbid paths from domain and usecase to outbound.
- [x] Follow allowed dependencies to find paths to forbidden layers and cycles across layers. Reject contradictory rules even before the corresponding imports exist.
- [x] Define three layers in a test and forbid paths from domain to infra. Allow only `domain → shared` and `shared → infra`. Verify that the diagnostic shows the complete path and that removing either permission makes the configuration valid.
- [x] Test all 64 combinations of direct dependencies between three layers. Compare the results with expected values obtained by enumerating paths and cycles.

## 4. Find indirect dependencies in the code

- [x] Use `go list -deps -json ./...` and its `Imports` field to build the package dependency graph. Assign layers to packages in the target module and check paths through external packages too.
- [x] Add a shared layer to a test. Allow domain to depend on shared and shared to import `database/sql` directly. Forbid domain from depending on SQL and verify that the diagnostic shows the shortest violating path, `domain → shared → database/sql`.
- [x] Accept a design where `usecase` defines an interface, `outbound` implements it, and `cmd` wires them together. Distinguish runtime database calls from the direction of imports in the source code.
- [x] Target a single Go module for the first release. Use consistent OS, CPU architecture, and build tags. Document how the tool treats tests, generated code, and other modules. Fail if no packages match or loading fails.

## 5. Reproduce results in CI

- [x] Return `0` on success, `1` for design or lint violations, and `2` for configuration or execution errors. Distinguish a missing golangci-lint installation from an unsupported version in the diagnostic.
- [x] Include the rule name, package, dependency path, and a suggested fix in indirect dependency diagnostics. Break ties between shortest paths lexicographically. Test that identical inputs produce diagnostics in the same order.
- [x] Keep passing and failing examples in `testdata`. Exercise build tag changes, configuration regeneration, file preservation, and tool failures through the CLI.
- [x] Use GitHub Actions to check formatting, run unit tests and `go vet`, build the project, run golangci-lint, and exercise the examples end to end.

### Additional checks for production projects

- [x] Use [exact directory and import matches](docs/configuration.md#assign-a-parent-package-and-its-children-to-different-layers) to separate a parent package from its implementations and to block a legacy import while allowing its successor.
- [x] Use [layer-specific rules](docs/purity.md) to check access to clocks, random numbers, environment variables, files, and global variables.
- [x] Define [public packages for each feature](docs/features.md) and detect direct imports of private packages from outside the feature.
- [x] Check [type boundaries and dependency wiring](docs/contracts.md) for exposed database types, interface ownership, and where concrete types are instantiated.
- [x] Limit [exceptions for shared interfaces](docs/contracts.md#share-one-interface) to a named interface in one package without exempting its other interfaces.
- [x] Enable [Google Go Style](docs/google-go.md) and general lint by default, even when the settings are omitted. Verify all four [option combinations](docs/configuration.md#configure-lint-checks) in `check` and `baseline`. Keep architecture rules active and document what to look for during code review.
- [x] Use a [baseline](docs/baseline.md) to distinguish new violations from existing ones.
- [x] Check the [Lean proofs](proofs/README.md) and compare the specifications with Go across all 64 three-layer graphs and all 4,096 four-vertex graphs.
- [x] Use [mutation testing](scripts/mutation/README.md) to alter individual checks and detect all 29 registered mutations.

## 6. First release checklist

- [x] Show how to install clean-go and run a first check in a short [README](README.md). Link to the [guides](docs/README.md) for a minimal configuration, adoption in existing projects, a CI example, and troubleshooting.
- [x] Follow the README and the [getting started guide](docs/getting-started.md) to run `init` and `check` in both new and existing projects, introduce a violation, detect it, fix it, and confirm the checks pass. Verify that existing configuration files remain unchanged.
- [x] Explain the limits of verification. Dependency graphs alone cannot establish whether a layer has the right responsibilities or every execution path enforces authorization.
- [x] Verify that users need only the Go standard library and golangci-lint. Check for unnecessary build dependencies with `go list -m all`.
- [x] Published [v0.1.0](https://github.com/s4na/clean-go/releases/tag/v0.1.0) with supported versions and known limitations. Installed it with `go install github.com/s4na/clean-go@v0.1.0` and confirmed `clean-go --version`. The [inventory example](testdata/shop) passed, failed after adding a forbidden import and passed again after removing it.

## 7. Checks added after the first release

- [x] Verify [two Go layouts](docs/boundaries.md) with the CLI. Flag struct tags that tie use cases to HTTP and suggest smaller interface parameters when the method calls are visible. Confirm that moving the tags and narrowing the input clear the findings.
- [x] Detect two more mutations, one that overlooks empty tag values and one that recommends narrowing a forwarded interface. All 31 mutations were detected.
- [x] Check [package permissions, SQL and directive explanations](docs/source.md) across build variants. Verify new, known and resolved findings, including removed exceptions. Detect all 35 mutations.
- [x] Separate [optional checks](docs/development.md) from the architecture packages. Test both CLI builds and check the core dependency list in CI.
