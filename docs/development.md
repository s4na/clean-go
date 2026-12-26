# Contribute to clean-go

[日本語](development.ja.md)

## Development checks

On pull requests, [GitHub Actions](../.github/workflows/check.yml) runs four jobs in parallel on `ubuntu-slim`. These jobs skip changes limited to documentation and the license. To run the same checks locally, start at the repository root.

- `go` verifies that `gofmt -l .` prints nothing, then runs `go test ./...`, `go vet ./...`, and `go build ./...`. It also tests the core build and checks its dependencies.
- `lint` runs `golangci-lint run ./...` on the CLI. It also checks release numbering in a temporary Git repository with `bash scripts/test-release-version.sh`. It then runs `sh scripts/smoke.sh diagnostics` to check indirect dependencies and error handling.
- `example` runs `(cd testdata/shop && go test -gcflags='std=-N -l -dwarf=false' ./...)`. This skips optimization, inlining and debug symbols for the Go standard library to speed up a cold build. The example and its tests use the default compiler settings.
- `sample` runs `CGO_ENABLED=0 GOFLAGS='"-gcflags=all=-N -l -dwarf=false"' sh scripts/smoke.sh shop` to copy the inventory example into a temporary directory and exercise the CLI. This job skips debug symbols for all packages.

Run `sh scripts/smoke.sh` to exercise all CLI scenarios together.

If you change how clean-go checks dependency paths, follow the [Lean proofs and Go comparison guide](../proofs/README.md) and run `go run ./proofs`. Only this comparison requires Lean.

To see whether the tests catch an incorrect rule, run the [mutation tests](../scripts/mutation/README.md) with `go run ./scripts/mutation`. Each mutation changes one decision and checks that the expected test fails for the intended reason. List the cases with `go run ./scripts/mutation -list`.

## Build only the architecture checks

The regular CLI enables Google Go Style and general lint by default. To skip them at runtime, set `googleStyle` and `generalLint` to `false`. To leave the optional packages out of the executable entirely, build from the repository root.

```sh
go build -tags clean_go_core -o clean-go-core .
go test -tags clean_go_core .
go list -deps -tags clean_go_core .
```

The dependency list must contain no packages under `internal/optional/`. The core build still uses golangci-lint for architecture rules. Its `init` writes both switches as `false`. Existing configurations must set both explicitly. The core build rejects `config --style` and [directive checks](source.md) so requested checks cannot disappear silently.

The CLI connects the optional libraries in `extras.go`. Keep layer and package checks independent of Google style, project lint settings and comment conventions.

## Publish on GitHub

Each push to `main`, including a PR merge, starts the [release workflow](../.github/workflows/release.yml). A push containing several commits releases the tip once. The first version is `v0.1.0`. Each subsequent push increments the patch number of the highest stable tag. The workflow ignores prerelease tags and skips commits already covered by the latest stable tag.

The workflow installs the CLI and runs `init` on the inventory example before publishing. It skips that check when only Markdown or the license changed. Only the publishing job can write to the repository. It uses `gh release create` with the pushed commit SHA and publishes [release notes and source archives](https://github.com/s4na/clean-go/releases). Go builds the CLI when you [install it](getting-started.md).

After a transient failure, rerun the entire workflow so it reads the current tags. If Git history diverged, check the latest tag and the history of `main` before retrying. Never move a published tag.

## Keep both languages in sync

Edit corresponding sections of `README.md` and `README.ja.md` in the same PR. Keep the language links, heading levels and fenced examples in sync. Run `sh scripts/check-readmes.sh` before committing. The [README workflow](../.github/workflows/readmes.yml) compares the entire PR, including `PLAN.md`, `REQUEST.md`, the guides in `docs/` and the READMEs in `proofs/` and `scripts/mutation/`. A reviewer still needs to check that the translations convey the same meaning.

[All guides](README.md)
