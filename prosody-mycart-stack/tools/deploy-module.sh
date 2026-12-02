#!/usr/bin/env bash
# Deploy a Prosody Lua module to the remote server without going through CI.
# Writes the file to the host bind-mount path and restarts the prosody container.
#
# Usage: ./deploy-module.sh [module.lua]
#
# Env vars:
#   DEPLOY_HOST        SSH target (default: root@35.212.193.170)
#   DEPLOY_KEY         Path to SSH private key (optional; uses ssh-agent if unset)
#   PROSODY_CONTAINER  Docker container name (default: prosody)
#   HOST_MODULE_DIR    Host-side bind-mount path

set -euo pipefail

MODULE_FILE="${1:-$(dirname "$0")/../custom-modules/mod_websocket_s2s.lua}"
MODULE_FILE="$(realpath "$MODULE_FILE")"
MODULE_NAME="$(basename "$MODULE_FILE" .lua)"

DEPLOY_HOST="${DEPLOY_HOST:-root@35.212.193.170}"
PROSODY_CONTAINER="${PROSODY_CONTAINER:-prosody}"
# Host path bind-mounted into container as /usr/lib/prosody/custom (ro inside container)
HOST_MODULE_DIR="${HOST_MODULE_DIR:-/srv/dure-mycart/prosody-mycart-stack/custom-modules}"

SSH_OPTS="-o StrictHostKeyChecking=no -o BatchMode=yes"
if [[ -n "${DEPLOY_KEY:-}" ]]; then
    SSH_OPTS="$SSH_OPTS -i $DEPLOY_KEY"
fi

echo "→ deploying $MODULE_NAME to $DEPLOY_HOST"
ssh $SSH_OPTS "$DEPLOY_HOST" "cat > ${HOST_MODULE_DIR}/${MODULE_NAME}.lua" < "$MODULE_FILE"

echo "→ restarting $PROSODY_CONTAINER"
ssh $SSH_OPTS "$DEPLOY_HOST" "docker restart ${PROSODY_CONTAINER}"

echo "→ done"
