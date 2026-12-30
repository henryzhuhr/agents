#!/bin/bash
# Simulated mount table and isolated local fixtures. No real user scans.
set -euo pipefail
repo_root=$(cd "$(dirname "$0")/../../.." && pwd)
source "$repo_root/skills/macos/mac-disk-review/scripts/audit.sh"
base=$(mktemp -d /private/tmp/mac-review-test.XXXXXXXX)
export HOME="$base/Test Home"
mkdir "$HOME" "$HOME/模型 data"
cleanup() {
  rm -f "$base/out" "$base/err" "$HOME/.cache"
  rmdir "$HOME/模型 data" "$HOME" "$base"
}
trap cleanup EXIT
mount() {
  printf '%s\n' '/dev/disk1 on / (apfs, local)' \
    '/dev/disk2 on /System/Volumes/Data (apfs, local)' \
    '//fixture on /System/Volumes/Data/Users/Fixture/Remote (smbfs)' \
    '/dev/disk3 on /Volumes/Example (apfs, local)' \
    'map auto_home on /home (autofs, automounted)'
}
internal_volume() { [[ ${external:-no} == no ]]; }
mdutil() { echo 'Indexing enabled.'; }
sudo() { exit 99; }
shopt -s nocasematch
startup_disk
boundary /users/fixture/REMOTE
boundary /System/Volumes/Data/home
has_mount_below /Users/Fixture
has_mount_below /System/Volumes/Data/Users
if check_path /Volumes/Example; then exit 1; fi
admin=true
allow_admin /Library /Library
if allow_admin custom/TEST /Library || allow_admin '~' /Library; then exit 1; fi
admin=false
printf '5\t/test/tab\tname\n8\t/test/line\nbreak\n13\t/test\n' > "$base/out"
if format_usage /test < "$base/out" >/dev/null 2>"$base/err"; then exit 1; fi
minimum=1
printf '1024\t/test/中文 name\n1\t/test/small\n1025\t/test\n' |
  format_usage /test > "$base/out"
grep -q '中文 name' "$base/out"
if grep -q small "$base/out"; then exit 1; fi

expect() {
  local wanted=$1 code=0 report
  shift
  ( main --log-dir "$base" "$@" ) > "$base/out" 2>"$base/err" || code=$?
  if [[ $code != "$wanted" ]]; then
    cat "$base/err" >&2
    echo "Expected $wanted got $code for $*" >&2
    exit 1
  fi
  if [[ $wanted == 0 || $wanted == 3 ]]; then
    report=$(sed -n 's/^[a-z]*  //p' "$base/out")
    [[ $report == "$base"/mac-disk-review.*/audit.log ]]
    [[ $(stat -f %Lp "$report") == 600 && $(stat -f %Lp "${report%/*}") == 700 ]]
    if [[ $wanted == 0 ]]; then
      grep -q $'^status\tcomplete$' "$report"
    else
      grep -q $'^status\tpartial$' "$report"
    fi
    rm "$report" "${report%/*}/errors.log"
    rmdir "${report%/*}"
  fi
}
# Reject missing raw extraction support before collecting any data.
( plutil() { return 1; }; expect 1 quick; grep -q 'plutil' "$base/err" )
( tmutil() { echo 'Snapshots for disk /:'; }
  diskutil() { echo 'Unknown layout'; }
  snapshots > "$base/out" 2>"$base/err"
  [[ $errors == 1 ]]
  ! grep -q apfs_snapshots "$base/out" || exit 1
)
expect 2 unknown
expect 2 --min-mib -1
external=yes expect 1 quick
expect 0 quick quick
expect 0 --admin home --min-mib 0
ln -s "$HOME/模型 data" "$HOME/.cache"
unset OLLAMA_MODELS HF_HOME HF_HUB_CACHE TORCH_HOME MODELSCOPE_CACHE MAC_DISK_REVIEW_MODEL_DIR
expect 3 models
unlink "$HOME/.cache"
MAC_DISK_REVIEW_MODEL_DIR="$HOME/模型 data" expect 0 models
echo 'All audit tests passed.'
