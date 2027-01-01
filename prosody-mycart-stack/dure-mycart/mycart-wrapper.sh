#!/bin/busybox sh
# Wrapper to set environment variables for dure-mycart
# Horust v0.1.13 doesn't properly pass [environment] section to child processes

export MYCART_DOMAIN="${MYCART_DOMAIN}"
export MYCART_DEV_MODE="${MYCART_DEV_MODE}"
export MYCART_HTTP_ADDR="${MYCART_HTTP_ADDR}"
export MYCART_HTTPS_ADDR="${MYCART_HTTPS_ADDR}"
export GIN_MODE="${GIN_MODE:-release}"
export REVERSE_PROXY_BINDINGS="${REVERSE_PROXY_BINDINGS}"
export ACME_PROVIDER="${ACME_PROVIDER}"
export ACME_DIRECTORY_URL="${ACME_DIRECTORY_URL}"
export ACME_EMAIL="${ACME_EMAIL}"
export ACME_STAGING="${ACME_STAGING}"
export GTS_EAB_KID="${GTS_EAB_KID}"
export GTS_EAB_HMAC_KEY="${GTS_EAB_HMAC_KEY}"

export MYCART_INITIAL_ADMIN_ID="${MYCART_INITIAL_ADMIN_ID}"
export MYCART_INITIAL_ADMIN_PW="${MYCART_INITIAL_ADMIN_PW}"
export MYCART_DB_DRIVER="${MYCART_DB_DRIVER}"
export MYCART_DB_DSN="${MYCART_DB_DSN}"
export MYCART_TLS_CERT="${MYCART_TLS_CERT}"
export MYCART_TLS_KEY="${MYCART_TLS_KEY}"

export MYCART_SELLER_ENABLED="${MYCART_SELLER_ENABLED}"
export MYCART_SELLER_BUSINESS_NAME="${MYCART_SELLER_BUSINESS_NAME}"
export MYCART_SELLER_REPRESENTATIVE="${MYCART_SELLER_REPRESENTATIVE}"
export MYCART_SELLER_CUSTOMER_SERVICE="${MYCART_SELLER_CUSTOMER_SERVICE}"
export MYCART_SELLER_BUSINESS_REG_NUMBER="${MYCART_SELLER_BUSINESS_REG_NUMBER}"
export MYCART_SELLER_BUSINESS_ADDRESS="${MYCART_SELLER_BUSINESS_ADDRESS}"
export MYCART_SELLER_ECOMMERCE_LICENSE="${MYCART_SELLER_ECOMMERCE_LICENSE}"
export MYCART_SELLER_EMAIL="${MYCART_SELLER_EMAIL}"
export MYCART_PRESET_TYPE="${MYCART_PRESET_TYPE}"

# Auto-install on first run when credentials are provided via environment.
# The install command is idempotent: it exits non-zero if already installed, so
# we suppress that specific failure with || true so the container keeps starting.
if [ -n "${MYCART_INITIAL_ADMIN_ID}" ] && [ -n "${MYCART_INITIAL_ADMIN_PW}" ]; then
    /app/dure-mycart install \
        --email "${MYCART_INITIAL_ADMIN_ID}" \
        --password "${MYCART_INITIAL_ADMIN_PW}" \
        --domain "${MYCART_DOMAIN:-localhost}" \
        --seller-enabled="${MYCART_SELLER_ENABLED:-false}" \
        --seller-business-name="${MYCART_SELLER_BUSINESS_NAME:-}" \
        --seller-representative="${MYCART_SELLER_REPRESENTATIVE:-}" \
        --seller-customer-service="${MYCART_SELLER_CUSTOMER_SERVICE:-}" \
        --seller-business-reg-number="${MYCART_SELLER_BUSINESS_REG_NUMBER:-}" \
        --seller-business-address="${MYCART_SELLER_BUSINESS_ADDRESS:-}" \
        --seller-ecommerce-license="${MYCART_SELLER_ECOMMERCE_LICENSE:-}" \
        --seller-email="${MYCART_SELLER_EMAIL:-}" \
        || true
fi

# Run preset setup after server is ready (background — server starts below).
if [ -n "${MYCART_PRESET_TYPE:-}" ] && [ -n "${MYCART_INITIAL_ADMIN_ID:-}" ]; then
    (
        i=0
        while [ $i -lt 60 ]; do
            if /usr/bin/curl -sf "http://127.0.0.1:80/api/ping" >/dev/null 2>&1; then
                break
            fi
            /bin/busybox sleep 1
            i=$((i + 1))
        done
        MYCART_EMAIL="${MYCART_INITIAL_ADMIN_ID}" \
        MYCART_PASSWORD="${MYCART_INITIAL_ADMIN_PW}" \
        /app/preset/setup_preset.sh || true
    ) &
fi

exec /app/dure-mycart serve --http 0.0.0.0:80 --https 0.0.0.0:443
