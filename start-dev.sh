#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")" && pwd)"
LOG_DIR="$ROOT_DIR/.logs"
mkdir -p "$LOG_DIR"

start_service() {
  local name="$1"
  local dir="$2"
  local command="$3"
  if lsof -nP -iTCP:"$4" -sTCP:LISTEN >/dev/null 2>&1; then
    echo "$name 已在端口 $4 运行"
    return
  fi
  (cd "$dir" && nohup bash -lc "$command" </dev/null >"$LOG_DIR/$name.log" 2>&1 &)
  echo "$name 已启动，日志：$LOG_DIR/$name.log"
}

start_service "server" "$ROOT_DIR/server" "go run ./cmd/server" 8088
start_service "frontend" "$ROOT_DIR/frontend" "npm run dev" 5173
start_service "admin" "$ROOT_DIR/admin" "npm run dev" 3001
start_service "insurer" "$ROOT_DIR/insurer" "npm run dev" 3002

LAN_IP="${TOUBAO_LAN_IP:-}"
if [[ -z "$LAN_IP" ]] && command -v ipconfig >/dev/null 2>&1; then
  LAN_IP="$(ipconfig getifaddr en0 2>/dev/null || true)"
  [[ -z "$LAN_IP" ]] && LAN_IP="$(ipconfig getifaddr en1 2>/dev/null || true)"
fi
LAN_IP="${LAN_IP:-localhost}"

echo "投保人端 http://$LAN_IP:5173"
echo "协会后台 http://$LAN_IP:3001/login"
echo "保险公司后台 http://$LAN_IP:3002/login"
echo "后端健康检查 http://$LAN_IP:8088/api/health"
