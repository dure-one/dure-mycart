#!/usr/bin/env bash
# Test: mod_websocket_s2s.lua correctness (XEP-0468)
# TDD — run before and after fixes; all tests must pass in CI.
#
# Usage:
#   bash tests/test_websocket_s2s_module.sh
#   PROSODY_HOST=172.19.0.2:5280 bash tests/test_websocket_s2s_module.sh  (live)

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
MODULE="$SCRIPT_DIR/../custom-modules/mod_websocket_s2s.lua"
OLD_MODULE="$SCRIPT_DIR/../custom-modules/mod_s2s_websocket.lua"
TEMPLATE="$SCRIPT_DIR/../templates/prosody-proxy.cfg.lua.template"
PASS=0; FAIL=0

pass() { echo "✓ PASS: $1"; PASS=$((PASS+1)); }
fail() { echo "✗ FAIL: $1"; echo "  $2"; FAIL=$((FAIL+1)); }

echo "=== mod_websocket_s2s.lua — static analysis ==="

# --- Old filename gone ---
[ ! -f "$OLD_MODULE" ] \
    && pass "Old mod_s2s_websocket.lua removed" \
    || fail "Old mod_s2s_websocket.lua removed" "File still exists: $OLD_MODULE"

# --- Module file exists ---
if [ ! -f "$MODULE" ]; then
    fail "Module file exists" "$MODULE not found"
    exit 1
fi
pass "Module file exists"

# --- XEP-0468 framing namespace (must be -server variant, NOT plain xmpp-framing) ---
if grep -q 'xmlns_framing.*urn:ietf:params:xml:ns:xmpp-framing"' "$MODULE"; then
    fail "XEP-0468 framing namespace" \
        "Found c2s framing NS urn:ietf:params:xml:ns:xmpp-framing; must be urn:ietf:params:xml:ns:xmpp-framing-server"
elif grep -q 'xmpp-framing-server' "$MODULE"; then
    pass "XEP-0468 framing namespace (xmpp-framing-server)"
else
    fail "XEP-0468 framing namespace" "xmlns_framing not found in module"
fi

# --- Module depends on s2s, not c2s ---
if grep -q 'module:depends("c2s")' "$MODULE"; then
    fail "Module depends on s2s" "Found module:depends(\"c2s\"); XEP-0468 s2s module must depend on s2s"
elif grep -q 'module:depends("s2s")' "$MODULE"; then
    pass "Module depends on s2s"
else
    fail "Module depends on s2s" "No module:depends(\"s2s\") found"
fi

# --- XML escaping: must use oc:top_tag() not raw string concat for attributes ---
# Raw concat pattern: oc.attr.from .. "'"  (or similar)
if grep -qE "oc\.attr\.(from|to|version|id)\s*\.\." "$MODULE"; then
    fail "XML-safe attribute serialization" \
        "filter_open_close concatenates oc.attr.* directly into XML string — XSS/injection risk. Use oc:top_tag() instead."
else
    pass "XML-safe attribute serialization (no raw attr concat)"
fi

# --- Uses oc:top_tag() for open frame conversion ---
if ! grep -q 'top_tag' "$MODULE"; then
    fail "Safe open-frame serialization via top_tag()" \
        "filter_open_close must call oc:top_tag() so Prosody's serializer escapes attribute values"
else
    pass "Safe open-frame serialization via top_tag()"
fi

# --- filter_open_close renames element to stream:stream ---
if ! grep -q '"stream:stream"' "$MODULE"; then
    fail "filter_open_close renames <open> to <stream:stream>" "Name change missing"
else
    pass "filter_open_close renames <open> to <stream:stream>"
fi

# --- jabber:server xmlns is set ---
if ! grep -q 'xmlns_server' "$MODULE"; then
    fail "xmlns jabber:server declared" "xmlns_server missing"
else
    pass "xmlns jabber:server declared"
fi

# --- dialback namespace present ---
if ! grep -q 'xmlns_dialback' "$MODULE"; then
    fail "xmlns:db dialback namespace declared" "xmlns_dialback missing"
else
    pass "xmlns:db dialback namespace declared"
fi

# --- keepalive ping registered for s2s-read-timeout (not c2s) ---
if grep -q '"c2s-read-timeout"' "$MODULE"; then
    fail "Keepalive hooked on s2s-read-timeout" \
        "Found c2s-read-timeout hook; must use s2s-read-timeout for s2s module"
elif grep -q '"s2s-read-timeout"' "$MODULE"; then
    pass "Keepalive hooked on s2s-read-timeout"
else
    fail "Keepalive hooked on s2s-read-timeout" "No s2s-read-timeout hook found"
fi

# --- HTTP path exposed ---
if ! grep -q 'xmpp-s2s-websocket\|s2s.websocket\|s2s-websocket' "$MODULE"; then
    fail "HTTP endpoint path defined" "No s2s-websocket path found"
else
    pass "HTTP endpoint path defined"
fi

echo ""
echo "=== Config template ==="

# --- Template enables websocket_s2s ---
if ! grep -q '"websocket_s2s"' "$TEMPLATE"; then
    fail "Template enables websocket_s2s" "modules_enabled:append{\"websocket_s2s\"} not found"
else
    pass "Template enables websocket_s2s"
fi

# --- Template sets consider_websocket_s2s_secure ---
if ! grep -q 'consider_websocket_s2s_secure' "$TEMPLATE"; then
    fail "consider_websocket_s2s_secure set in template" "Option missing"
else
    pass "consider_websocket_s2s_secure set in template"
fi

# --- Template wraps websocket_s2s in PROSODY_ENABLE_WEBSOCKET conditional ---
if ! grep -q 'PROSODY_ENABLE_WEBSOCKET' "$TEMPLATE"; then
    fail "Template uses PROSODY_ENABLE_WEBSOCKET conditional" "Conditional not found"
else
    pass "Template uses PROSODY_ENABLE_WEBSOCKET conditional"
fi

echo ""
echo "=== Outbound S2S WebSocket discovery (XEP-0468) ==="

# --- discover_s2s_ws function defined ---
if ! grep -q 'discover_s2s_ws' "$MODULE"; then
    fail "discover_s2s_ws function defined" "Function missing"
else
    pass "discover_s2s_ws function defined"
fi

# --- s2s-websocket rel constant present ---
if ! grep -q 'urn:xmpp:alt-connections:s2s-websocket' "$MODULE"; then
    fail "s2s-websocket rel constant present" "rel_s2s_ws constant missing"
else
    pass "s2s-websocket rel constant present"
fi

# --- Fetches host-meta.json ---
if ! grep -q 'host-meta.json' "$MODULE"; then
    fail "Fetches host-meta.json" "host-meta.json URL pattern not found"
else
    pass "Fetches host-meta.json"
fi

# --- Enforces wss:// (rejects plain ws://) ---
if ! grep -q '"^wss://"' "$MODULE"; then
    fail "Enforces wss:// for outbound endpoints" "wss:// pattern check missing"
else
    pass "Enforces wss:// for outbound endpoints"
fi

# --- Endpoint cache declared ---
if ! grep -q 'endpoint_cache' "$MODULE"; then
    fail "Endpoint cache declared" "endpoint_cache table missing"
else
    pass "Endpoint cache declared"
fi

# --- Outbound S2S hook registered ---
if ! grep -qE '"s2sout-created"|"s2sout-connecting"' "$MODULE"; then
    fail "Outbound S2S hook registered" "No s2sout-created or s2sout-connecting hook found"
else
    pass "Outbound S2S hook registered"
fi

# --- Falls back to nil on miss ---
if ! grep -q 'callback(nil)' "$MODULE"; then
    fail "Discovery falls back to nil on miss" "callback(nil) fallback missing"
else
    pass "Discovery falls back to nil on miss"
fi

# --- Negative cache TTL (avoid hammering unreachable servers) ---
if ! grep -qE 'cache_negative_ttl|negative.*ttl|600' "$MODULE"; then
    fail "Negative cache TTL present" "Short TTL for failed lookups missing"
else
    pass "Negative cache TTL present"
fi

echo ""
echo "=== Summary: $PASS passed, $FAIL failed ==="
[ "$FAIL" -eq 0 ] && exit 0 || exit 1
