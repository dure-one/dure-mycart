#!/bin/bash
set -e

echo "=== Prosody Stack Validation ==="

# Check 1: No SQL driver errors
echo "Checking for SQL driver errors..."
if docker compose logs prosody 2>&1 | grep -q 'Driver.*not found'; then
    echo "❌ FAIL: SQL driver error still present"
    exit 1
fi
echo "✓ No SQL driver errors"

# Check 2: No Lua API deprecation warnings
echo "Checking for Lua API warnings..."
WARN_COUNT=$(docker compose logs prosody 2>&1 | grep -c 'deprecated.*Lua API' || true)
if [ "$WARN_COUNT" -gt 0 ]; then
    echo "❌ FAIL: $WARN_COUNT Lua API warnings found"
    exit 1
fi
echo "✓ No Lua API warnings"

# Check 3: Prosody is healthy
echo "Checking Prosody health..."
if ! docker inspect prosody 2>/dev/null | grep -q '"Status".*"running"'; then
    echo "❌ FAIL: Prosody not running"
    exit 1
fi
echo "✓ Prosody is running"

# Check 4: Rendered config uses sandboxed API
echo "Checking rendered config..."
if [ ! -f ../generated/proxy.cfg.lua ]; then
    echo "❌ FAIL: Rendered config not found"
    exit 1
fi
LUA_COUNT=$(grep -c 'Lua.os.getenv' ../generated/proxy.cfg.lua || true)
if [ "$LUA_COUNT" -lt 40 ]; then
    echo "❌ FAIL: Config not using sandboxed Lua API (found $LUA_COUNT, expected >40)"
    exit 1
fi
echo "✓ Config uses sandboxed Lua API ($LUA_COUNT instances)"

# Check 5: Storage is file-based (not SQL with empty driver)
echo "Checking storage backend..."
if docker compose logs prosody 2>&1 | tail -100 | grep -q 'storage.*sql'; then
    echo "⚠️  WARNING: SQL storage may be configured"
else
    echo "✓ Using file-based storage"
fi

# Check 6: Prosody listens on xmpp-proxy's C2S target port (15222)
echo "Checking Prosody C2S port 15222..."
if ! docker compose logs prosody 2>&1 | grep -q "Activated service 'c2s' on.*15222"; then
    echo "❌ FAIL: Prosody not listening on C2S port 15222 (c2s_ports misconfigured)"
    exit 1
fi
echo "✓ Prosody C2S active on 15222"

# Check 7: Prosody listens on xmpp-proxy's S2S target port (15269)
echo "Checking Prosody S2S port 15269..."
if ! docker compose logs prosody 2>&1 | grep -q "Activated service 's2s' on.*15269"; then
    echo "❌ FAIL: Prosody not listening on S2S port 15269 (s2s_ports misconfigured)"
    exit 1
fi
echo "✓ Prosody S2S active on 15269"

# Check 8: Generated config has correct proxy ports
echo "Checking generated config proxy ports..."
C2S_PORT=$(grep '^c2s_ports' ../generated/proxy.cfg.lua | grep -o '[0-9]*' || echo "")
S2S_PORT=$(grep '^s2s_ports' ../generated/proxy.cfg.lua | grep -o '[0-9]*' || echo "")
if [ "$C2S_PORT" != "15222" ]; then
    echo "❌ FAIL: c2s_ports=$C2S_PORT, expected 15222"
    exit 1
fi
if [ "$S2S_PORT" != "15269" ]; then
    echo "❌ FAIL: s2s_ports=$S2S_PORT, expected 15269"
    exit 1
fi
echo "✓ Generated config: c2s_ports=$C2S_PORT s2s_ports=$S2S_PORT"

echo ""
echo "=== All checks passed! ==="
