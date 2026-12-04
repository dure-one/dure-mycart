#!/bin/sh
# TDD test: mod_bosh_s2s.lua must NOT have the db_verify early-return guard.
#
# Background: line 832 originally had:
#   if session.db_verify then return; end    -- dialback verify: must use TCP 5269
# This guard prevents db_verify sessions from using BOSH, which breaks dialback
# on Cloudflare-proxied servers where TCP 5269 / WS S2S are both unavailable.
#
# FAIL before fix (guard present): db_verify sessions silently fall back to TCP → blocked.
# PASS after fix (guard removed): db_verify sessions use BOSH → dialback completes.
#
# Usage: sh tools/test-bosh-dialback-guard.sh
#   Run from repo root or prosody-mycart-stack/.

set -e

MODULE="$(dirname "$0")/../custom-modules/mod_bosh_s2s.lua"
PASS=0; FAIL=0
pass() { printf '  PASS  %s\n' "$1"; PASS=$((PASS+1)); }
fail() { printf '  FAIL  %s\n' "$1"; FAIL=$((FAIL+1)); }

printf '\n=== Test: mod_bosh_s2s db_verify BOSH guard ===\n'

if [ ! -f "$MODULE" ]; then
  fail "mod_bosh_s2s.lua not found at $MODULE"
  printf '\n=== Results: %d passed, %d failed ===\n' "$PASS" "$FAIL"
  exit 1
fi

# --- assertion 1: guard line removed ---
if grep -q 'if session\.db_verify then return; end' "$MODULE"; then
  fail "db_verify early-return guard still present — db_verify sessions cannot use BOSH"
else
  pass "db_verify early-return guard removed — db_verify sessions routed via BOSH"
fi

# --- assertion 2: s2sout-pre-connect hook still present ---
if grep -q 's2sout-pre-connect' "$MODULE"; then
  pass "s2sout-pre-connect hook present"
else
  fail "s2sout-pre-connect hook missing (hook deleted accidentally)"
fi

# --- assertion 3: connect_s2s_bosh_out still present (hook still connects) ---
if grep -q 'connect_s2s_bosh_out' "$MODULE"; then
  pass "connect_s2s_bosh_out called in hook"
else
  fail "connect_s2s_bosh_out missing from hook"
fi

# --- assertion 4: _bosh_tried guard still present (prevents infinite retry) ---
if grep -q 'session\._bosh_tried' "$MODULE"; then
  pass "_bosh_tried retry guard present"
else
  fail "_bosh_tried retry guard missing"
fi

printf '\n=== Results: %d passed, %d failed ===\n' "$PASS" "$FAIL"
[ "$FAIL" -eq 0 ]
