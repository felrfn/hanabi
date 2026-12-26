#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
port="${HANABI_E2E_PORT:-18082}"
tmp="$(mktemp -d /tmp/hanabi-e2e-XXXXXX)"
cleanup() {
  rm -rf "$tmp"
}
trap cleanup EXIT INT TERM

export HANABI_LISTEN_ADDR="127.0.0.1:${port}"
export HANABI_DATA_DIR="${tmp}/data"
export HANABI_CONFIG_DIR="${tmp}/config"
export HANABI_DATABASE_PATH="${tmp}/data/hanabi.db"
export HANABI_MEDIA_ROOT="${tmp}/data/media"
export HANABI_CREDENTIAL_KEY="${tmp}/config/credential.key"
export HANABI_SETUP_TOKEN="e2e-setup-token"

./bin/hanabi serve &
child=$!
trap 'kill "$child" 2>/dev/null || true; wait "$child" 2>/dev/null || true; cleanup' EXIT INT TERM
wait "$child"
