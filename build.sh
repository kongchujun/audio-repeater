#!/usr/bin/env bash
# 一键打包:前端构建 + 交叉编译 Linux 单二进制,产物在 build/ 目录。
set -euo pipefail
cd "$(dirname "$0")"

echo "==> building frontend..."
(cd web && npm run build)

mkdir -p build

echo "==> building linux/amd64 binary..."
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-s -w" -o build/audio-repeater-linux-amd64 .

echo "==> building local ($(go env GOOS)/$(go env GOARCH)) binary..."
go build -o build/audio-repeater .

echo
echo "done. 部署示例:"
echo "  scp build/audio-repeater-linux-amd64 user@server:/opt/audio-repeater/audio-repeater"
echo "  ssh user@server 'cd /opt/audio-repeater && ./audio-repeater -addr :8090 -data ./data'"
