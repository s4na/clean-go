# Check pull requests with clean-go

[日本語](ci.ja.md)

## Run in GitHub Actions

This example assumes the module is at the repository root. If a job already sets up Go and golangci-lint, you can add just the last two steps.

This example pins clean-go to `v0.1.0` so a new release won’t change your checks. To upgrade, read the [release notes](https://github.com/s4na/clean-go/releases/latest), try the new version locally, then update the tag in the workflow.

```yaml
name: architecture
on:
  pull_request:
    paths-ignore:
      - '**/*.md'
permissions:
  contents: read
concurrency:
  group: architecture-${{ github.ref }}
  cancel-in-progress: true
jobs:
  architecture:
    runs-on: ubuntu-slim
    steps:
      - uses: actions/checkout@v7.0.1
      - uses: actions/setup-go@v7.1.0
        with:
          go-version: '1.27.4'
          cache-dependency-path: go.mod
      - uses: golangci/golangci-lint-action@v10.0.0
        with:
          version: v2.16.0
          install-only: true
      - run: go install github.com/s4na/clean-go@v0.1.0
      - run: clean-go check
```

[All guides](README.md)
