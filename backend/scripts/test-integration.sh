#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
project="reservena-integration-$(date +%s)-$$"
compose=(docker compose -p "$project" -f compose.test.yaml)
cleanup() { "${compose[@]}" down --volumes; }
trap cleanup EXIT
"${compose[@]}" config --quiet
"${compose[@]}" up -d --build --wait postgres-test
runner() { "${compose[@]}" run --rm --no-deps runner "$@"; }
migrate() { runner migrate-local "$@"; }
versions=()
for file in backend/database/migrations/*.sql; do
  name=${file##*/}
  versions+=("$((10#${name%%_*}))")
done
check_status() {
  local state=$1 actual expected
  expected=$(printf '%s\n' "${versions[@]/%/ $state}")
  actual=$(migrate status | tr -d '\r')
  printf '%s\n' "$actual"
  [[ "$actual" == "$expected" ]]
}
check_action() {
  local actual
  actual=$(migrate "$1" | tr -d '\r')
  printf '%s\n' "$actual"
  [[ "$actual" == "$2" ]]
}
migrate bootstrap
check_status pending
check_action up "Goose up applied ${#versions[@]} migrations"
check_status applied
check_action up 'Goose up applied 0 migrations'
check_action down "Goose down removed ${#versions[@]} migrations and the application schema"
check_status pending
check_action up "Goose up applied ${#versions[@]} migrations"
check_status applied
runner
