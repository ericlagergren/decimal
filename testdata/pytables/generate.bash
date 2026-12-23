#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
if (( $# == 0 )); then
    set -- 2500
fi
python3 tables.py "$@"
