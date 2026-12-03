#!/bin/sh
# Test: prosody-modules-init downloads mod_net_proxy.lua correctly.
# Run from prosody-mycart-stack/ or repo root.
#
# Usage:
#   cd prosody-mycart-stack
#   sh tools/test-modules-init.sh [--skip-run]
#
# --skip-run: check the file without (re-)running the init container.

set -e

CUSTOM_MODULES="$(dirname "$0")/../custom-modules"
FILE="$CUSTOM_MODULES/mod_net_proxy.lua"
COMPOSE_FILE="$(dirname "$0")/../docker-compose.yml"
PASS=0
FAIL=0

pass() { echo "  PASS  $1"; PASS=$((PASS+1)); }
fail() { echo "  FAIL  $1"; FAIL=$((FAIL+1)); }

# --- setup ---
if [ "$1" != "--skip-run" ]; then
  echo "=== Setup: remove cached mod_net_proxy.lua ==="
  rm -f "$FILE"

  echo "=== Running prosody-modules-init ==="
  docker compose -f "$COMPOSE_FILE" run --rm prosody-modules-init
fi

# --- assertions ---
echo ""
echo "=== Test: mod_net_proxy.lua post-init ==="

if [ -f "$FILE" ]; then
  pass "file exists: custom-modules/mod_net_proxy.lua"
else
  fail "file missing: custom-modules/mod_net_proxy.lua"
fi

SIZE=$(wc -c < "$FILE" 2>/dev/null || echo 0)
if [ "$SIZE" -gt 100 ]; then
  pass "file non-trivial (${SIZE} bytes)"
else
  fail "file too small (${SIZE} bytes) — may be an error page"
fi

# Check it's Lua (not an HTML 404 page)
if head -1 "$FILE" | grep -q "^--\|^local\|^module\|^function"; then
  pass "file starts with valid Lua"
else
  FIRST=$(head -1 "$FILE")
  fail "unexpected first line (not Lua): $FIRST"
fi

# Check prosody-modules was cloned via git (not hg)
MODULES_DIR="$(dirname "$0")/../../prosody-modules"
if [ -d "$MODULES_DIR/.git" ]; then
  pass "prosody-modules: git clone (.git dir present)"
else
  fail "prosody-modules: .git dir missing (hg clone or not cloned)"
fi
if [ -d "$MODULES_DIR/.hg" ]; then
  fail "prosody-modules: .hg dir found (hg clone, not git)"
else
  pass "prosody-modules: no .hg dir"
fi
if [ -f "$MODULES_DIR/mod_admin_web2/admin_web2/mod_admin_web2.lua" ]; then
  pass "prosody-modules: mod_admin_web2.lua present"
else
  fail "prosody-modules: mod_admin_web2.lua missing"
fi

# --- idempotency: second run should skip download ---
echo ""
echo "=== Test: idempotency (second run) ==="
if [ "$1" != "--skip-run" ]; then
  OUTPUT=$(docker compose -f "$COMPOSE_FILE" run --rm prosody-modules-init 2>&1)
  if echo "$OUTPUT" | grep -q "already present"; then
    pass "second run: skips download (file already present)"
  else
    fail "second run: expected 'already present' in output"
  fi
fi

# --- results ---
echo ""
echo "=== Results: ${PASS} passed, ${FAIL} failed ==="
[ "$FAIL" -eq 0 ]
