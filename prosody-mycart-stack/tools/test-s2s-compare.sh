#!/bin/sh
# TDD: structural invariants across DirectTLS (mod_s2s), BOSH (mod_bosh_s2s),
# and WebSocket (mod_websocket_s2s).
#
# All assertions are static (grep-based); no live server required.
# Run from repo root or prosody-mycart-stack/.
#
# Usage: sh tools/test-s2s-compare.sh

BOSH="$(dirname "$0")/../custom-modules/mod_bosh_s2s.lua"
WS="$(dirname "$0")/../custom-modules/mod_websocket_s2s.lua"

PASS=0; FAIL=0
pass() { printf '  PASS  %s\n' "$1"; PASS=$((PASS+1)); }
fail() { printf '  FAIL  %s\n' "$1"; FAIL=$((FAIL+1)); }

for f in "$BOSH" "$WS"; do
  if [ ! -f "$f" ]; then
    printf 'MISSING: %s\n' "$f"
    exit 1
  fi
done

# ---------------------------------------------------------------------------
printf '\n=== 1. db_verify guard: BOSH must NOT have it; WS must have it ===\n'

if grep -q 'if session\.db_verify then return; end' "$BOSH"; then
  fail "BOSH: db_verify early-return guard still present (breaks Cloudflare dialback)"
else
  pass "BOSH: db_verify guard absent — verify sessions routed via BOSH"
fi

if grep -q 'if session\.db_verify then return; end' "$WS"; then
  pass "WS: db_verify guard present — verify sessions intentionally bypass WS"
else
  fail "WS: db_verify guard missing — verify sessions may enter WS (framing mismatch)"
fi

# ---------------------------------------------------------------------------
printf '\n=== 2. Hook priorities: WS p100 > BOSH p90 ===\n'

# WS: hook body closes with "end, 100);" (priority on closing line, not opening)
if grep -q 's2sout-pre-connect' "$WS" && grep -q 'end, 100);' "$WS"; then
  pass "WS: s2sout-pre-connect registered at priority 100"
else
  fail "WS: s2sout-pre-connect priority 100 not found"
fi

# BOSH: standalone hook closes with "end, 90);" (priority on closing line, not opening)
if grep -q 's2sout-pre-connect' "$BOSH" && grep -q 'end, 90);' "$BOSH"; then
  pass "BOSH: s2sout-pre-connect registered at priority 90"
else
  fail "BOSH: s2sout-pre-connect priority 90 not found"
fi

# ---------------------------------------------------------------------------
printf '\n=== 3. WS fires s2sout-pre-connect-bosh as fallback ===\n'

if grep -q '"s2sout-pre-connect-bosh"' "$WS"; then
  pass "WS: fires s2sout-pre-connect-bosh fallback event"
else
  fail "WS: s2sout-pre-connect-bosh fallback missing — no path from WS to BOSH"
fi

if grep -q '"s2sout-pre-connect-bosh"' "$BOSH"; then
  pass "BOSH: listens on s2sout-pre-connect-bosh hook"
else
  fail "BOSH: s2sout-pre-connect-bosh hook missing"
fi

# ---------------------------------------------------------------------------
printf '\n=== 4. Bidi deferral: only BOSH defers via _bidi_pending ===\n'

if grep -q '_bidi_pending' "$BOSH"; then
  pass "BOSH: _bidi_pending deferral present"
else
  fail "BOSH: _bidi_pending missing — <bidi/> fires before auth (breaks bidi on dialback)"
fi

# BOSH must replay _bidi_pending in s2s-authenticated hook
if grep -q '"s2s-authenticated"' "$BOSH" && grep -q 'replaying deferred' "$BOSH"; then
  pass "BOSH: s2s-authenticated hook replays deferred <bidi/>"
else
  fail "BOSH: bidi replay in s2s-authenticated missing"
fi

if grep -q '_bidi_pending' "$WS"; then
  fail "WS: unexpected _bidi_pending in WS module (bidi handled by mod_s2s)"
else
  pass "WS: no _bidi_pending — mod_s2s handles bidi inline for WS"
fi

# ---------------------------------------------------------------------------
printf '\n=== 5. SSRF guards in endpoint discovery ===\n'

if grep -q 'bosh_url_valid_for_domain' "$BOSH"; then
  pass "BOSH: SSRF guard bosh_url_valid_for_domain present"
else
  fail "BOSH: SSRF guard missing from BOSH discovery"
fi

if grep -q 'ws_url_valid_for_domain' "$WS"; then
  pass "WS: SSRF guard ws_url_valid_for_domain present"
else
  fail "WS: SSRF guard missing from WS discovery"
fi

# Both must require https/wss only
if grep -qE "SSRF rejected|not HTTPS" "$BOSH"; then
  pass "BOSH: SSRF rejection log message present"
else
  fail "BOSH: SSRF rejection log missing"
fi

# ---------------------------------------------------------------------------
printf '\n=== 6. Transport wiring: fake_conn (BOSH) vs setlistener (WS) ===\n'

if grep -q 'fake_conn' "$BOSH"; then
  pass "BOSH: uses fake_conn for HTTP-backed write buffer"
else
  fail "BOSH: fake_conn absent — session write path broken"
fi

if grep -q 'setlistener' "$WS"; then
  pass "WS: uses conn:setlistener to rewire real TCP conn"
else
  fail "WS: setlistener absent — WS session not wired to s2s listener"
fi

# BOSH must NOT use setlistener (different wiring); WS must NOT use fake_conn
if grep -q 'setlistener' "$BOSH"; then
  fail "BOSH: unexpected setlistener found"
else
  pass "BOSH: no setlistener (correct — uses fake_conn)"
fi

if grep -q 'fake_conn' "$WS"; then
  fail "WS: unexpected fake_conn found"
else
  pass "WS: no fake_conn (correct — uses setlistener)"
fi

# ---------------------------------------------------------------------------
printf '\n=== 7. Endpoint discovery via host-meta.json ===\n'

if grep -q 'host-meta.json' "$BOSH"; then
  pass "BOSH: discovers endpoint via /.well-known/host-meta.json"
else
  fail "BOSH: host-meta.json discovery missing"
fi

if grep -q 'host-meta.json' "$WS"; then
  pass "WS: discovers endpoint via /.well-known/host-meta.json"
else
  fail "WS: host-meta.json discovery missing"
fi

# ---------------------------------------------------------------------------
printf '\n=== 8. Rate limiting ===\n'

if grep -q 'max_sessions_per_domain' "$BOSH"; then
  pass "BOSH: per-domain session cap present"
else
  fail "BOSH: per-domain session cap missing"
fi

if grep -q 'max_ws_per_host' "$WS"; then
  pass "WS: per-IP session cap present"
else
  fail "WS: per-IP session cap missing"
fi

# ---------------------------------------------------------------------------
printf '\n=== 9. Browser CORS Origin guard (WS only) ===\n'

if grep -qE 'Origin|origin' "$WS" && grep -q 'https\?://' "$WS"; then
  pass "WS: browser-style Origin header rejection present"
else
  fail "WS: Origin CORS guard missing (browser-initiated WS S2S possible)"
fi

# ---------------------------------------------------------------------------
printf '\n=== 10. s2s_bosh_idle_timeout / keepalive ===\n'

if grep -q 's2s_bosh_idle_timeout\|idle_timer' "$BOSH"; then
  pass "BOSH: idle timeout / timer present"
else
  fail "BOSH: idle timeout missing (session may hang silently)"
fi

if grep -q 'keepalive\|s2s-read-timeout' "$WS"; then
  pass "WS: keepalive / read-timeout hook present"
else
  fail "WS: keepalive missing"
fi

# ---------------------------------------------------------------------------
printf '\n=== 11. B1: BOSH rejects empty from_host (session flood fix) ===\n'

# Must have an improper-addressing reject when from_host is ""
# Old code: "if from_host ~= "" then" (skips cap → unlimited sessions)
# New code: reject with improper-addressing when from_host is empty
if grep -q 'improper-addressing' "$BOSH" && \
   grep -qE 'from_host == ""' "$BOSH"; then
  pass "BOSH: empty from_host rejected with improper-addressing"
else
  fail "BOSH: empty from_host NOT rejected — session flood bypass still possible"
fi

# The cap check must NOT be nested inside "if from_host ~= \"\"" (the bypass pattern).
# Check: domain_count cap logic is not guarded by from_host ~= "".
# The old bypass was: "if from_host ~= \"\" then\n...domain_count >= max_sessions_per_domain".
# After fix: domain_count check is at top-level (from_host="" was rejected earlier).
if grep -A3 'Per-domain session cap' "$BOSH" | grep -q 'from_host ~= ""'; then
  fail "BOSH: per-domain cap still guarded by 'from_host ~= \"\"' (bypass still present)"
else
  pass "BOSH: per-domain cap not guarded by from_host — applies unconditionally"
fi

# ---------------------------------------------------------------------------
printf '\n=== 12. B2: BOSH discovery blocks HTTP redirects ===\n'

if grep -q 'max_redirects' "$BOSH"; then
  pass "BOSH: max_redirects set in discovery HTTP request (SSRF redirect blocked)"
else
  fail "BOSH: max_redirects missing — HTTP redirects in host-meta discovery not blocked"
fi

# ---------------------------------------------------------------------------
printf '\n=== 13. B3: BOSH s2s-destroyed hook decrements domain counter ===\n'

if grep -q '"s2s-destroyed"' "$BOSH"; then
  pass "BOSH: s2s-destroyed hook present (sessions_by_domain counter decremented on timeout)"
else
  fail "BOSH: s2s-destroyed hook missing — domain counter leaks on inactivity timeout"
fi

# ---------------------------------------------------------------------------
printf '\n=== 14. W1: WS outbound TLS requires secure connection ===\n'

# allow_insecure = true allows TLS downgrade; must be false
if grep -q 'allow_insecure = false' "$WS"; then
  pass "WS: allow_insecure = false — outbound TLS cert failure aborts connection"
else
  fail "WS: allow_insecure not false — TLS failure may silently downgrade outbound connection"
fi

if grep -q 'allow_insecure = true' "$WS"; then
  fail "WS: allow_insecure = true still present"
else
  pass "WS: allow_insecure = true removed"
fi

# ---------------------------------------------------------------------------
printf '\n=== 15. B4: BOSH handles xmpp:restart — avoids Cloudflare 30s hold ===\n'

# Prosody expat stores xmpp:restart as xmlns_xbosh.."\1restart" (NS+SOH+local)
if grep -qF 'xmlns_xbosh .. "\1restart"' "$BOSH"; then
  pass "BOSH: xmpp:restart detected and handled (features sent immediately, no 30s hold)"
else
  fail "BOSH: xmpp:restart not handled — stream restart holds request for bosh_wait seconds (Cloudflare 500)"
fi

# ---------------------------------------------------------------------------
printf '\n=== Results: %d passed, %d failed ===\n' "$PASS" "$FAIL"
[ "$FAIL" -eq 0 ]
