#!/bin/sh
# Run with sh. All samples are temporary and use only the Go standard library.
set -eu
check=$(cd "$(dirname "$0")/../../.." && pwd)/skills/skeletons/go-app-skeleton/scripts/check-entry.sh
dir=$(mktemp -d)
trap 'rm -f "$dir/go.mod" "$dir/main.go" "$dir/main_test.go"; rmdir "$dir"' EXIT
cd "$dir"
export GOWORK=off
go mod init example.com/probe
printf '%s\n' 'package main' 'import _ "net/http"' 'func main() {}' > main.go

result=$(sh "$check" . net/htt)
echo "$result" | grep -q '^PASS build '
echo "$result" | grep -q '^SKIP tests .*no tests ran'
if sh "$check" . net/http >/dev/null 2>&1; then
    echo 'unexpectedly allowed a forbidden package' >&2
    exit 1
fi
write_test() {
    printf '%s\n' 'package main' 'import "testing"' "func TestExample(t *testing.T) { $1 }" > main_test.go
}
write_test 't.Skip()'
result=$(sh "$check" .)
echo "$result" | grep -q '^SKIP tests .*all 1 skipped'
write_test ''
result=$(sh "$check" .)
echo "$result" | grep -q '^PASS tests '
write_test 't.Fatal("intentional")'
if sh "$check" . >/dev/null 2>&1; then
    echo 'test failure was ignored' >&2
    exit 1
fi
echo 'PASS check-entry.sh'
