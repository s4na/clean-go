#!/usr/bin/env bash
# Inspect a full checkout. Emit step outputs without updating Git refs.
set -euo pipefail

if [[ $(git rev-parse --is-shallow-repository) != false ]]; then
    echo "Fetch the full main history and tags before selecting a release." >&2
    exit 1
fi

previous=
tags=$(git tag --list 'v*' --sort=-version:refname)
while read -r tag; do
    if [[ $tag =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
        previous=$tag
        break
    fi
done <<< "$tags"

if [[ -z $previous ]]; then
    next=v0.1.0
elif git merge-base --is-ancestor HEAD "refs/tags/$previous"; then
    echo "Already covered by $previous. Skipping publication." >&2
    exit 0
elif ! git merge-base --is-ancestor "refs/tags/$previous" HEAD; then
    echo "The latest version $previous is outside this history. Check main and the release tags." >&2
    exit 1
else
    patch=${previous##*.}
    if [[ ! $previous =~ ^v[01]\. || ${#patch} -gt 18 ]]; then
        echo "Cannot increment $previous for the current Go module path." >&2
        exit 1
    fi
    next="${previous%.*}.$((patch + 1))"
fi

# A documentation-only push can reuse the preceding release's install check.
if [[ -n $previous ]] && git diff --quiet "refs/tags/$previous" HEAD -- . ':(exclude)*.md' ':(exclude)LICENSE'; then
    echo "install=false"
else
    echo "install=true"
fi
echo "tag=$next"
