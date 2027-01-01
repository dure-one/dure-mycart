# Multi-stage Dockerfile for dure-mycart + Prosody + fail2ban-rs (distroless)

ARG FAIL2BAN_RS_VERSION=latest
ARG HORUST_VERSION=0.1.13

##
## Stage 1: frontend-builder (Bun)
##
FROM --platform=$BUILDPLATFORM oven/bun:1-alpine AS frontend-builder

WORKDIR /app

# Copy scripts directory needed by postinstall
COPY scripts ./scripts

# Copy package files for better caching (bun needs package.json + bun.lockb)
COPY web/admin/package.json web/admin/bun.lockb ./web/admin/
COPY web/site/package.json web/site/bun.lockb web/site/.npmrc ./web/site/

# Install dependencies
# Note: postinstall script checks platform and exits early on non-BSD systems
WORKDIR /app/web/admin
RUN bun install --frozen-lockfile

WORKDIR /app/web/site
RUN --mount=type=secret,id=github_token \
    GITHUB_TOKEN=$(cat /run/secrets/github_token) \
    bun install --frozen-lockfile

# Copy source and build
WORKDIR /app
COPY web/admin ./web/admin
COPY web/site ./web/site

WORKDIR /app/web/admin
RUN bun run build

WORKDIR /app/web/site
RUN bun run build

##
## Stage 2: backend-builder (Go)
##
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS backend-builder

WORKDIR /go/src/app

# Install build dependencies
RUN apk add --no-cache git ca-certificates

# Copy go mod files first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Install swag for swagger doc generation
RUN go install github.com/swaggo/swag/cmd/swag@v1.16.6

# Copy source code
COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg
COPY docs ./docs
COPY migrations ./migrations
COPY web/embed.go ./web/embed.go

# Generate swagger docs (required by cmd/main.go import)
RUN /go/bin/swag init -g cmd/main.go --output docs/swagger

# Copy built frontend from previous stage
COPY --from=frontend-builder /app/web/admin/build ./web/admin/build
COPY --from=frontend-builder /app/web/site/build ./web/site/build

# Build the binary with version info
ARG TARGETARCH
ARG VERSION=dev
ARG GIT_COMMIT=unknown
ARG BUILD_DATE=unknown

RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} go build \
    -tags sqlc \
    -ldflags="-w -s \
      -X 'main.version=${VERSION}' \
      -X 'main.gitCommit=${GIT_COMMIT}' \
      -X 'main.buildDate=${BUILD_DATE}'" \
    -o /go/bin/dure-mycart \
    ./cmd

##
## Stage 3: fail2ban-builder (Debian)
##
FROM --platform=$BUILDPLATFORM debian:13-slim AS fail2ban-builder

ARG TARGETARCH
ARG FAIL2BAN_RS_VERSION

RUN apt-get update && \
    apt-get install -y --no-install-recommends curl ca-certificates && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /build

# Download fail2ban-rs
RUN if [ "$TARGETARCH" = "amd64" ]; then \
        F2B_ARCH="amd64"; \
    elif [ "$TARGETARCH" = "arm64" ]; then \
        F2B_ARCH="arm64"; \
    else \
        echo "Unsupported architecture: $TARGETARCH" >&2; \
        exit 1; \
    fi && \
    if [ "$FAIL2BAN_RS_VERSION" = "latest" ]; then \
        TAG=$(curl -fsSL https://api.github.com/repos/aejimmi/fail2ban-rs/releases/latest | \
            grep -m1 '"tag_name"' | sed -E 's/.*"tag_name": *"([^"]+)".*/\1/'); \
    else \
        TAG="$FAIL2BAN_RS_VERSION"; \
    fi && \
    VER="${TAG#v}" && \
    DOWNLOAD_URL="https://github.com/aejimmi/fail2ban-rs/releases/download/${TAG}/fail2ban-rs-${VER}-linux-${F2B_ARCH}.tar.gz" && \
    echo "Downloading fail2ban-rs from ${DOWNLOAD_URL}..." && \
    curl -fsSL "$DOWNLOAD_URL" -o /tmp/fail2ban-rs.tar.gz && \
    tar -xzf /tmp/fail2ban-rs.tar.gz -C /tmp && \
    find /tmp -type f -name "fail2ban-rs" -exec mv {} /usr/local/bin/fail2ban-rs \; && \
    if [ ! -f /usr/local/bin/fail2ban-rs ]; then \
        echo "ERROR: fail2ban-rs binary not found after extraction" >&2; \
        echo "Contents of /tmp:" >&2; \
        ls -la /tmp/ >&2; \
        exit 1; \
    fi && \
    chmod +x /usr/local/bin/fail2ban-rs && \
    rm -rf /tmp/fail2ban-rs.tar.gz /tmp/fail2ban-rs-*-linux-*

##
## Stage 4: xmpp-proxy-builder (Debian)
##
FROM --platform=$BUILDPLATFORM debian:13-slim AS xmpp-proxy-builder

ARG TARGETARCH
ARG XMPP_PROXY_VERSION=v1.1.2

RUN apt-get update && \
    apt-get install -y --no-install-recommends curl ca-certificates && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /build

# Download xmpp-proxy binary from nikescar/xmpp-proxy releases
RUN if [ "$TARGETARCH" = "amd64" ]; then \
        ARCH="x86_64"; \
    elif [ "$TARGETARCH" = "arm64" ]; then \
        ARCH="aarch64"; \
    else \
        echo "Unsupported architecture: $TARGETARCH" >&2; \
        exit 1; \
    fi && \
    if [ "$XMPP_PROXY_VERSION" = "latest" ]; then \
        TAG=$(curl -fsSL https://api.github.com/repos/nikescar/xmpp-proxy/releases/latest | \
            grep -m1 '"tag_name"' | sed -E 's/.*"tag_name": *"([^"]+)".*/\1/'); \
    else \
        TAG="$XMPP_PROXY_VERSION"; \
    fi && \
    echo "Downloading xmpp-proxy ${TAG} for ${ARCH}..." && \
    DOWNLOAD_URL="https://github.com/nikescar/xmpp-proxy/releases/download/${TAG}/xmpp-proxy-${ARCH}-unknown-linux-musl" && \
    curl -fsSL "$DOWNLOAD_URL" -o /usr/local/bin/xmpp-proxy && \
    chmod +x /usr/local/bin/xmpp-proxy

##
## Stage 5: horust-builder (Alpine)
##
FROM --platform=$BUILDPLATFORM alpine:latest AS horust-builder

ARG TARGETARCH
ARG HORUST_VERSION

RUN apk add --no-cache curl

WORKDIR /build

# Download Horust binary from GitHub releases
RUN if [ "$TARGETARCH" = "amd64" ]; then \
        HORUST_ARCH="x86_64"; \
    elif [ "$TARGETARCH" = "arm64" ]; then \
        HORUST_ARCH="aarch64"; \
    else \
        echo "Unsupported architecture: $TARGETARCH" >&2; \
        exit 1; \
    fi && \
    echo "Downloading Horust v${HORUST_VERSION} for ${HORUST_ARCH}..." && \
    curl -fsSL "https://github.com/FedericoPonzi/Horust/releases/download/v${HORUST_VERSION}/horust-${HORUST_ARCH}-unknown-linux-gnu.tar.gz" \
        -o /build/horust.tar.gz && \
    tar -xzf /build/horust.tar.gz -C /build && \
    mv /build/horust /usr/local/bin/horust && \
    chmod +x /usr/local/bin/horust

##
## Stage 6: jq-builder (Debian)
##
FROM --platform=$BUILDPLATFORM debian:13-slim AS jq-builder

ARG TARGETARCH
ARG JQ_VERSION=1.7.1

RUN apt-get update && \
    apt-get install -y --no-install-recommends curl ca-certificates && \
    rm -rf /var/lib/apt/lists/*

RUN if [ "$TARGETARCH" = "amd64" ]; then \
        JQ_ARCH="amd64"; \
    elif [ "$TARGETARCH" = "arm64" ]; then \
        JQ_ARCH="arm64"; \
    else \
        echo "Unsupported architecture: $TARGETARCH" >&2; exit 1; \
    fi && \
    curl -fsSL \
      "https://github.com/jqlang/jq/releases/download/jq-${JQ_VERSION}/jq-linux-${JQ_ARCH}" \
      -o /usr/local/bin/jq && \
    chmod +x /usr/local/bin/jq

##
## Stage 7: tools-builder (Debian)
##
FROM debian:13-slim AS tools-builder

RUN apt-get update && \
    apt-get install -y --no-install-recommends \
        busybox-static \
        gettext-base \
        openssl \
        curl \
        ca-certificates \
        nftables && \
    rm -rf /var/lib/apt/lists/*

WORKDIR /build

# Copy our scripts and configs
COPY prosody-mycart-stack/dure-mycart/docker-entrypoint.sh /docker-entrypoint.sh
COPY prosody-mycart-stack/dure-mycart/mycart-wrapper.sh /usr/local/bin/mycart-wrapper.sh
COPY prosody-mycart-stack/dure-mycart/xmpp-proxy-wrapper.sh /usr/local/bin/xmpp-proxy-wrapper.sh
COPY prosody-mycart-stack/dure-mycart/horust-services/ /etc/horust/services/

RUN mkdir -p /etc/fail2ban-rs && \
    chmod +x /docker-entrypoint.sh /usr/local/bin/mycart-wrapper.sh /usr/local/bin/xmpp-proxy-wrapper.sh && \
    cp /bin/busybox /bin/busybox-static

COPY prosody-mycart-stack/dure-mycart/fail2ban-rs-config.toml /etc/fail2ban-rs/config.toml

COPY reference/dure-mycart-terms/setup_preset.sh /usr/local/bin/setup_preset.sh
RUN chmod +x /usr/local/bin/setup_preset.sh

##
## Final Stage: distroless
##
FROM gcr.io/distroless/base-debian13:latest

ARG TARGETARCH

# Copy dure-mycart binary
COPY --from=backend-builder /go/bin/dure-mycart /app/dure-mycart

# Copy fail2ban-rs binary
COPY --from=fail2ban-builder /usr/local/bin/fail2ban-rs /usr/local/bin/fail2ban-rs

# Copy xmpp-proxy binary
COPY --from=xmpp-proxy-builder /usr/local/bin/xmpp-proxy /usr/local/bin/xmpp-proxy

# Copy Horust
COPY --from=horust-builder /usr/local/bin/horust /usr/local/bin/horust

# Copy our tools and configs
COPY --from=tools-builder /docker-entrypoint.sh /docker-entrypoint.sh
COPY --from=tools-builder /usr/local/bin/mycart-wrapper.sh /usr/local/bin/mycart-wrapper.sh
COPY --from=tools-builder /usr/local/bin/xmpp-proxy-wrapper.sh /usr/local/bin/xmpp-proxy-wrapper.sh
COPY --from=tools-builder /etc/horust/services /etc/horust/services
COPY --from=tools-builder /etc/fail2ban-rs/config.toml /etc/fail2ban-rs/config.toml
COPY --from=tools-builder /bin/busybox-static /bin/busybox

# Copy openssl, curl, envsubst, nft
COPY --from=tools-builder /usr/bin/openssl /usr/bin/openssl
COPY --from=tools-builder /usr/bin/curl /usr/bin/curl
COPY --from=tools-builder /usr/bin/envsubst /usr/bin/envsubst
COPY --from=tools-builder /usr/sbin/nft /usr/sbin/nft

# Copy jq for preset setup script
COPY --from=jq-builder /usr/local/bin/jq /usr/local/bin/jq

# Copy preset setup script (via tools-builder to preserve executable bit)
COPY --from=tools-builder /usr/local/bin/setup_preset.sh /app/preset/setup_preset.sh

# Copy preset directories
COPY reference/dure-mycart-terms/courier /app/preset/courier
COPY reference/dure-mycart-terms/develop /app/preset/develop
COPY reference/dure-mycart-terms/food /app/preset/food
COPY reference/dure-mycart-terms/freight /app/preset/freight
COPY reference/dure-mycart-terms/lodging /app/preset/lodging
COPY reference/dure-mycart-terms/moving /app/preset/moving
COPY reference/dure-mycart-terms/publishing /app/preset/publishing
COPY reference/dure-mycart-terms/retails /app/preset/retails
COPY reference/dure-mycart-terms/taxi /app/preset/taxi

# Copy libraries - use architecture-specific paths
# amd64 -> x86_64-linux-gnu, arm64 -> aarch64-linux-gnu
COPY --from=tools-builder /usr/lib/*-linux-gnu /usr/lib/
COPY --from=tools-builder /etc/ssl/openssl.cnf /etc/ssl/openssl.cnf
COPY --from=tools-builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=tools-builder /usr/lib/ssl /usr/lib/ssl

# Create necessary directories
RUN ["/bin/busybox", "mkdir", "-p", \
    "/certs", \
    "/logs", \
    "/etc/fail2ban-rs", \
    "/etc/xmpp-proxy", \
    "/var/lib/fail2ban-rs", \
    "/var/spool/cron/crontabs", \
    "/app/lc_base", \
    "/app/lc_uploads", \
    "/app/lc_digitals", \
    "/run"]

# Create root crontab file with proper permissions
RUN ["/bin/busybox", "touch", "/var/spool/cron/crontabs/root"]
RUN ["/bin/busybox", "chmod", "0600", "/var/spool/cron/crontabs/root"]

# Create utility symlinks for tools (no shell symlinks for security)
RUN ["/bin/busybox", "ln", "-s", "/bin/busybox", "/usr/bin/grep"]
RUN ["/bin/busybox", "ln", "-s", "/bin/busybox", "/usr/bin/awk"]
RUN ["/bin/busybox", "ln", "-s", "/bin/busybox", "/usr/bin/md5sum"]
RUN ["/bin/busybox", "ln", "-s", "/bin/busybox", "/usr/bin/mktemp"]
RUN ["/bin/busybox", "ln", "-s", "/bin/busybox", "/usr/bin/mv"]
RUN ["/bin/busybox", "ln", "-s", "/bin/busybox", "/usr/bin/rm"]
RUN ["/bin/busybox", "ln", "-s", "/bin/busybox", "/usr/bin/cat"]
RUN ["/bin/busybox", "ln", "-s", "/bin/busybox", "/usr/bin/crontab"]

# Expose ports (informational only with host networking)
EXPOSE 80 443

# Entrypoint
ENTRYPOINT ["/docker-entrypoint.sh"]
