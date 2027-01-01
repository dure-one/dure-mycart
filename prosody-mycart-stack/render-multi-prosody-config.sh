#!/bin/sh
# Renders templates/prosody-proxy.cfg.lua.template -> generated/proxy.cfg.lua
# using XMPP_PRIMARY_DOMAIN as the primary domain (http_default_host, http_external_url, MUC).
#
# Additional domains get their VirtualHost blocks from prosodyim/prosody:13.0 via
# PROSODY_VIRTUAL_HOSTS env — not from this template. No VirtualHost ssl blocks
# are written: xmpp-proxy handles all TLS, Prosody runs plaintext internally.
#
# Accepts XMPP_PRIMARY_DOMAIN (new) or XMPP_DOMAIN_A (legacy backward compat).
# Delegates to render-prosody-config.sh with XMPP_DOMAIN=$XMPP_PRIMARY_DOMAIN.
set -eu

repo_root="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"

# Accept XMPP_PRIMARY_DOMAIN (new name) or XMPP_DOMAIN_A (legacy backward compat)
if [ -z "${XMPP_PRIMARY_DOMAIN:-}" ] && [ -n "${XMPP_DOMAIN_A:-}" ]; then
    XMPP_PRIMARY_DOMAIN="$XMPP_DOMAIN_A"
fi

# Auto-source .env.infra when run manually (docker-compose sets vars via environment:)
if [ -z "${XMPP_PRIMARY_DOMAIN:-}" ] && [ -f "$repo_root/prosody-mycart-stack/.env.infra" ]; then
    XMPP_PRIMARY_DOMAIN=$(grep -E '^XMPP_PRIMARY_DOMAIN=' "$repo_root/prosody-mycart-stack/.env.infra" | head -1 | cut -d= -f2 | tr -d '"')
fi

# Legacy fallback: .env.multi with XMPP_DOMAIN_A key
if [ -z "${XMPP_PRIMARY_DOMAIN:-}" ] && [ -f "$repo_root/prosody-mycart-stack/.env.multi" ]; then
    XMPP_PRIMARY_DOMAIN=$(grep -E '^XMPP_DOMAIN_A=' "$repo_root/prosody-mycart-stack/.env.multi" | head -1 | cut -d= -f2 | tr -d '"')
fi

: "${XMPP_PRIMARY_DOMAIN:?XMPP_PRIMARY_DOMAIN must be set (export it, put it in .env.infra, or set XMPP_DOMAIN_A for legacy)}"

XMPP_DOMAIN="$XMPP_PRIMARY_DOMAIN" sh "$repo_root/prosody-mycart-stack/render-prosody-config.sh"

echo "✓ Multi-domain Prosody config rendered with primary domain: $XMPP_PRIMARY_DOMAIN"
echo "  Additional domains: configure PROSODY_VIRTUAL_HOSTS in .env.infra"
