#!/bin/sh
set -eu

root=$(pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/clean-go" .
cp -R testdata/shop "$tmp/shop"
cd "$tmp/shop"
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

clean-go init
cp .clean-go.json "$tmp/original"
expect 2 clean-go init
cmp "$tmp/original" .clean-go.json
expect 0 clean-go check

printf 'package domain\n\nimport _ "example.com/shop/internal/infra"\n' > internal/domain/probe.go
expect 1 clean-go check
grep 'internal/domain/probe.go:3:.*depguard' "$tmp/output"
rm internal/domain/probe.go
expect 0 clean-go check

printf '//go:build production\n\npackage domain\n\nimport _ "example.com/shop/internal/infra"\n' > internal/domain/tagged.go
expect 0 clean-go check
expect 1 env GOFLAGS="${GOFLAGS:-} -tags=production" clean-go check
grep 'internal/domain/tagged.go:5:.*depguard' "$tmp/output"

# Existing checks must still run, even if they request automatic fixes
# and file output. Only gofmt should report this otherwise valid code.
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
printf 'package domain\nvar  X=42\n' > internal/domain/probe.go
cp internal/domain/probe.go "$tmp/source"
expect 1 clean-go check
grep '(gofmt)' "$tmp/output"
cmp "$tmp/source" internal/domain/probe.go
cmp .golangci.yml "$tmp/lint"
cmp go.mod "$tmp/mod"
test ! -e go.sum
rm internal/domain/probe.go

# Check all five diagnostics in one run of the same module.
for pkg in database/sql database/sql/driver net/http net/http/httptest; do
    printf 'package domain\n\nimport _ "%s"\n' "$pkg" > "internal/domain/probe_${pkg##*/}.go"
done
printf 'package usecase\n\nimport _ "database/sql"\n' > internal/usecase/probe.go
expect 1 clean-go check
for name in sql driver http httptest; do
    grep "domain/probe_$name.go:3:.*depguard" "$tmp/output"
done
grep 'usecase/probe.go:3:.*depguard' "$tmp/output"
rm internal/domain/probe_*.go internal/usecase/probe.go

sed '/"domain": {/a\
      "forbid": ["time.Now"],
' "$tmp/original" > .clean-go.json
clean-go config > "$tmp/clock.json"
golangci-lint config verify -c "$tmp/clock.json"
printf 'package domain\n\nimport t "time"\n\nvar T t.Time\n' > internal/domain/probe.go
printf 'package infra\n\nimport "time"\n\nvar T = time.Now()\n' > internal/infra/probe.go
expect 0 clean-go check
printf 'var Now = t.Now\n' >> internal/domain/probe.go
expect 1 clean-go check
grep 'probe.go:6:.*forbidigo' "$tmp/output"

cp -R "$root/testdata/indirect" "$tmp/indirect"
cd "$tmp/indirect"
expect 1 clean-go check
grep -F 'example.com/indirect/domain → example.com/indirect/shared → database/sql' "$tmp/output"
sed 's/^{$/{"buildTags":["external"],/' .clean-go.json > "$tmp/external"
mv "$tmp/external" .clean-go.json
expect 1 clean-go check
grep -F 'example.com/indirect/shared → example.com/optional → database/sql' "$tmp/output"
# Go resolves the escape before constructing its import graph.
printf '%s\n' 'package handler' '' 'import _ "example.com/shop/internal/infr\x61"' > "$tmp/shop/internal/handler/probe.go"
cd "$tmp/shop"
rm internal/domain/probe.go
expect 1 clean-go check
grep -F 'example.com/shop/internal/handler → example.com/shop/internal/infra' "$tmp/output"

sh "$root/scripts/failures.sh"
