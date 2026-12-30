#!/bin/sh
# Deploy or manage a single mycart domain instance.
#
# Usage:
#   DOMAIN=shop.example.com sh deploy-domain.sh [up|down|restart|ps|logs]
#
# Before first run:
#   cp .env.instance.example .env.instance
#   # Edit .env.instance: set MYCART_DOMAIN, XMPP_DOMAIN, DATA_DIR, etc.
#   # Also add the domain to PROSODY_VIRTUAL_HOSTS in .env.infra and re-run:
#   #   docker compose -f docker-compose.infra.yml --env-file .env.infra up -d prosody
#
# Project naming: dots in the domain are replaced with underscores.
#   shop-a.example.com → mycart_shop-a_example_com
set -eu

DOMAIN="${DOMAIN:?DOMAIN must be set (e.g. DOMAIN=shop.example.com sh deploy-domain.sh up)}"
CMD="${1:-up}"
SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
ENV_FILE="$SCRIPT_DIR/.env.instance"
COMPOSE_FILE="$SCRIPT_DIR/docker-compose.instance.yml"

# Sanitize domain for Docker Compose project name (replace dots with underscores)
PROJECT="mycart_$(echo "$DOMAIN" | tr '.' '_')"

if [ ! -f "$ENV_FILE" ]; then
  echo "ERROR: $ENV_FILE not found." >&2
  echo "  cp $SCRIPT_DIR/.env.instance.example $ENV_FILE" >&2
  echo "  # Edit .env.instance with your domain settings" >&2
  exit 1
fi

if [ ! -f "$COMPOSE_FILE" ]; then
  echo "ERROR: $COMPOSE_FILE not found." >&2
  exit 1
fi

case "$CMD" in
  up)
    docker compose -p "$PROJECT" -f "$COMPOSE_FILE" --env-file "$ENV_FILE" up -d
    echo ""
    echo "Instance deployed: $DOMAIN (project: $PROJECT)"
    echo "If this is a new domain, also add it to PROSODY_VIRTUAL_HOSTS in .env.infra and run:"
    echo "  docker compose -f docker-compose.infra.yml --env-file .env.infra up -d prosody"
    ;;
  down)
    docker compose -p "$PROJECT" -f "$COMPOSE_FILE" --env-file "$ENV_FILE" down
    ;;
  restart)
    docker compose -p "$PROJECT" -f "$COMPOSE_FILE" --env-file "$ENV_FILE" restart
    ;;
  ps)
    docker compose -p "$PROJECT" -f "$COMPOSE_FILE" --env-file "$ENV_FILE" ps
    ;;
  logs)
    docker compose -p "$PROJECT" -f "$COMPOSE_FILE" --env-file "$ENV_FILE" logs -f
    ;;
  *)
    echo "Usage: DOMAIN=example.com sh deploy-domain.sh [up|down|restart|ps|logs]" >&2
    exit 1
    ;;
esac
