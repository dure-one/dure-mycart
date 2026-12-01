#!/usr/bin/env bash
# Test: prosody-mycart-stack README quality and cleanup verification
# TDD — run before and after implementation; all tests must pass.
# Usage: bash tests/test_readme.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
STACK="$SCRIPT_DIR/.."
README="$STACK/README.md"
PASS=0; FAIL=0

pass() { echo "✓ PASS: $1"; PASS=$((PASS+1)); }
fail() { echo "✗ FAIL: $1"; echo "  $2"; FAIL=$((FAIL+1)); }

echo "=== README quality ==="

[ -f "$README" ] && pass "README.md exists" || { fail "README.md exists" "file missing"; echo; echo "=== Summary: $PASS passed, $FAIL failed ==="; exit 1; }

grep -q 'style=for-the-badge' "$README" \
  && pass "Has for-the-badge badges" \
  || fail "Has for-the-badge badges" "No shields.io for-the-badge found"

grep -q '```mermaid' "$README" \
  && pass "Has mermaid architecture diagram" \
  || fail "Has mermaid architecture diagram" "No mermaid code block"

for section in "Architecture" "Quick Start" "Ports" "Security" "fail2ban" "Testing" "Custom Modules"; do
  grep -q "## .*${section}" "$README" \
    && pass "Has section: $section" \
    || fail "Has section: $section" "Missing ## $section heading"
done

heading_count=$(grep -c '^## ' "$README" || true)
[ "$heading_count" -ge 7 ] \
  && pass "Has >= 7 top-level sections ($heading_count found)" \
  || fail "Has >= 7 top-level sections" "Only $heading_count found"

echo ""
echo "=== Deleted markdown files ==="

for f in \
  APPLY-SECURITY-FIXES.md \
  DEPLOY-CERT-FIX.md \
  DEPLOY-FIX.md \
  DEPLOY-XMPP-FIX.md \
  FAIL2BAN-FIX.md \
  SECURITY-HARDENING-2026-10-07.md \
  FAIL2BAN-FILTERS.md \
  SECURITY-AUDIT.md \
  XMPP-PROXY-S2S-CERT-VALIDATION.md \
  TESTING.md; do
  [ ! -f "$STACK/$f" ] \
    && pass "Deleted: $f" \
    || fail "Deleted: $f" "$f still exists"
done

echo ""
echo "=== Deleted scripts ==="

for f in fail2ban-debug.sh validate-deployment.sh verify-fail2ban.sh verify-security-hardening.sh; do
  [ ! -f "$STACK/$f" ] \
    && pass "Deleted: $f" \
    || fail "Deleted: $f" "$f still exists"
done

echo ""
echo "=== Active scripts preserved ==="

for f in render-prosody-config.sh render-xmpp-proxy-config.sh pull-test-image.sh check-fail2ban.sh check-logs.sh; do
  [ -f "$STACK/$f" ] \
    && pass "Preserved: $f" \
    || fail "Preserved: $f" "$f missing"
done

echo ""
echo "=== Module naming ==="

grep -q 'mod_websocket_s2s' "$README" \
  && pass "README uses mod_websocket_s2s (not old mod_s2s_websocket)" \
  || fail "README uses mod_websocket_s2s" "mod_websocket_s2s not found in README"

! grep -q 'mod_s2s_websocket' "$README" \
  && pass "README does not contain old mod_s2s_websocket name" \
  || fail "README does not contain old mod_s2s_websocket name" "Old name still present"

echo ""
echo "=== node_modules not tracked ==="

tracked=$(git -C "$STACK" ls-files tools/xmpp-s2s-tester/node_modules/ 2>/dev/null | wc -l)
[ "$tracked" -eq 0 ] \
  && pass "node_modules not in git index" \
  || fail "node_modules not in git index" "$tracked files still tracked"

echo ""
echo "=== Summary: $PASS passed, $FAIL failed ==="
[ "$FAIL" -eq 0 ] && exit 0 || exit 1
