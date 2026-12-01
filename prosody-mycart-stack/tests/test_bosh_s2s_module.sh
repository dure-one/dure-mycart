#!/usr/bin/env bash
# Test: mod_bosh_s2s.lua correctness (S2S over BOSH, XEP-0124/0206 adapted)
# TDD — run before and after implementation; all tests must pass.
#
# Usage: bash tests/test_bosh_s2s_module.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
MODULE="$SCRIPT_DIR/../custom-modules/mod_bosh_s2s.lua"
TEMPLATE="$SCRIPT_DIR/../templates/prosody-proxy.cfg.lua.template"
PASS=0; FAIL=0

pass() { echo "✓ PASS: $1"; PASS=$((PASS+1)); }
fail() { echo "✗ FAIL: $1"; echo "  $2"; FAIL=$((FAIL+1)); }

echo "=== mod_bosh_s2s.lua — static analysis ==="

# --- Module file exists ---
if [ ! -f "$MODULE" ]; then
    fail "Module file exists" "$MODULE not found"
    echo ""; echo "=== Summary: $PASS passed, $FAIL failed ==="; exit 1
fi
pass "Module file exists"

# --- Uses s2smanager, not sessionmanager ---
if grep -q 'sessionmanager' "$MODULE" && ! grep -q 's2smanager' "$MODULE"; then
    fail "Uses s2smanager" "Found sessionmanager but not s2smanager"
elif grep -q 's2smanager' "$MODULE"; then
    pass "Uses prosody.core.s2smanager"
else
    fail "Uses s2smanager" "Neither s2smanager nor sessionmanager found"
fi

# --- default_ns is jabber:server, not jabber:client ---
if grep -q '"jabber:client"' "$MODULE"; then
    fail "default_ns = jabber:server" "Found jabber:client namespace; must use jabber:server for s2s"
elif grep -q 'jabber:server' "$MODULE"; then
    pass "default_ns = jabber:server"
else
    fail "default_ns = jabber:server" "jabber:server namespace not found"
fi

# --- Fires s2s-stream-features, not stream-features ---
if grep -q '"stream-features"' "$MODULE" && ! grep -q '"s2s-stream-features"' "$MODULE"; then
    fail "Fires s2s-stream-features" "Found stream-features event; must use s2s-stream-features for s2s"
elif grep -q '"s2s-stream-features"' "$MODULE"; then
    pass "Fires s2s-stream-features event"
else
    fail "Fires s2s-stream-features" "No s2s-stream-features event found"
fi

# --- sends2s defined/assigned on session ---
if ! grep -q 'sends2s' "$MODULE"; then
    fail "session.sends2s defined" "sends2s not found; s2s router needs this method"
else
    pass "session.sends2s defined"
fi

# --- HTTP path is /s2s-bosh ---
if ! grep -q 's2s-bosh\|s2s_bosh' "$MODULE"; then
    fail "HTTP path /s2s-bosh" "No s2s-bosh path in module"
else
    pass "HTTP path /s2s-bosh"
fi

# --- Does NOT contain prosody.hosts[to_host] local-host existence check ---
# (Remote server connecting is NOT a local host — this check must be removed)
if grep -qE 'prosody\.hosts\[to_host\]' "$MODULE"; then
    fail "No local-host existence check" \
        "Found prosody.hosts[to_host] check — must be removed (remote server is not a local host)"
else
    pass "No local-host existence check (correct for inbound s2s)"
fi

# --- Uses to_host/from_host, not session.host ---
if grep -q 'session\.host\b' "$MODULE" && ! grep -q 'session\.to_host\b' "$MODULE"; then
    fail "Uses session.to_host / session.from_host" \
        "Found session.host but not session.to_host; s2s sessions use to_host/from_host"
elif grep -q 'session\.to_host' "$MODULE"; then
    pass "Uses session.to_host / session.from_host"
else
    fail "Uses session.to_host" "session.to_host not found"
fi

# --- s2s_stanza_size_limit option (not c2s_stanza_size_limit) ---
if grep -q 'c2s_stanza_size_limit' "$MODULE"; then
    fail "Uses s2s_stanza_size_limit option" \
        "Found c2s_stanza_size_limit; s2s module must use s2s_stanza_size_limit"
elif grep -q 's2s_stanza_size_limit' "$MODULE"; then
    pass "Uses s2s_stanza_size_limit option"
else
    fail "Uses s2s_stanza_size_limit" "s2s_stanza_size_limit option not found"
fi

# --- depends s2s not c2s ---
if grep -q 'module:depends("c2s")' "$MODULE"; then
    fail "Module depends on s2s" "Found module:depends(\"c2s\"); must depend on s2s"
elif grep -q 'module:depends("s2s")' "$MODULE"; then
    pass "Module depends on s2s"
else
    fail "Module depends on s2s" "No module:depends(\"s2s\") found"
fi

# --- dialback namespace present ---
if ! grep -q 'dialback' "$MODULE"; then
    fail "Dialback namespace declared" "xmlns_dialback / jabber:server:dialback not found"
else
    pass "Dialback namespace declared"
fi

echo ""
echo "=== Config template ==="

# --- Template enables bosh_s2s ---
if ! grep -q '"bosh_s2s"' "$TEMPLATE"; then
    fail "Template enables bosh_s2s" "modules_enabled:append{\"bosh_s2s\"} not found"
else
    pass "Template enables bosh_s2s"
fi

# --- consider_bosh_s2s_secure set ---
if ! grep -q 'consider_bosh_s2s_secure' "$TEMPLATE"; then
    fail "consider_bosh_s2s_secure set" "Option missing from template"
else
    pass "consider_bosh_s2s_secure set in template"
fi

# --- Template wraps bosh_s2s in PROSODY_ENABLE_BOSH conditional ---
if ! grep -q 'PROSODY_ENABLE_BOSH' "$TEMPLATE"; then
    fail "Template uses PROSODY_ENABLE_BOSH conditional" "Conditional not found"
else
    pass "Template uses PROSODY_ENABLE_BOSH conditional"
fi

echo ""
echo "=== .env.example ==="

ENV_EXAMPLE="$SCRIPT_DIR/../.env.example"

# --- REVERSE_PROXY_BINDINGS includes /s2s-bosh ---
if ! grep -q '/s2s-bosh' "$ENV_EXAMPLE"; then
    fail "REVERSE_PROXY_BINDINGS routes /s2s-bosh" "/s2s-bosh not found in .env.example"
else
    pass "REVERSE_PROXY_BINDINGS routes /s2s-bosh"
fi

echo ""
echo "=== Summary: $PASS passed, $FAIL failed ==="
[ "$FAIL" -eq 0 ] && exit 0 || exit 1
