#!/bin/bash
# Keep this file non-executable. The MySQL image sources it during first boot
# and provides docker_process_init_files with the configured socket and credentials.
(
    set -e
    export LC_ALL=C
    shopt -s nullglob
    migrations=(/init/migrations/*.sql)
    if (( ${#migrations[@]} == 0 )); then
        echo 'No SQL migrations found in /init/migrations' >&2
        exit 1
    fi
    docker_process_init_files "${migrations[@]}" /init/seeds/*.sql
)
