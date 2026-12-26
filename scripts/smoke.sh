#!/bin/sh
set -eu

root=$(pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/clean-go" .
export PATH="$tmp:$PATH"

expect() {
    want=$1
    shift
    got=0
    "$@" > "$tmp/output" 2>&1 || got=$?
    if [ "$got" != "$want" ]; then
        cat "$tmp/output" >&2
        echo "$* returned $got, expected $want" >&2
        exit 1
    fi
}

diagnostics() (
    cp -R "$root/testdata/indirect" "$tmp/indirect"
    cd "$tmp/indirect"
    expect 1 clean-go check
    grep -F 'example.com/indirect/domain → example.com/indirect/shared → database/sql' "$tmp/output"
    sed 's/^{$/{"buildTags":["external"],/' .clean-go.json > "$tmp/external"
    mv "$tmp/external" .clean-go.json
    expect 1 clean-go check
    grep -F 'example.com/indirect/shared → example.com/optional → database/sql' "$tmp/output"
    sh "$root/scripts/failures.sh"
)

case "${1:-all}" in
    all) diagnostics ;;
    diagnostics) diagnostics; exit 0 ;;
    shop) ;;
    *) echo 'usage: sh scripts/smoke.sh [shop|diagnostics]' >&2; exit 2 ;;
esac

cp -R "$root/testdata/shop" "$tmp/shop"
cd "$tmp/shop"
clean-go init
cp .clean-go.json "$tmp/original"
expect 2 clean-go init
cmp "$tmp/original" .clean-go.json
expect 0 clean-go check

printf 'package stock\n\nimport _ "example.com/shop/internal/adapter/outbound/stocksql"\n' > internal/domain/stock/probe.go
expect 1 clean-go check
grep 'internal/domain/stock/probe.go:3:.*depguard' "$tmp/output"
rm internal/domain/stock/probe.go
expect 0 clean-go check

printf '//go:build production\n\npackage stock\n\nimport _ "example.com/shop/internal/adapter/outbound/stocksql"\n' > internal/domain/stock/tagged.go
expect 0 clean-go check
expect 1 env GOFLAGS="${GOFLAGS:-} -tags=production" clean-go check
grep 'internal/domain/stock/tagged.go:5:.*depguard' "$tmp/output"

# The project's gofmt and the default style check's goimports should both
# report the same file without applying fixes or writing reports.
cat > .golangci.yml <<'YAML'
version: "2"
linters:
  default: none
  enable: [ineffassign]
formatters:
  enable: [gofmt]
issues:
  fix: true
output:
  formats:
    json:
      path: go.sum
    text:
      path: go.mod
YAML
cp go.mod "$tmp/mod"
cp .golangci.yml "$tmp/lint"
clean-go config > "$tmp/generated.json"
clean-go config > "$tmp/regenerated.json"
cmp "$tmp/generated.json" "$tmp/regenerated.json"
golangci-lint config verify -c "$tmp/generated.json"
golangci-lint run -c "$tmp/generated.json" ./...
printf 'package stock\nvar  X=42\n' > internal/domain/stock/probe.go
cp internal/domain/stock/probe.go "$tmp/source"
expect 1 clean-go check
grep '(gofmt)' "$tmp/output"
grep '(goimports)' "$tmp/output"
cmp "$tmp/source" internal/domain/stock/probe.go
cmp .golangci.yml "$tmp/lint"
cmp go.mod "$tmp/mod"
test ! -e go.sum

# With both extras disabled, the same file passes but depguard still runs.
sed -e 's/"googleStyle": true/"googleStyle": false/' \
    -e 's/"generalLint": true/"generalLint": false/' "$tmp/original" > .clean-go.json
expect 0 clean-go check
rm internal/domain/stock/probe.go

# Check all five diagnostics in one run of the same module.
for pkg in database/sql database/sql/driver net/http net/http/httptest; do
    printf 'package stock\n\nimport _ "%s"\n' "$pkg" > "internal/domain/stock/probe_${pkg##*/}.go"
done
printf 'package availability\n\nimport _ "database/sql"\n' > internal/usecase/availability/probe.go
expect 1 clean-go check
for name in sql driver http httptest; do
    grep "domain/stock/probe_$name.go:3:.*depguard" "$tmp/output"
done
grep 'usecase/availability/probe.go:3:.*depguard' "$tmp/output"
rm internal/domain/stock/probe_*.go internal/usecase/availability/probe.go

sed '/"domain": {/a\
      "forbid": ["time.Now"],
' "$tmp/original" > .clean-go.json
clean-go config > "$tmp/clock.json"
golangci-lint config verify -c "$tmp/clock.json"
printf 'package stock\n\nimport t "time"\n\nvar T t.Time\n' > internal/domain/stock/probe.go
printf 'package stocksql\n\nimport "time"\n\nvar T = time.Now()\n' > internal/adapter/outbound/stocksql/probe.go
expect 0 clean-go check
printf 'var Now = t.Now\n' >> internal/domain/stock/probe.go
expect 1 clean-go check
grep 'probe.go:6:.*forbidigo' "$tmp/output"

# Go resolves the escape before constructing its import graph.
printf '%s\n' 'package stockhttp' '' 'import _ "example.com/shop/internal/adapter/outbound/stocksq\x6c"' > internal/adapter/inbound/stockhttp/probe.go
rm internal/domain/stock/probe.go
expect 1 clean-go check
grep -F 'example.com/shop/internal/adapter/inbound/stockhttp → example.com/shop/internal/adapter/outbound/stocksql' "$tmp/output"
