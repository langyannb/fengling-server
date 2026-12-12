#!/usr/bin/env bash
# 把 9851 的 /config.json 快照到旧站根目录（客户端请求的静态文件）
# 用法: scripts/publish-config.sh [base_url]
set -eu

BASE="${1:-http://43.248.184.131:9851}"
TARGET="${2:-/data/www/flfxk/config.json}"

tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT

curl -fsS -m 20 "$BASE/config.json" -o "$tmp"

# 基本校验：必须是 JSON 且包含 api_base
php -r '$j=json_decode(file_get_contents($argv[1]), true); if (!is_array($j) || !isset($j["api_base"])) { fwrite(STDERR, "invalid config.json\n"); exit(1); }' "$tmp"

cp "$tmp" "$TARGET"
chmod 644 "$TARGET"
echo "published $BASE/config.json -> $TARGET"
