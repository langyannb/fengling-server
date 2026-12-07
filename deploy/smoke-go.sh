#!/usr/bin/env bash
# Read-only smoke test for the Go API. Safe to run right after nginx changes.
#
#   SMOKE_BASE=http://127.0.0.1:9102 ./smoke-go.sh            # direct
#   SMOKE_BASE=http://HOST:9845/go-api ./smoke-go.sh          # through nginx
#   SMOKE_BASE=... SMOKE_PHP_BASE=http://HOST:9845/api.php ./smoke-go.sh --compare
#
# Writes NOTHING unless SMOKE_USER/SMOKE_PASS are set: a real login rotates
# that account's users.token, so use a dedicated smoke account. Without
# credentials the script checks the 401 and wrong-password paths only.
set -uo pipefail

BASE="${SMOKE_BASE:-http://127.0.0.1:9102}"
BASE="${BASE%/}"
PHP_BASE="${SMOKE_PHP_BASE:-}"
PHP_BASE="${PHP_BASE%/}"
USER_NAME="${SMOKE_USER:-}"
USER_PASS="${SMOKE_PASS:-}"
COMPARE=0
[ "${1:-}" = "--compare" ] && COMPARE=1

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
PASS=0
FAIL=0

ok()   { PASS=$((PASS + 1)); printf '  ok   %s\n' "$1"; }
bad()  { FAIL=$((FAIL + 1)); printf '  FAIL %s\n' "$1"; }
note() { printf '  --   %s\n' "$1"; }

# http_get URL OUT [extra curl args...] -> prints status
http() {
  local url="$1" out="$2"; shift 2
  curl -sS -m 15 -o "$out" -w '%{http_code}' "$@" "$url"
}

# jsoncheck FILE PYEXPR [args...] -> exit 0/1, prints python's stderr on failure
jsoncheck() {
  local file="$1" expr="$2"; shift 2
  python3 - "$file" "$expr" "$@" <<'PY'
import json, sys
path, expr = sys.argv[1], sys.argv[2]
try:
    d = json.load(open(path, encoding="utf-8"))
except Exception as e:
    print("not json: %s" % e, file=sys.stderr); sys.exit(1)
try:
    ok = eval(expr, {"d": d, "sys": sys})
except Exception as e:
    print("eval: %s" % e, file=sys.stderr); sys.exit(1)
if not ok:
    print(json.dumps(d, ensure_ascii=False)[:300], file=sys.stderr); sys.exit(1)
PY
}

get_action() { # name out [query]
  local q="?action=$1"; [ -n "${3:-}" ] && q="$q&$3"
  http "$BASE/$q" "$2" -H 'Accept-Language: zh-CN'
}

echo "== healthz =="
code=$(http "$BASE/healthz" "$TMP/h.json")
if [ "$code" = 200 ] && jsoncheck "$TMP/h.json" 'd.get("ok") is True and isinstance(d.get("version"), str) and d["version"]'; then
  ok "healthz 200 $(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["version"])' "$TMP/h.json")"
else
  bad "healthz (HTTP $code)"
fi

echo "== public reads =="
for a in categories banners version contributors notice_get video_config; do
  code=$(get_action "$a" "$TMP/$a.json")
  if [ "$code" = 200 ] && jsoncheck "$TMP/$a.json" 'd.get("code") == 0'; then
    ok "$a (HTTP 200, code 0)"
  else
    bad "$a (HTTP $code) $(head -c 120 "$TMP/$a.json")"
  fi
done

code=$(get_action apps "$TMP/apps.json")
if [ "$code" = 200 ] && jsoncheck "$TMP/apps.json" 'd.get("code") == 0 and isinstance(d.get("data"), list)'; then
  n=$(python3 -c 'import json,sys;print(len(json.load(open(sys.argv[1]))["data"]))' "$TMP/apps.json")
  ok "apps (HTTP 200, $n rows)"
  APP_ID=$(python3 -c 'import json,sys;d=json.load(open(sys.argv[1]))["data"];print(d[0]["id"] if d else "")' "$TMP/apps.json")
  if [ -n "$APP_ID" ]; then
    code=$(get_action app_detail "$TMP/detail.json" "id=$APP_ID")
    if [ "$code" = 200 ] && jsoncheck "$TMP/detail.json" "d.get('code') == 0 and int(d['data']['id']) == $APP_ID"; then
      ok "app_detail id=$APP_ID"
    else
      bad "app_detail id=$APP_ID (HTTP $code) $(head -c 120 "$TMP/detail.json")"
    fi
  else
    note "apps empty, app_detail skipped"
  fi
else
  bad "apps (HTTP $code) $(head -c 120 "$TMP/apps.json")"
fi

# Public contributors must not leak QQ.
if jsoncheck "$TMP/contributors.json" 'all("qq" not in row for row in d.get("data") or [])'; then
  ok "contributors hides qq"
else
  bad "contributors leaked qq"
fi

echo "== auth =="
code=$(get_action user_me "$TMP/me401.json")
if [ "$code" = 401 ] && jsoncheck "$TMP/me401.json" 'd.get("code") == 401'; then
  ok "user_me without token -> 401"
else
  bad "user_me without token (HTTP $code) $(head -c 120 "$TMP/me401.json")"
fi

code=$(curl -sS -m 15 -o "$TMP/badlogin.json" -w '%{http_code}' -X POST \
  -H 'Content-Type: application/json' \
  -d '{"username":"__smoke_no_such_user__","password":"wrong"}' \
  "$BASE/?action=login")
if jsoncheck "$TMP/badlogin.json" 'd.get("code") != 0 and not d.get("data")'; then
  ok "wrong password rejected (HTTP $code), no token"
else
  bad "wrong password (HTTP $code) $(head -c 120 "$TMP/badlogin.json")"
fi

if [ -n "$USER_NAME" ] && [ -n "$USER_PASS" ]; then
  code=$(curl -sS -m 15 -o "$TMP/login.json" -w '%{http_code}' -X POST \
    -H 'Content-Type: application/json' \
    -d "$(python3 -c 'import json,sys;print(json.dumps({"username":sys.argv[1],"password":sys.argv[2]}))' "$USER_NAME" "$USER_PASS")" \
    "$BASE/?action=login")
  if [ "$code" = 200 ] && jsoncheck "$TMP/login.json" 'd.get("code") == 0 and d["data"].get("token")'; then
    TOKEN=$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["data"]["token"])' "$TMP/login.json")
    ok "login as $USER_NAME"
    code=$(http "$BASE/?action=user_me" "$TMP/me.json" -H "Authorization: Bearer $TOKEN")
    if [ "$code" = 200 ] && jsoncheck "$TMP/me.json" "d.get('code') == 0 and d['data']['username'] == '$USER_NAME'"; then
      ok "user_me with token"
    else
      bad "user_me with token (HTTP $code) $(head -c 120 "$TMP/me.json")"
    fi
    # Pagination on an admin list; 403 for a non-admin account is also expected.
    code=$(http "$BASE/?action=admin_users&page=1&page_size=1" "$TMP/page.json" -H "Authorization: Bearer $TOKEN")
    if [ "$code" = 200 ] && jsoncheck "$TMP/page.json" 'd.get("code") == 0 and d["data"].get("page") == 1 and len(d["data"].get("list") or []) <= 1'; then
      ok "admin_users page=1 page_size=1"
    elif [ "$code" = 403 ]; then
      note "admin_users -> 403 (account is not admin), pagination not checked"
    else
      bad "admin_users pagination (HTTP $code) $(head -c 120 "$TMP/page.json")"
    fi
  else
    bad "login as $USER_NAME (HTTP $code) $(head -c 160 "$TMP/login.json")"
  fi
  unset TOKEN
else
  note "SMOKE_USER/SMOKE_PASS not set: real login + pagination skipped (no writes)"
fi

if [ "$COMPARE" = 1 ] && [ -n "$PHP_BASE" ]; then
  echo "== PHP vs Go (read-only actions) =="
  for a in categories banners version contributors; do
    http "$BASE/?action=$a" "$TMP/go-$a.json"
    http "$PHP_BASE?action=$a" "$TMP/php-$a.json"
    if python3 - "$TMP/go-$a.json" "$TMP/php-$a.json" <<'PY'
import json, sys
a = json.load(open(sys.argv[1], encoding="utf-8"))
b = json.load(open(sys.argv[2], encoding="utf-8"))
sys.exit(0 if a == b else 1)
PY
    then ok "$a identical"
    else bad "$a differs (inspect $TMP/go-$a.json vs php-$a.json)"; fi
  done
fi

echo
printf 'smoke: %d ok, %d failed\n' "$PASS" "$FAIL"
[ "$FAIL" -eq 0 ]
