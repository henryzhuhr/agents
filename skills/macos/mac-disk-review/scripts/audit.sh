#!/bin/bash
# Tildes in report labels are literal. Paths use HOME separately.
# shellcheck disable=SC2088
# macOS Bash 3.2. Only fixed inspection commands may use sudo.
set -euo pipefail
umask 077
export PATH=/usr/bin:/bin:/usr/sbin:/sbin LC_ALL=C

readonly MODES='quick spotlight snapshots disk home library apps caches developer models cloud virtual temp swap backups trash'
minimum=${MAC_DISK_REVIEW_MIN_MIB:-10}
log_dir=${MAC_DISK_REVIEW_LOG_DIR:-/tmp}
volume=/
errors=0
selected=''
admin=false
readonly DATA=/System/Volumes/Data


usage() {
  cat <<'HELP'
Usage: bash audit.sh [--admin] [--min-mib N] [--log-dir DIR] [MODE ...]
  quick       Capacity and Spotlight status (default)
  spotlight   Spotlight index allocation
  snapshots   Local Time Machine and APFS snapshot counts
  disk        Startup data volume, one level deep
  home        Home directory
  library     User and system Library
  apps        Application support, containers and installed applications
  caches      User, system, browser and package caches and logs
  developer   Xcode, simulators and common build stores
  models      Common model stores and configured local model locations
  cloud       Cloud storage allocation totals
  virtual     Common VM and container stores
  temp        Temporary files and per-user scratch space
  swap        System swap usage without walking a VM volume
  backups     Local mobile device backups
  trash       Current user's local Trash
  all         All modes (slow, overlapping scopes)

  --admin       Allow sudo du on fixed system roots only
  --min-mib N   Minimum child size in MiB (default 10, zero shows all)
  --log-dir DIR Existing internal directory (default /tmp)
  -h, --help    Show this help

Defaults can be set with MAC_DISK_REVIEW_MIN_MIB and MAC_DISK_REVIEW_LOG_DIR.
Only the internal startup system and Data volumes are eligible.
Run as your normal user. The final line gives status and private report path.
Reports include full directory paths. Remove audit.log and errors.log after analysis.
Exit: 0 complete, 1 failed, 2 invalid arguments, 3 partial, 130 interrupted.
HELP
}

fail() {
  printf 'Error: %s\n' "$1" >&2
  exit "${2:-1}"
}

parse_args() {
  while (( $# )); do
    case "$1" in
      -h|--help) usage; exit 0 ;;
      --admin) admin=true ;;
      --min-mib|--log-dir)
        (( $# >= 2 )) || fail "Missing value for $1" 2
        if [[ $1 == --min-mib ]]; then
          minimum=$2
        else
          log_dir=$2
        fi
        shift ;;
      all) selected="$MODES" ;;
      *)
        [[ $1 =~ ^[a-z]+$ && " $MODES " == *" $1 "* ]] || fail "Unknown mode or option: $1" 2
        if [[ " $selected " != *" $1 "* ]]; then
          selected="${selected:+$selected }$1"
        fi ;;
    esac
    shift
  done
  selected=${selected:-quick}
  [[ $minimum =~ ^[0-9]{1,9}$ ]] || fail 'Expected a nonnegative integer of up to nine digits for MiB' 2
}

partial() {
  errors=$((errors + 1))
  printf 'partial\t%s\t%s\n' "$1" "$2"
}

# Verify both startup filesystems before creating reports or inspecting user paths.
internal_volume() {
  local info
  info=$(diskutil info -plist "$1") || return 1
  [[ $(plutil -extract Internal raw -o - - <<< "$info") == true &&
     $(plutil -extract MountPoint raw -o - - <<< "$info") == "$1" ]]
}

refresh_mounts() {
  # Read the local mount table only. Reject malformed entries instead of guessing.
  mounts=$(mount | awk '
    / on \/.* on \// || !/ on \// || !/ \([^()]*\)$/ { exit 1 }
    {
      sub(/^.* on \//, "/")
      sub(/ \([^()]*\)$/, "")
      if ($0 ~ /[[:cntrl:]]/ || $0 == "") exit 1
      print
    }
  ') && [[ $'\n'$mounts$'\n' == *$'\n/\n'* ]]
}

startup_disk() {
  refresh_mounts || fail 'Cannot verify the mount table'
  internal_volume / || fail 'Cannot verify an internal startup disk'
  if [[ $'\n'$mounts$'\n' == *$'\n/System/Volumes/Data\n'* ]]; then
    volume=$DATA
    internal_volume "$volume" || fail 'Cannot verify the internal Data volume'
  fi
  system_device=$(stat -f %d /) || fail 'Cannot identify the system volume'
  data_device=$(stat -f %d "$volume") || fail 'Cannot identify the data volume'
}

# Compare both logical and Data-prefixed spellings before stat or directory tests.
boundary() {
  local target="$1" point logical
  while IFS= read -r point; do
    [[ $point == / || $point == "$volume" ]] && continue
    logical=$point
    if [[ $volume != / && $point == "$volume/"* ]]; then
      logical=${point#"$volume"}
    fi
    case "$target" in
      "$point"|"$logical"|"$volume$logical"|"$volume$point") return 0 ;;
    esac
  done <<< "$mounts"
  return 1
}

check_path() {
  local path="$1" part current='' device
  local -a parts
  [[ $path == /* && $path != *[[:cntrl:]]* ]] || return 1
  IFS=/ read -r -a parts <<< "$path"
  for part in "${parts[@]}"; do
    case "$part" in
      '') continue ;;
      .|..) return 1 ;;
    esac
    current="$current/$part"
    case "$current" in
      /Volumes|"$DATA/Volumes"|/Network|"$DATA/Network"|/net|"$DATA/net") return 4 ;;
    esac
    boundary "$current" && return 4
    [[ ! -L $current ]] || return 1
    if ! device=$(stat -f %d "$current" 2>&1); then
      [[ $device == *': No such file or directory' ]] && return 2
      return 3
    fi
    [[ $device == "$data_device" || $device == "$system_device" ]] || return 4
  done
  [[ -d $path ]] || return 5
}

# Split a walk at known nested mounts. Do not pass their parent to recursive du.
has_mount_below() {
  local target="${1%/}" point
  while IFS= read -r point; do
    [[ $point == / || $point == "$volume" ]] && continue
    case "$point" in
      "$target/"*|"$volume$target/"*) return 0 ;;
    esac
    if [[ $volume != / && $volume$point == "$target/"* ]]; then
      return 0
    fi
  done <<< "$mounts"
  return 1
}

write_header() {
  printf 'time\t%s\nvolume\t%s\nscope\t%s\n' "$(date '+%FT%T%z')" "$volume" "$selected"
  printf 'schema_version\t2\nrun_id\t%s\nadmin_requested\t%s\nmin_mib\t%s\n' "${run_dir##*/}" "$admin" "$minimum"
  printf 'macos_version\t%s\narchitecture\t%s\n' "$(sw_vers -productVersion)" "$(uname -m)"
  df -k "$volume" | awk '
    NR == 2 && $2 ~ /^[0-9]+$/ {
      print "device\t" $1
      print "total_kib\t" $2
      print "used_kib\t" $3
      print "available_kib\t" $4
      found = 1
    }
    END { exit !found }
  ' || partial capacity 'df failed'
}

# Buffer one level. Never emit truncated or fabricated paths from malformed du rows.
format_usage() {
  ROOT="$1" awk -F '\t' -v minimum="$minimum" '
    BEGIN {
      root = ENVIRON["ROOT"]
      prefix = root == "/" ? "/" : root "/"
    }
    NF != 2 || $1 !~ /^[0-9]+$/ || $2 ~ /[[:cntrl:]]/ { bad = 1; next }
    $2 == root { total = $1; found++; next }
    index($2, prefix) != 1 || index(substr($2, length(prefix)+1), "/") { bad = 1; next }
    $1 >= minimum * 1024 { rows[++n] = $0 }
    END {
      if (found != 1) exit 1
      print total "\t" root
      if (bad) {
        print "Invalid du record. Child detail withheld." > "/dev/stderr"
        exit 1
      }
      for (i=1; i<=n; i++) print rows[i]
    }
  ' | sort -rn | awk -F '\t' '{ print "dir\t" $2 "\t" $1 }'
}

# Only literal system paths may receive elevated access. User-provided paths are ineligible.
allow_admin() {
  [ "$admin" = true ] && [ "$1" = "$2" ] || return 1
  case "$2" in
    /System/Volumes/Data/Users|/System/Volumes/Data/Library|/System/Volumes/Data/private|\
    /Library|/Library/Caches|/Library/Logs|/Library/Developer|'/Library/Application Support'|\
    /private/tmp|/private/var/folders|/.Spotlight-V100|/System/Volumes/Data/.Spotlight-V100) return 0 ;;
    *) return 1 ;;
  esac
}

split_scan() {
  local path="$1" child
  if [[ $path == "$volume" ]]; then
    printf 'split\t%s\teligible child directories only, no parent total\n' "$path"
  else
    partial "$path" 'nested mount, no parent total'
  fi
  if [[ ! -r $path || ! -x $path ]]; then
    partial "$path" 'cannot enumerate children'
    return 0
  fi
  for child in "${path%/}"/*; do
    if [[ $child == *[[:cntrl:]]* ]]; then
      partial split 'unsupported control character in child path'
      continue
    fi
    case "$child" in
      /System/Volumes/Data/Users|/System/Volumes/Data/Library|/System/Volumes/Data/private|/System/Volumes/Data/.Spotlight-V100)
        scan "$child" "$child" 0 ;;
      *) scan split "$child" 0 ;;
    esac
  done
}

scan() {
  local label="$1" path="$2" depth="${3:-1}" access=user
  local -a command
  command=(/usr/bin/du)
  while [[ $path != / && $path == */ ]]; do path=${path%/}; done
  refresh_mounts || { partial "$label" 'mount table unavailable'; return 0; }
  check_path "$path" || {
    case $? in
      2) printf 'missing\t%s\n' "$label" ;;
      3) partial "$label" 'cannot inspect path' ;;
      4) printf 'excluded\t%s\tmount boundary\n' "$path" ;;
      5) if [[ $label != split ]]; then partial "$label" 'expected directory'; fi ;;
      *) if [[ $label == split ]]; then
           printf 'excluded\t%s\tlink or unsafe path\n' "$path"
         else
           partial "$label" 'excluded link or unsafe path'
         fi ;;
    esac
    return 0
  }
  if [[ $label == custom/* && ( $path == / || $path == "$volume" ) ]]; then
    partial "$label" 'refusing volume root as model store'
    return 0
  fi
  if [[ $path == / || $path == "$volume" ]] || has_mount_below "$path"; then
    split_scan "$path"
    return 0
  fi
  if allow_admin "$label" "$path"; then
    command=(sudo /usr/bin/du)
    access='admin'
  fi
  printf 'scan\t%s\t%s\t%s\n' "$label" "$access" "$path"
  printf 'Checking %s\n' "$label" >&3
  # macOS du replaces non-ASCII characters with question marks in the C locale.
  if ! LC_ALL=en_US.UTF-8 "${command[@]}" -Pxkd "$depth" "$path" | format_usage "$path"; then
    partial "$path" 'incomplete directory measurement'
  fi
}

# Relative entries are under HOME. Absolute entries are system locations.
directories() {
  local item
  for item in "$@"; do
    case "$item" in
      /*) scan "$item" "$item" ;;
      *) scan "~/$item" "$HOME/$item" ;;
    esac
  done
}

models() {
  local item var
  for item in .lmstudio/models .cache/lm-studio/models .ollama/models \
      .cache/huggingface/hub .cache/modelscope .cache/torch/hub .cache/whisper \
      .cache/mlx 'Library/Application Support/nomic.ai/GPT4All'; do
    scan "~/$item" "$HOME/$item" 0
  done
  for var in OLLAMA_MODELS HF_HOME HF_HUB_CACHE TORCH_HOME MODELSCOPE_CACHE MAC_DISK_REVIEW_MODEL_DIR; do
    if [[ -n ${!var:-} ]]; then
      scan "custom/$var" "${!var}" 0
    fi
  done
}

snapshots() {
  local rows
  if rows=$(tmutil listlocalsnapshots /) && [[ $rows == *Snapshots* || $rows == *com.apple.TimeMachine.* ]]; then
    awk '/^com\.apple\.TimeMachine\./ {n++} END {print "tm_snapshots\t" n+0}' <<< "$rows"
  else
    partial snapshots 'tmutil failed'
  fi
  if rows=$(diskutil apfs listSnapshots "$volume") && [[ $rows == *Snapshot* || $rows == *"No snapshots"* ]]; then
    awk '/^\+-- / {n++} END {print "apfs_snapshots\t" n+0}' <<< "$rows"
  else
    partial snapshots 'APFS snapshot list unavailable'
  fi
}

run_mode() {
  local index_status usage_value
  case "$1" in
    quick)
      if index_status=$(mdutil -s /); then
        printf 'spotlight\t%s\n' "$(printf '%s' "$index_status" | tr '\n\t' '  ')"
      else
        partial spotlight 'index status unavailable'
      fi ;;
    spotlight) scan "${volume%/}/.Spotlight-V100" "${volume%/}/.Spotlight-V100" 0 ;;
    snapshots) snapshots ;;
    disk) scan Data "$volume" ;;
    home) scan '~' "$HOME" ;;
    library) directories Library /Library ;;
    apps)
      directories /Applications Applications Library/Containers 'Library/Group Containers' \
        'Library/Application Support' '/Library/Application Support' ;;
    caches)
      directories Library/Caches /Library/Caches .cache Library/Logs /Library/Logs \
        .npm/_cacache .npm/_npx .gradle/caches Library/pnpm/store ;;
    developer)
      directories Library/Developer /Library/Developer Library/Developer/Xcode/DerivedData \
        Library/Developer/CoreSimulator .cargo/registry .m2/repository go/pkg/mod ;;
    models) models ;;
    cloud)
      scan '~/Library/Mobile Documents' "$HOME/Library/Mobile Documents" 0
      scan '~/Library/CloudStorage' "$HOME/Library/CloudStorage" 0 ;;
    virtual)
      directories Library/Containers/com.docker.docker Library/Containers/com.utmapp.UTM \
        .orbstack .colima .lima 'VirtualBox VMs' Parallels 'Virtual Machines.localized' ;;
    temp) directories /private/tmp /private/var/folders ;;
    swap)
      if usage_value=$(sysctl -n vm.swapusage); then
        printf 'swap\t%s\n' "$usage_value"
      else
        partial swap 'swap usage unavailable'
      fi ;;
    backups) directories 'Library/Application Support/MobileSync/Backup' ;;
    trash) directories .Trash ;;
  esac
}

interrupted() {
  trap - INT
  printf 'status\tinterrupted\n' >> "$report" || :
  printf 'interrupted  %s\n' "$report" >&3
  exit 130
}

main() {
  local run_dir report mode state=complete code=0
  parse_args "$@"
  [[ $(uname -s) == Darwin ]] || fail 'macOS required'
  (( EUID != 0 )) || fail 'Run as a normal user, optionally with --admin'
  [[ ${HOME:-} == /* && $HOME != / && $HOME != *[[:cntrl:]]* ]] || fail 'Invalid home directory'
  plutil -extract ok raw -o - - <<< '<plist version="1.0"><dict><key>ok</key><true/></dict></plist>' >/dev/null 2>&1 ||
    fail 'This Mac needs plutil with -extract raw support. Check plutil -help or update macOS.'
  unset GLOBIGNORE
  shopt -s nocasematch nullglob dotglob
  startup_disk
  case "$log_dir" in
    /tmp|/tmp/*) log_dir="/private$log_dir" ;;
  esac
  check_path "$log_dir" && [[ -w $log_dir ]] || fail 'Expected an existing writable internal log directory'
  run_dir=$(mktemp -d "${log_dir%/}/mac-disk-review.XXXXXXXX") || fail 'Cannot create report directory'
  report="$run_dir/audit.log"
  exec 3>&2
  trap interrupted INT
  SECONDS=0
  {
    write_header
    for mode in $selected; do
      run_mode "$mode"
    done
    if (( errors > 0 )); then
      state=partial
      code=3
    fi
    printf 'finished_at\t%s\nduration_seconds\t%s\n' "$(date '+%FT%T%z')" "$SECONDS"
    printf 'errors\t%s\nstatus\t%s\n' "$errors" "$state"
  } > "$report" 2> "$run_dir/errors.log"
  trap - INT
  printf '%s  %s\n' "$state" "$report"
  return "$code"
}

if [[ ${BASH_SOURCE[0]} == "$0" ]]; then
  main "$@"
fi
