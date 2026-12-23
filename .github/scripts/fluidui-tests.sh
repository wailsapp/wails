#!/usr/bin/env bash
# Run one shard of the FluidUI test suite from the v3 directory. The slowest packages have
# shards of their own; internal/fluidui/stage is split in two by test name; "rest" runs every
# other FluidUI package. Extra arguments go to go test.
set -euo pipefail
shard=$1
shift
case "$shard" in
  constructor | gpu)
    packages=(./internal/fluidui/"$shard"/...)
    ;;
  stage-1 | stage-2)
    half=${shard#stage-}
    tests=$(go test -list . ./internal/fluidui/stage/ | grep -E '^(Test|Example|Fuzz)' | awk -v half="$half" 'NR % 2 == half % 2' | paste -sd '|')
    exec go test "$@" -run "^(${tests})\$" ./internal/fluidui/stage/
    ;;
  rest)
    mapfile -t packages < <(go list ./pkg/fluidui/... ./internal/fluidui/... | grep -vE '/internal/fluidui/(constructor|gpu|stage)(/|$)')
    ;;
  *)
    echo "unknown FluidUI test shard: $shard" >&2
    exit 2
    ;;
esac
exec go test "$@" "${packages[@]}"
