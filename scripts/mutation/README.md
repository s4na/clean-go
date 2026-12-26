# Check whether tests catch faulty decisions

[日本語](README.ja.md)

The mutation runner changes one clean-go decision at a time and checks that the corresponding test fails for the expected reason. For example, `package-prefix` changes a rule that forbids `net/http` so that it also rejects the similarly named `net/http2` package.

## Run the checks

Install Go and golangci-lint as described in the [installation guide](../../docs/getting-started.md#installation). Run the commands below from the repository root. Mutation testing is an optional local check. The regular `go test ./...` and CI runs cover only the runner's own unit tests.

```sh
# List mutation IDs, target files, and tests
go run ./scripts/mutation -list

# Test only indirect dependencies and package name matching
go run ./scripts/mutation direct-only package-prefix

# Run all registered mutations
go run ./scripts/mutation
```

## Read the results

The runner first verifies that each target test passes on the original code. It then applies one mutation at a time using temporary files and `go test -overlay`. Source files in the working tree stay unchanged.

- `KILLED` means the specified test failed with the expected error message.
- `SURVIVED` means the test still passed. Check whether the test missed a condition and whether the mutation actually changes the outcome.
- The runner stops if a test fails on the original code, a target test never runs, the build fails, a panic or timeout occurs, or the test reports an unexpected error. Each test run has a one-minute timeout and a 90-second limit including the build.

The command exits with status 0 only if the tests catch every selected mutation. The detection rate covers just the selected mutations. It cannot tell you how well the tests would catch faults outside that set.

## Add a mutation

Add an entry to [cases.go](cases.go), then run the command with the new ID.

- `id` is a unique name, `file` is a path relative to the repository root, and `test` names a top-level test in the same package.
- `before` is the text to replace and `after` is its replacement. The runner stops if the original text matches zero or multiple locations in the file.
- `assertion` is a distinctive part of the expected failure message. With Go 1.27, `go test -json` marks output from `t.Error` and `t.Fatal` with `OutputType: "error"`. The runner ignores ordinary logs and output from other tests when deciding whether the mutation was caught.
