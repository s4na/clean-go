# clean-go

[日本語](README.ja.md)

clean-go checks the rules you set for a Go project that uses Clean Architecture. A package groups related code. You decide which packages can use each other.

Say you want to switch databases without changing how you display a profile name. The profile code (`domain`) gets its nickname type from `shared`. That type comes from Go’s SQL package. Now `domain` depends on SQL too.

```text
domain → shared → database/sql
```

Each arrow means the package on the left uses the one on the right through a Go `import`. clean-go shows the shortest path that breaks the rule. In [this example](testdata/indirect), you can fix it by keeping the nickname in your own Go type and converting it when you read from the database.

## Run your first check

You need Go 1.27.4 and golangci-lint v2.16.0. [Set up your tools](docs/getting-started.md) if needed. Run these commands next to `go.mod`. Skip `init` if you already have `.clean-go.json`.

```sh
go install github.com/s4na/clean-go@latest
bin=$(go env GOBIN)
export PATH="${bin:-$(go env GOPATH)/bin}:$PATH"
clean-go --version
clean-go init
clean-go check
```

`init` writes your rules to `.clean-go.json`. If a folder has no matching rule, add it to the right layer in that file. Run `clean-go check` again. It leaves your code and lint settings untouched.

## Where to go next

- [See what changed in the latest release](https://github.com/s4na/clean-go/releases/latest).
- [Try the inventory example](docs/shop.md) without a database.
- [Read a check result](docs/troubleshooting.md) and find the code to change.
- [Browse all guides](docs/README.md) for project layout, rules, and CI.

[MIT License](LICENSE) · [Google Go Style attribution](docs/google-go.md#sources-and-licenses)
