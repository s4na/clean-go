#!/bin/sh
set -eu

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
expect 1 env GOFLAGS=-tags=production clean-go check
grep 'internal/domain/tagged.go:5:.*depguard' "$tmp/output"
