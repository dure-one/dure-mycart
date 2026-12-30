#!/bin/sh
# TDD tests for docker-compose.multi.yml
# Validates compose structure before deployment
set -eu

PASS=0; FAIL=0; SKIP=0
SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
COMPOSE_FILE="$SCRIPT_DIR/../docker-compose.multi.yml"
ENV_FILE="$SCRIPT_DIR/../.env.multi.example"

assert() {
  label="$1"; shift
  if eval "$@" 2>/dev/null; then
    PASS=$((PASS+1)); echo "PASS: $label"
  else
    FAIL=$((FAIL+1)); echo "FAIL: $label"
  fi
}

skip() { SKIP=$((SKIP+1)); echo "SKIP: $1"; }

if ! command -v docker >/dev/null 2>&1; then
  skip "docker not found — cannot run compose tests"
  echo ""
  echo "Results: PASS=$PASS FAIL=$FAIL SKIP=$SKIP"
  exit 0
fi

assert "compose file exists" "[ -f '$COMPOSE_FILE' ]"
assert "env.multi.example exists" "[ -f '$ENV_FILE' ]"
assert "compose yaml valid" "docker compose -f '$COMPOSE_FILE' --env-file '$ENV_FILE' config >/dev/null"

# Render YAML config and parse with PyYAML for structural assertions
CONF=""
if [ -f "$COMPOSE_FILE" ] && [ -f "$ENV_FILE" ]; then
  CONF=$(docker compose -f "$COMPOSE_FILE" --env-file "$ENV_FILE" config 2>/dev/null || echo "")
fi

# Helper: parse CONF with python yaml, run inline expression
py_check() {
  printf '%s' "$CONF" | python3 -c "
import yaml, sys
doc = yaml.safe_load(sys.stdin)
svcs = doc.get('services', {})
$1
"
}

# Services defined
assert "caddy service defined"    "py_check \"sys.exit(0 if 'caddy' in svcs else 1)\""
assert "mycart-a service defined" "py_check \"sys.exit(0 if 'mycart-a' in svcs else 1)\""
assert "mycart-b service defined" "py_check \"sys.exit(0 if 'mycart-b' in svcs else 1)\""
assert "cert-sync-a defined"      "py_check \"sys.exit(0 if 'cert-sync-a' in svcs else 1)\""
assert "cert-sync-b defined"      "py_check \"sys.exit(0 if 'cert-sync-b' in svcs else 1)\""

# Caddy specifics
assert "caddy uses docker-proxy image" \
  "py_check \"sys.exit(0 if 'caddy-docker-proxy' in str(svcs.get('caddy',{}).get('image','')) else 1)\""

assert "caddy mounts docker.sock" \
  "py_check \"sys.exit(0 if any('docker.sock' in str(v) for v in svcs.get('caddy',{}).get('volumes',[])) else 1)\""

assert "caddy_net network defined" \
  "py_check \"nets=doc.get('networks',{}); sys.exit(0 if 'caddy_net' in str(nets) else 1)\""

# mycart-a port constraints (Caddy owns 80/443)
assert "mycart-a no port 443" \
  "py_check \"p=svcs.get('mycart-a',{}).get('ports',[]); sys.exit(0 if not any('443' in str(x) for x in p) else 1)\""

# Caddy labels on mycart-a
assert "mycart-a has caddy label" \
  "py_check \"l=svcs.get('mycart-a',{}).get('labels',{}); sys.exit(0 if 'caddy' in l else 1)\""

assert "mycart-a caddy.reverse_proxy label" \
  "py_check \"l=svcs.get('mycart-a',{}).get('labels',{}); sys.exit(0 if 'upstreams' in str(l.get('caddy.reverse_proxy','')) else 1)\""

# Caddy labels on mycart-b
assert "mycart-b has caddy label" \
  "py_check \"l=svcs.get('mycart-b',{}).get('labels',{}); sys.exit(0 if 'caddy' in l else 1)\""

assert "mycart-b caddy.reverse_proxy label" \
  "py_check \"l=svcs.get('mycart-b',{}).get('labels',{}); sys.exit(0 if 'upstreams' in str(l.get('caddy.reverse_proxy','')) else 1)\""

# MYCART_HTTPS_ADDR must be empty string on both instances
assert "mycart-a MYCART_HTTPS_ADDR empty" \
  "py_check \"e=svcs.get('mycart-a',{}).get('environment',{}); sys.exit(0 if e.get('MYCART_HTTPS_ADDR','x') == '' else 1)\""

assert "mycart-b MYCART_HTTPS_ADDR empty" \
  "py_check \"e=svcs.get('mycart-b',{}).get('environment',{}); sys.exit(0 if e.get('MYCART_HTTPS_ADDR','x') == '' else 1)\""

# Different domains
assert "mycart-a and mycart-b have different MYCART_DOMAIN" \
  "py_check \"
ea=svcs.get('mycart-a',{}).get('environment',{})
eb=svcs.get('mycart-b',{}).get('environment',{})
da=ea.get('MYCART_DOMAIN','')
db=eb.get('MYCART_DOMAIN','')
sys.exit(0 if da and db and da != db else 1)
\""

# cert-sync mounts caddy_data read-only
assert "cert-sync-a mounts caddy_data:ro" \
  "py_check \"
vols=svcs.get('cert-sync-a',{}).get('volumes',[])
def is_ro(v):
    if isinstance(v, dict): return v.get('source','')=='caddy_data' and v.get('read_only',False)
    return False
sys.exit(0 if any(is_ro(v) for v in vols) else 1)
\""

# Networks
assert "mycart-a on caddy_net" \
  "py_check \"nets=svcs.get('mycart-a',{}).get('networks',{}); sys.exit(0 if 'caddy_net' in str(nets) else 1)\""

assert "mycart-b on caddy_net" \
  "py_check \"nets=svcs.get('mycart-b',{}).get('networks',{}); sys.exit(0 if 'caddy_net' in str(nets) else 1)\""

# Prosody multi-domain: space-separated virtual hosts
assert "prosody PROSODY_VIRTUAL_HOSTS has two domains" \
  "py_check \"
e=svcs.get('prosody',{}).get('environment',{})
vhosts=e.get('PROSODY_VIRTUAL_HOSTS','')
sys.exit(0 if ' ' in vhosts.strip() else 1)
\""

# .env.multi.example required vars
assert "env.multi has MYCART_DOMAIN_A" "grep -q 'MYCART_DOMAIN_A' '$ENV_FILE'"
assert "env.multi has MYCART_DOMAIN_B" "grep -q 'MYCART_DOMAIN_B' '$ENV_FILE'"
assert "env.multi has MYCART_DB_DSN_A"  "grep -q 'MYCART_DB_DSN_A'  '$ENV_FILE'"
assert "env.multi has MYCART_DB_DSN_B"  "grep -q 'MYCART_DB_DSN_B'  '$ENV_FILE'"
assert "env.multi has DATA_DIR_A"        "grep -q 'DATA_DIR_A'        '$ENV_FILE'"
assert "env.multi has DATA_DIR_B"        "grep -q 'DATA_DIR_B'        '$ENV_FILE'"

echo ""
echo "Results: PASS=$PASS FAIL=$FAIL SKIP=$SKIP"
[ "$FAIL" -eq 0 ]
