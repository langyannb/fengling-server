#!/usr/bin/env bash
# 管理后台主端点冒烟测试
# 用法: scripts/smoke-admin.sh [base_url]
#   base_url 默认 http://127.0.0.1:8000（线上可传 http://43.248.184.131:9851）
set -u

BASE="${1:-http://127.0.0.1:8000}"
USER_NAME="${ADMIN_USER:-zjyzjy}"
PASSWORD="${ADMIN_PASS:-a13799127011}"

FAIL=0

login=$(curl -s -m 20 -X POST "$BASE/api/admin/login" \
  -H 'Content-Type: application/json' \
  -d "{\"username\":\"$USER_NAME\",\"password\":\"$PASSWORD\"}")

token=$(printf '%s' "$login" | php -r '$j=json_decode(stream_get_contents(STDIN), true); echo $j["data"]["token"] ?? "";')

if [ -z "$token" ]; then
  echo "login failed: $login"
  exit 1
fi

token_short=$(printf "%s" "$token" | cut -c1-12)
echo "login ok  token=${token_short}..."

check() {
  local name="$1"
  local path="$2"
  local body
  body=$(curl -s -m 20 -H "Authorization: Bearer $token" "$BASE$path")

  local summary
  summary=$(printf '%s' "$body" | php -r '
    $j = json_decode(stream_get_contents(STDIN), true);
    if (!is_array($j)) { echo "INVALID"; exit; }
    echo "code=".($j["code"] ?? "?")." msg=".($j["msg"] ?? "");
    if (isset($j["data"]["total"])) echo " total=".$j["data"]["total"];
    elseif (is_array($j["data"] ?? null)) echo " items=".count($j["data"]);
  ')

  printf '%-22s %s\n' "$name" "$summary"

  case "$summary" in
    code=0*) ;;
    *) FAIL=1 ;;
  esac
}

check me                   /api/admin/me
check apps                 "/api/admin/apps?page=1&pageSize=1"
check category-options     /api/admin/category-options
check categories           "/api/admin/categories?page=1&pageSize=1"
check banners              "/api/admin/banners?page=1&pageSize=1"
check version              /api/admin/version
check notice               /api/admin/notice
check about                /api/admin/about
check contributors         "/api/admin/contributors?page=1&pageSize=1"
check users                "/api/admin/users?page=1&pageSize=1"
check groups               "/api/admin/groups?page=1&pageSize=1"
check group-messages       "/api/admin/group-messages?page=1&pageSize=1"
check pms                  "/api/admin/pms?page=1&pageSize=1"
check notifications        "/api/admin/notifications?page=1&pageSize=1"
check lottery-prizes       /api/admin/lottery/prizes
check lottery-codes        "/api/admin/lottery/codes?page=1&pageSize=1"
check lottery-draws        "/api/admin/lottery/draws?page=1&pageSize=1"
check crash-reports        "/api/admin/crash-reports?page=1&pageSize=1"
check harm-reports         "/api/admin/harm-reports?page=1&pageSize=1"
check uc-status            /api/admin/uc/status
check video-messages       "/api/admin/video-messages?page=1&pageSize=1"

exit $FAIL
