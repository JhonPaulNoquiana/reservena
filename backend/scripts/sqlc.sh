#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
mode=${1:-generate}
case "$mode" in
  generate|check) ;;
  *) echo 'Use generate or check.' >&2; exit 2 ;;
esac
# Copy only SQL inputs into a temporary directory. The image has no shell.
scratch=$(mktemp -d)
trap 'rm -f "$scratch/sqlc.yaml" "$scratch"/database/migrations/*.sql "$scratch"/database/queries/*.sql "$scratch"/internal/platform/database/sqlc/*.go; rmdir "$scratch"/internal/platform/database/sqlc "$scratch"/internal/platform/database "$scratch"/internal/platform "$scratch"/internal "$scratch"/database/migrations "$scratch"/database/queries "$scratch"/database "$scratch" 2>/dev/null || true' EXIT
mkdir "$scratch/database"
cp -R database/migrations database/queries "$scratch/database/"
cp sqlc.yaml "$scratch/"
root=$scratch
if command -v cygpath >/dev/null; then root=$(cygpath -am "$root"); fi
export MSYS_NO_PATHCONV=1 MSYS2_ARG_CONV_EXCL='*'
docker run --rm --network none --mount "type=bind,source=$root,target=/src" \
  --workdir /src \
  sqlc/sqlc:1.31.1@sha256:70f53171d27b2424e9358869975455a6e955a5aa8e58a998a270a6e34e525537 \
  generate
generated=$scratch/internal/platform/database/sqlc
if [[ "$mode" == check ]]; then
  diff -ru --strip-trailing-cr internal/platform/database/sqlc "$generated"
else
  mkdir -p internal/platform/database/sqlc
  cp "$generated"/*.go internal/platform/database/sqlc/
fi
