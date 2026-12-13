#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../.."
cleanup() { docker compose -f compose.test.yaml down --volumes; }
trap cleanup EXIT
docker compose -f compose.test.yaml config --quiet
docker compose -f compose.test.yaml up -d --build postgres-test
docker compose -f compose.test.yaml run --rm --no-deps runner
