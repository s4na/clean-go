#!/bin/sh
# Compare the working tree with a local commit or the PR's base revision.
set -eu
cd "$(git rev-parse --show-toplevel)"
base=$(git rev-parse --verify --end-of-options "${1:-HEAD}^{commit}")
tmp=$(mktemp -d)
trap 'rm -r "$tmp"' EXIT

fail() {
    echo "$1" >&2
    exit 1
}

# Our guides use ATX headings, triple-backtick fences and inline links.
# Compare headings by position. A reviewer checks the translated prose.
inspect() {
    file=$1
    link=$2
    output=$3
    if [ ! -f "$file" ] || [ -L "$file" ]; then
        fail "Missing regular file: $file"
    fi
    awk -v link="$link" '
        NR == 1 && !/^# ./ { exit 1 }
        NR == 2 && NF { exit 1 }
        NR == 3 && $0 != link { exit 1 }
        END { if (NR < 3) exit 1 }
    ' "$file" || fail "$file: add a title, blank line and $link"

    : > "$output.links"
    awk -v links="$output.links" '
        /^```/ { fence = !fence; print; next }
        fence { print; next }
        /^#+ / { print $1 }
        {
            while (match($0, /\]\([^)]+\)/)) {
                print substr($0, RSTART+2, RLENGTH-3) > links
                $0 = substr($0, RSTART+RLENGTH)
            }
        }
        END { if (fence) exit 1 }
    ' "$file" > "$output.shape" || fail "$file: unclosed code block"
    while IFS= read -r target; do
        case "$target" in
            https://*|http://*|mailto:*|'#'*) continue ;;
        esac
        [ -e "$(dirname "$file")/${target%%#*}" ] || fail "$file: broken link to $target"
    done < "$output.links"
    # The translated heading anchors differ. Compare destinations by file.
    sed -e 's/#.*//' -e 's/\.ja\.md$/.md/' "$output.links" | sort >> "$output.shape"

    : > "$output.old"
    if git cat-file -e "$base:$file" 2>/dev/null; then
        git show "$base:$file" > "$output.old"
    fi
    : > "$output.edits"
    if ! cmp -s "$output.old" "$file"; then
        echo changed >> "$output.edits"
    fi
    if [ "$compare_sections" = yes ]; then
        awk '
            /^```/ { fence = !fence }
            !fence && /^#+ / { section++; if (section > count) count = section }
            { text[version, section] = text[version, section] $0 "\n" }
            END {
                for (i = 1; i <= count; i++)
                    if (text[1, i] != text[2, i]) print i
            }
        ' version=1 "$output.old" version=2 section=0 fence=0 "$file" >> "$output.edits"
    fi
}

# Discover both suffixes so a missing translation fails in either direction.
git ls-files --cached --others --exclude-standard -- '*/README.md' '*/README.ja.md' 'docs/*.md' > "$tmp/files"
printf '%s\n' README.md docs/README.md PLAN.md REQUEST.md >> "$tmp/files"
sed 's/\.ja\.md$/.md/' "$tmp/files" | sort -u > "$tmp/pairs"
while IFS= read -r en; do
    ja=${en%.md}.ja.md
    compare_sections=no
    if git cat-file -e "$base:$en" 2>/dev/null && git cat-file -e "$base:$ja" 2>/dev/null; then
        compare_sections=yes
    fi
    inspect "$en" "[日本語](${ja##*/})" "$tmp/en"
    inspect "$ja" "[English](${en##*/})" "$tmp/ja"
    diff -u "$tmp/en.shape" "$tmp/ja.shape" ||
        fail "$en and $ja must have matching heading levels, fenced examples and link targets."
    diff -u "$tmp/en.edits" "$tmp/ja.edits" ||
        fail "Update corresponding sections in both $en and $ja in the same PR."
done < "$tmp/pairs"
