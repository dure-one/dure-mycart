#!/bin/sh
# Renders templates/prosody-proxy.cfg.lua.template -> generated/proxy.cfg.lua,
# substituting ${XMPP_DOMAIN} from the environment.
#
# This is a standalone script, not inlined into docker-compose.yaml's
# `command:`, because docker compose interpolates ${VAR} syntax found
# anywhere in a compose file's `command:` string - including inside a sed
# pattern meant to match that literal text in the template - regardless of
# backslash-escaping. Keeping the substitution logic in a real file sidesteps
# that entirely, since compose never parses file contents it just mounts.
set -eu

repo_root="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"

# Auto-source .env when run manually (docker-compose sets vars via env_file)
if [ -z "${XMPP_DOMAIN:-}" ] && [ -f "$repo_root/prosody-mycart-stack/.env" ]; then
    XMPP_DOMAIN=$(grep -E '^XMPP_DOMAIN=' "$repo_root/prosody-mycart-stack/.env" | head -1 | cut -d= -f2 | tr -d '"')
fi

: "${XMPP_DOMAIN:?XMPP_DOMAIN must be set in .env}"
template="$repo_root/prosody-mycart-stack/templates/prosody-proxy.cfg.lua.template"
out_dir="$repo_root/generated"
out_file="$out_dir/proxy.cfg.lua"

mkdir -p "$out_dir"
sed "s|\${XMPP_DOMAIN}|$XMPP_DOMAIN|g" "$template" > "$out_file"

echo "✓ Rendered proxy.cfg.lua for domain: $XMPP_DOMAIN"
