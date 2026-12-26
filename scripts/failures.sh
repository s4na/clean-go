#!/bin/sh
set -eu

tmp=$(mktemp -d)
trap 'rm -r "$tmp"' EXIT
cd "$tmp"

expect_error() {
    got=0
    PATH=${2:-$PATH} clean-go check > output 2>&1 || got=$?
    if [ "$got" != 2 ] || ! grep -Fq "$1" output; then
        cat output >&2
        echo "clean-go check returned $got, expected 2 with '$1'" >&2
        exit 1
    fi
}

printf 'module example.com/app\n\ngo 1.27.0\n' > go.mod
clean-go init
expect_error 'no non-test packages'
mkdir -p internal/domain
printf 'package domain\nimport _ "example.com/app/missing"\n' > internal/domain/app.go
expect_error 'example.com/app/missing'
printf 'package domain\n' > internal/domain/app.go

# Keep the real Go toolchain, but control which linter the CLI finds.
mkdir tools
ln -s "$(command -v go)" tools/go
ln -s "$(command -v clean-go)" tools/clean-go
expect_error 'install golangci-lint' "$tmp/tools"
cat > tools/golangci-lint <<'SH'
#!/bin/sh
case "$1" in
    version) echo "$TEST_VERSION" ;;
    run) exit 1 ;;
    *) exit 3 ;;
esac
SH
chmod +x tools/golangci-lint
export TEST_VERSION=0.0.0
expect_error 'unsupported golangci-lint' "$tmp/tools"
TEST_VERSION=$(golangci-lint version --short)
# Exit 1 from the tool must not be mistaken for a reported violation.
expect_error 'golangci-lint run: exit status 1' "$tmp/tools"

printf '{"unknownKey": true}\n' > .clean-go.json
expect_error 'unknownKey'
