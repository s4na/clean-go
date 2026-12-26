# Contribute to clean-go

[日本語](development.ja.md)

## Development checks

On pull requests, [GitHub Actions](../.github/workflows/check.yml) runs four jobs in parallel on `ubuntu-slim`. These jobs skip changes limited to documentation and the license. To run the same checks locally, start at the repository root.

- `go` verifies that `gofmt -l .` prints nothing, then runs `go test ./...`, `go vet ./...`, and `go build ./...`. It also runs `sh scripts/smoke.sh diagnostics` to check indirect dependencies and error handling.
- `lint` runs `golangci-lint run ./...` on the CLI.
- `example` runs `(cd testdata/shop && go test -gcflags='std=-N -l' ./...)`. This skips optimization and inlining for the Go standard library to speed up a cold build. The example and its tests use the default compiler settings.
- `sample` runs `sh scripts/smoke.sh shop` to copy the inventory example into a temporary directory and exercise the CLI.

Run `sh scripts/smoke.sh` to exercise all CLI scenarios together.

If you change how clean-go checks dependency paths, follow the [Lean proofs and Go comparison guide](../proofs/README.md) and run `go run ./proofs`. Only this comparison requires Lean.

To see whether the tests catch an incorrect rule, run the [mutation tests](../scripts/mutation/README.md) with `go run ./scripts/mutation`. Each mutation changes one decision and checks that the expected test fails for the intended reason. List the cases with `go run ./scripts/mutation -list`.

## Keep both languages in sync

Edit corresponding sections of `README.md` and `README.ja.md` in the same PR. Keep the language links, heading levels and fenced examples in sync. Run `sh scripts/check-readmes.sh` before committing. The [README workflow](../.github/workflows/readmes.yml) compares the entire PR, including `PLAN.md`, `REQUEST.md`, the guides in `docs/` and the READMEs in `proofs/` and `scripts/mutation/`. A reviewer still needs to check that the translations convey the same meaning.

[All guides](README.md)
