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

variant_purity() (
    mkdir -p "$tmp/purity/domain"
    cd "$tmp/purity"
    printf 'module example.org/shop\n\ngo 1.27.4\n' > go.mod
    printf 'package domain\n' > domain/item.go
    cat > .clean-go.json <<'JSON'
{
  "module": "example.org/shop",
  "generalLint": false, "googleStyle": false,
  "layers": {"domain":{"dirs":["domain"], "forbid":["time.Now"], "forbidGlobals":true}},
  "buildTags": ["regular"],
  "buildVariants": [{"goos":"linux", "goarch":"amd64"}]
}
JSON
    # A tagless additional build must clear both configured and inherited tags.
    export GOFLAGS="${GOFLAGS:-} -tags=inherited"
    cat > domain/clock_linux.go <<'GO'
//go:build !regular && !inherited && !cgo

package domain
import clock "time"
var Cache int
func Save() { _ = clock.Now }
GO
    cp go.mod "$tmp/orig-mod"
    expect 1 clean-go check
    grep -F 'forbidigo (linux/amd64 cgo=false tags=[])' "$tmp/output"
    grep -F 'gochecknoglobals (linux/amd64 cgo=false tags=[])' "$tmp/output"
    clean-go baseline > "$tmp/known"
    expect 0 clean-go check --baseline "$tmp/known"
    grep -F '0 new, 2 known, 0 resolved' "$tmp/output"

    sed 's/"goarch":"amd64"/"goarch":"amd64","buildTags":["paid"]/' .clean-go.json > "$tmp/paid"
    mv "$tmp/paid" .clean-go.json
    expect 1 clean-go check --baseline "$tmp/known"
    grep -F '2 new, 0 known, 2 resolved' "$tmp/output"
    grep -F 'forbidigo (linux/amd64 cgo=false tags=[paid])' "$tmp/output"

    printf '//go:build paid\n\npackage domain\nconst bad int = "SELECT private_field FROM demo"\n' > domain/broken.go
    expect 2 clean-go check
    grep -F 'build linux/amd64 cgo=false tags=[paid]: typecheck' "$tmp/output"
    if grep -q 'private_field' "$tmp/output"; then exit 1; fi
    got=0
    clean-go baseline > "$tmp/partial" 2> "$tmp/output" || got=$?
    test "$got" = 2
    if grep -q 'private_field' "$tmp/output"; then exit 1; fi
    test ! -s "$tmp/partial"
    rm domain/broken.go
    printf 'package domain\nimport "time"\nfunc Save(time.Time) {}\n' > domain/clock_linux.go
    expect 0 clean-go check --baseline "$tmp/known"
    grep -F '0 new, 0 known, 2 resolved' "$tmp/output"
    cmp go.mod "$tmp/orig-mod"
    test ! -e go.sum
)

diagnostics() (
    variant_purity
    cp -R "$root/testdata/indirect" "$tmp/indirect"
    cd "$tmp/indirect"
    expect 1 clean-go check
    grep -F 'example.com/indirect/domain → example.com/indirect/shared → database/sql' "$tmp/output"
    sed 's/^{$/{"buildTags":["external"],/' .clean-go.json > "$tmp/external"
    mv "$tmp/external" .clean-go.json
    expect 1 clean-go check
    grep -F 'example.com/indirect/shared → example.com/optional → database/sql' "$tmp/output"
    sh "$root/scripts/failures.sh"

    # The API stays the same. Only the tagged alias exposes SQL via the
    # replaced module. A different tag set must not consume its baseline.
    cat > shared/text.go <<'GO'
//go:build !external

package shared

type OptionalText struct {
    String string
    Valid bool
}
GO
    cat > .clean-go.json <<'JSON'
{
  "module": "example.com/indirect",
  "googleStyle": false, "generalLint": false,
  "layers": {
    "domain": {"dirs":["domain"], "allow":["shared"], "denyPackages":["database/sql"], "denyTypes":["database/sql"]},
    "shared": {"dirs":["shared"]}
  },
  "buildVariants": [{"goos":"linux", "goarch":"amd64", "buildTags":["external"]}]
}
JSON
    expect 1 clean-go check
    grep -F 'denyTypes[database/sql] (linux/amd64 cgo=false tags=[external])' "$tmp/output"
    grep -F 'domain → example.com/indirect/shared → example.com/optional → database/sql' "$tmp/output"
    clean-go baseline > "$tmp/baseline.json"
    expect 0 clean-go check --baseline "$tmp/baseline.json"
    grep -F '0 new, 2 known, 0 resolved' "$tmp/output"
    sed 's/\["external"\]/["other","external"]/' .clean-go.json > "$tmp/changed"
    mv "$tmp/changed" .clean-go.json
    expect 1 clean-go check --baseline "$tmp/baseline.json"
    grep -F '2 new, 0 known, 2 resolved' "$tmp/output"
    printf '//go:build external\n\npackage shared\nconst bad int = "SELECT private_field FROM demo"\n' > shared/broken.go
    expect 2 clean-go check
    grep -F 'build linux/amd64 cgo=false tags=[external,other]' "$tmp/output"
    if grep -q 'private_field' "$tmp/output"; then exit 1; fi
    got=0
    clean-go baseline > "$tmp/incomplete" 2> "$tmp/output" || got=$?
    test "$got" = 2
    if grep -q 'private_field' "$tmp/output"; then exit 1; fi
    test ! -s "$tmp/incomplete"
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
