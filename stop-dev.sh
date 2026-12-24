#!/usr/bin/env bash
set -euo pipefail

for port in 8088 5173 3001 3002; do
  pids="$(lsof -tiTCP:"$port" -sTCP:LISTEN || true)"
  if [ -n "$pids" ]; then
    kill $pids
    echo "已停止端口 $port"
  fi
done
