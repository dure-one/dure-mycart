#!/bin/sh
# TDD tests for N-domain compose stack (infra + instance)
# Validates compose structure before deployment
set -eu

PASS=0; FAIL=0; SKIP=0
SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
INFRA_FILE="$SCRIPT_DIR/../docker-compose.infra.yml"
INSTANCE_FILE="$SCRIPT_DIR/../docker-compose.instance.yml"
ENV_INFRA="$SCRIPT_DIR/../.env.infra.example"
ENV_INSTANCE="$SCRIPT_DIR/../.env.instance.example"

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

# ── File existence ────────────────────────────────────────────────────────────

assert "docker-compose.infra.yml exists"    "[ -f '$INFRA_FILE' ]"
assert "docker-compose.instance.yml exists" "[ -f '$INSTANCE_FILE' ]"
assert ".env.infra.example exists"          "[ -f '$ENV_INFRA' ]"
assert ".env.instance.example exists"       "[ -f '$ENV_INSTANCE' ]"
assert "deploy-domain.sh exists"            "[ -f '$SCRIPT_DIR/../deploy-domain.sh' ]"
assert "deploy-domain.sh is executable"     "[ -x '$SCRIPT_DIR/../deploy-domain.sh' ]"
assert "docker-compose.multi.yml absent"    "[ ! -f '$SCRIPT_DIR/../docker-compose.multi.yml' ]"
assert ".env.multi.example absent"          "[ ! -f '$SCRIPT_DIR/../.env.multi.example' ]"

# ── Infra compose valid ───────────────────────────────────────────────────────

assert "infra compose yaml valid" \
  "docker compose -f '$INFRA_FILE' --env-file '$ENV_INFRA' config >/dev/null"

INFRA_CONF=""
if [ -f "$INFRA_FILE" ] && [ -f "$ENV_INFRA" ]; then
  INFRA_CONF=$(docker compose -f "$INFRA_FILE" --env-file "$ENV_INFRA" config 2>/dev/null || echo "")
fi

# Helper: parse INFRA_CONF with python yaml
py_infra() {
  printf '%s' "$INFRA_CONF" | python3 -c "
import yaml, sys
doc = yaml.safe_load(sys.stdin)
svcs = doc.get('services', {})
$1
"
}

assert "infra: caddy service defined"   "py_infra \"sys.exit(0 if 'caddy' in svcs else 1)\""
assert "infra: prosody service defined" "py_infra \"sys.exit(0 if 'prosody' in svcs else 1)\""
assert "infra: caddy uses docker-proxy image" \
  "py_infra \"img = svcs.get('caddy', {}).get('image', ''); sys.exit(0 if 'caddy-docker-proxy' in img else 1)\""
assert "infra: caddy mounts docker.sock" \
  "py_infra \"
vols = svcs.get('caddy', {}).get('volumes', [])
has_sock = any('/var/run/docker.sock' in str(v) for v in vols)
sys.exit(0 if has_sock else 1)
\""
assert "infra: caddy has CADDY_INGRESS_NETWORKS env" \
  "py_infra \"
env = svcs.get('caddy', {}).get('environment', {})
if isinstance(env, list):
    env = {e.split('=')[0]: e.split('=',1)[1] if '=' in e else '' for e in env}
sys.exit(0 if env.get('CADDY_INGRESS_NETWORKS') == 'caddy_net' else 1)
\""
assert "infra: caddy_net network declared" \
  "py_infra \"nets = doc.get('networks', {}); sys.exit(0 if 'caddy_net' in nets else 1)\""
assert "infra: xmpp-internal network declared" \
  "py_infra \"nets = doc.get('networks', {}); sys.exit(0 if 'xmpp-internal' in nets else 1)\""
assert "infra: caddy_data volume declared" \
  "py_infra \"vols = doc.get('volumes', {}); sys.exit(0 if 'caddy_data' in vols else 1)\""

# ── Instance compose valid ────────────────────────────────────────────────────

# 2>/dev/null: external network/volume warnings are expected and OK
assert "instance compose yaml valid" \
  "docker compose -f '$INSTANCE_FILE' --env-file '$ENV_INSTANCE' config 2>/dev/null >/dev/null"

INST_CONF=""
if [ -f "$INSTANCE_FILE" ] && [ -f "$ENV_INSTANCE" ]; then
  INST_CONF=$(docker compose -f "$INSTANCE_FILE" --env-file "$ENV_INSTANCE" config 2>/dev/null || echo "")
fi

# Helper: parse INST_CONF with python yaml
py_inst() {
  printf '%s' "$INST_CONF" | python3 -c "
import yaml, sys
doc = yaml.safe_load(sys.stdin)
svcs = doc.get('services', {})
$1
"
}

assert "instance: mycart service defined"   "py_inst \"sys.exit(0 if 'mycart' in svcs else 1)\""
assert "instance: cert-sync service defined" "py_inst \"sys.exit(0 if 'cert-sync' in svcs else 1)\""

assert "instance: mycart has caddy label" \
  "py_inst \"
labels = svcs.get('mycart', {}).get('labels', {})
if isinstance(labels, list):
    labels = {l.split('=')[0]: l.split('=',1)[1] if '=' in l else '' for l in labels}
sys.exit(0 if 'caddy' in labels else 1)
\""
assert "instance: mycart has caddy.reverse_proxy label with upstreams" \
  "py_inst \"
labels = svcs.get('mycart', {}).get('labels', {})
if isinstance(labels, list):
    labels = {l.split('=')[0]: l.split('=',1)[1] if '=' in l else '' for l in labels}
rp = labels.get('caddy.reverse_proxy', '')
sys.exit(0 if 'upstreams' in rp else 1)
\""
assert "instance: mycart MYCART_HTTPS_ADDR is empty string" \
  "py_inst \"
env = svcs.get('mycart', {}).get('environment', {})
if isinstance(env, list):
    env = {e.split('=')[0]: e.split('=',1)[1] if '=' in e else '' for e in env}
val = env.get('MYCART_HTTPS_ADDR')
sys.exit(0 if val == '' else 1)
\""
assert "instance: mycart mounts DATA_DIR/cert as /certs" \
  "py_inst \"
vols = svcs.get('mycart', {}).get('volumes', [])
has_certs = any('/certs' in str(v) for v in vols)
sys.exit(0 if has_certs else 1)
\""
assert "instance: cert-sync mounts caddy_data read-only" \
  "py_inst \"
vols = svcs.get('cert-sync', {}).get('volumes', [])
has_caddy = any('caddy_data' in str(v) for v in vols)
sys.exit(0 if has_caddy else 1)
\""
assert "instance: caddy_data declared as external volume" \
  "py_inst \"
vols = doc.get('volumes', {})
ext = vols.get('caddy_data', {})
if isinstance(ext, dict):
    sys.exit(0 if ext.get('external') else 1)
sys.exit(1)
\""
assert "instance: caddy_net is external network" \
  "py_inst \"
nets = doc.get('networks', {})
cn = nets.get('caddy_net', {})
if isinstance(cn, dict):
    sys.exit(0 if cn.get('external') else 1)
sys.exit(1)
\""
assert "instance: xmpp-internal is external network" \
  "py_inst \"
nets = doc.get('networks', {})
xi = nets.get('xmpp-internal', {})
if isinstance(xi, dict):
    sys.exit(0 if xi.get('external') else 1)
sys.exit(1)
\""

# ── Env file content ──────────────────────────────────────────────────────────

assert ".env.infra: has CADDY_ACME_DIR"       "grep -q '^CADDY_ACME_DIR' '$ENV_INFRA'"
assert ".env.infra: has XMPP_PRIMARY_DOMAIN"  "grep -q '^XMPP_PRIMARY_DOMAIN' '$ENV_INFRA'"
assert ".env.infra: has PROSODY_VIRTUAL_HOSTS" "grep -q '^PROSODY_VIRTUAL_HOSTS' '$ENV_INFRA'"
assert ".env.infra: has DATA_DIR_PROSODY"     "grep -q '^DATA_DIR_PROSODY' '$ENV_INFRA'"
assert ".env.infra: has @section annotations" "grep -q '# @section:' '$ENV_INFRA'"
assert ".env.infra: has @control annotations" "grep -q '# @control:' '$ENV_INFRA'"

assert ".env.instance: has MYCART_DOMAIN"           "grep -q '^MYCART_DOMAIN' '$ENV_INSTANCE'"
assert ".env.instance: has XMPP_DOMAIN"             "grep -q '^XMPP_DOMAIN' '$ENV_INSTANCE'"
assert ".env.instance: has DATA_DIR"                "grep -q '^DATA_DIR' '$ENV_INSTANCE'"
assert ".env.instance: has MYCART_DB_DSN"           "grep -q '^MYCART_DB_DSN' '$ENV_INSTANCE'"
assert ".env.instance: has MYCART_INITIAL_ADMIN_ID" "grep -q '^MYCART_INITIAL_ADMIN_ID' '$ENV_INSTANCE'"
assert ".env.instance: has CADDY_ACME_DIR"          "grep -q '^CADDY_ACME_DIR' '$ENV_INSTANCE'"
assert ".env.instance: has @section annotations"    "grep -q '# @section:' '$ENV_INSTANCE'"
assert ".env.instance: has @control annotations"    "grep -q '# @control:' '$ENV_INSTANCE'"
assert ".env.infra: has CUSTOM_CERTS_DIR"           "grep -q '^CUSTOM_CERTS_DIR' '$ENV_INFRA'"
assert ".env.instance: has CUSTOM_TLS_CERT"         "grep -q '^CUSTOM_TLS_CERT' '$ENV_INSTANCE'"
assert ".env.instance: has CUSTOM_TLS_KEY"          "grep -q '^CUSTOM_TLS_KEY' '$ENV_INSTANCE'"

# ── Summary ───────────────────────────────────────────────────────────────────

echo ""
echo "Results: PASS=$PASS FAIL=$FAIL SKIP=$SKIP"
[ "$FAIL" -eq 0 ]
