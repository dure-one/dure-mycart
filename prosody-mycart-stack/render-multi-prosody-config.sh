#!/bin/sh
# Renders templates/prosody-proxy.cfg.lua.template -> generated/proxy.cfg.lua
# using XMPP_DOMAIN_A as the primary domain (http_default_host, http_external_url, MUC).
#
# Domain-b gets its VirtualHost block from prosodyim/prosody:13.0 image via
# PROSODY_VIRTUAL_HOSTS env — not from this template. No VirtualHost ssl blocks
# are written: xmpp-proxy handles all TLS, Prosody runs plaintext internally.
#
# Delegates to render-prosody-config.sh with XMPP_DOMAIN=$XMPP_DOMAIN_A.
set -eu

repo_root="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"

# Auto-source .env.multi when run manually (docker-compose sets vars via environment:)
if [ -z "${XMPP_DOMAIN_A:-}" ] && [ -f "$repo_root/prosody-mycart-stack/.env.multi" ]; then
    XMPP_DOMAIN_A=$(grep -E '^XMPP_DOMAIN_A=' "$repo_root/prosody-mycart-stack/.env.multi" | head -1 | cut -d= -f2 | tr -d '"')
fi

: "${XMPP_DOMAIN_A:?XMPP_DOMAIN_A must be set (export it or put it in prosody-mycart-stack/.env.multi)}"

XMPP_DOMAIN="$XMPP_DOMAIN_A" sh "$repo_root/prosody-mycart-stack/render-prosody-config.sh"

echo "✓ Multi-domain Prosody config rendered with primary domain: $XMPP_DOMAIN_A"
echo "  Additional domains: configure PROSODY_VIRTUAL_HOSTS in docker-compose.multi.yml"
