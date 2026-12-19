#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

export NODE_VERSION
NODE_VERSION="$(sed -n 's/^node = "\([^"]*\)"$/\1/p' mise.toml)"
export GO_VERSION
GO_VERSION="$(sed -n 's/^go = "\([^"]*\)"$/\1/p' mise.toml)"
if [ -z "$NODE_VERSION" ] || [ -z "$GO_VERSION" ]; then
  echo "ERROR: 无法从 mise.toml 读取 node/go 版本。" >&2
  exit 1
fi

if command -v podman >/dev/null 2>&1 && podman compose version >/dev/null 2>&1; then
  COMPOSE=(podman compose)
elif command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
  COMPOSE=(docker compose)
else
  echo "ERROR: 未检测到 podman compose 或 docker compose。" >&2
  exit 1
fi

"${COMPOSE[@]}" -f compose.yml build "$@"
