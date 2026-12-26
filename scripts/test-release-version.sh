#!/usr/bin/env bash
set -euo pipefail

script=$(cd "$(dirname "$0")" && pwd)/release-version.sh
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$tmp"

# Discard inherited worktree paths, hooks, signing settings and identities.
unset "${!GIT_@}"
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
git init -q --template=
git config user.name "Release test"
git config user.email "release@example.org"

expect_outputs() {
    local got want
    got=$(bash "$script" | sort)
    want=$(printf '%s\n' "$@" | sort)
    if [[ $got != "$want" ]]; then
        echo "Expected [$want], got [$got]" >&2
        exit 1
    fi
}

git commit -qm initial --allow-empty
expect_outputs tag=v0.1.0 install=true
git tag v1.0.0-rc.1
expect_outputs tag=v0.1.0 install=true

git tag v0.1.9
echo "Release guide" > README.md
git add README.md
git commit -qm docs
expect_outputs tag=v0.1.10 install=false
git tag v0.1.10
expect_outputs  # Already released.

echo "package main" > main.go
git add main.go
git commit -qm code
expect_outputs tag=v0.1.11 install=true

git checkout -q --detach HEAD~2
expect_outputs  # Older queued push.
git commit -qm divergent --allow-empty
if bash "$script" 2>"$tmp/error"; then
    echo "Expected failure on divergent history" >&2
    exit 1
fi
grep -q 'v0.1.10' "$tmp/error"
