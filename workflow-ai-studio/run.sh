#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
project_dir="$PWD"
mode="${1:-cloud}"
if [[ "$mode" == "stop" ]]; then
  if [[ ! -f .logs/server.pid ]]; then echo "没有由 run.sh 记录的服务进程"; exit 0; fi
  lab_pid="$(cat .logs/server.pid)"
  if [[ ! "$lab_pid" =~ ^[0-9]+$ ]]; then echo "无效的 PID 文件" >&2; exit 1; fi
  lab_command="$(ps -p "$lab_pid" -o args= 2>/dev/null || true)"
  case "$lab_command" in
    "$project_dir/backend/lab-server"*) kill "$lab_pid"; rm -f .logs/server.pid; echo "已停止本项目服务" ;;
    *) rm -f .logs/server.pid; echo "记录的服务已退出，不终止其他进程" ;;
  esac
  exit 0
fi
case "$mode" in
  mock|cloud) ;;
  *) echo "Usage: ./run.sh [mock|cloud|stop]" >&2; exit 2 ;;
esac
if [[ -f .logs/server.pid ]]; then
  lab_pid="$(cat .logs/server.pid)"
  if [[ "$lab_pid" =~ ^[0-9]+$ ]] && kill -0 "$lab_pid" 2>/dev/null; then
    echo "已有服务在运行，请先执行 ./run.sh stop" >&2; exit 1
  fi
fi
if [[ "$mode" == "cloud" && ! -f config.local.json ]]; then
  cp config.example.json config.local.json
  chmod 600 config.local.json
  echo "请先填写 config.local.json，再运行 ./run.sh cloud" >&2
  exit 1
fi
if [[ ! -d frontend/node_modules ]]; then
  (cd frontend && npm ci --registry=https://registry.npmjs.org)
fi
(cd frontend && npm run build)
cd backend
go build -o lab-server .
mkdir -p ../.logs
echo "$$" > ../.logs/server.pid
if [[ "$mode" == "mock" ]]; then
  exec "$project_dir/backend/lab-server" -mock
else
  exec "$project_dir/backend/lab-server" -config ../config.local.json
fi
