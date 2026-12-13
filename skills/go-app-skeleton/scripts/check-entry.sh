#!/bin/sh
# From a Go module root: check-entry.sh <main package> [forbidden import prefix ...]
set -eu
entry=${1:?provide a main package}
shift
test "$(go list -f '{{.Name}}' "$entry")" = main || { echo "expected main: $entry" >&2; exit 1; }
dir=$(mktemp -d)
trap 'rm -f "$dir/bin" "$dir/deps" "$dir/tests"; rmdir "$dir"' EXIT
go list -deps "$entry" > "$dir/deps"
for prefix do
    if awk -v p="$prefix" '$0 == p || index($0,p "/")==1 {print; found=1} END{exit !found}' "$dir/deps"; then
        echo "$entry imports forbidden package tree $prefix" >&2
        exit 1
    fi
done
go build -o "$dir/bin" "$entry"
echo "PASS build $entry"
if ! go test -count=1 -json "$entry" > "$dir/tests"; then
    cat "$dir/tests" >&2
    echo "FAIL tests $entry" >&2
    exit 1
fi
# A package can pass even when it contains no tests or every test skipped.
awk -v entry="$entry" '
    /"Test":/ && /"Action":"pass"/ { passed++ }
    /"Test":/ && /"Action":"skip"/ { skipped++ }
    END {
        if (passed) printf "PASS tests %s (%d passed, %d skipped)\n", entry, passed, skipped
        else if (skipped) printf "SKIP tests %s (all %d skipped)\n", entry, skipped
        else printf "SKIP tests %s (no tests ran)\n", entry
    }
' "$dir/tests"
