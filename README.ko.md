[English](README.md) | [한국어](README.ko.md)

<h1 align="center">dure-mycart</h1>

<p align="center">
  <img src="docs/logo.svg" alt="dure-mycart" width="120" height="120">
</p>

<p align="center">
  통합 XMPP 고객 지원 기능을 갖춘 전자상거래 플랫폼 — Go + SvelteKit 단일 바이너리 애플리케이션.
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-green?style=for-the-badge" alt="License: MIT"></a>
  <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.27-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.27"></a>
  <a href="https://svelte.dev/"><img src="https://img.shields.io/badge/SvelteKit-Svelte_5-FF3E00?style=for-the-badge&logo=svelte&logoColor=white" alt="SvelteKit Svelte 5"></a>
  <a href="https://www.sqlite.org/"><img src="https://img.shields.io/badge/SQLite-003B57?style=for-the-badge&logo=sqlite&logoColor=white" alt="SQLite"></a>
  <a href="https://www.postgresql.org/"><img src="https://img.shields.io/badge/PostgreSQL-4169E1?style=for-the-badge&logo=postgresql&logoColor=white" alt="PostgreSQL"></a>
  <a href="prosody-mycart-stack/docker-compose.yml"><img src="https://img.shields.io/badge/Docker_Compose-stack-2496ED?style=for-the-badge&logo=docker&logoColor=white" alt="Docker Compose"></a>
  <a href="https://xmpp.org/"><img src="https://img.shields.io/badge/XMPP-Prosody_13.0-5cb85c?style=for-the-badge&logo=xmpp&logoColor=white" alt="XMPP Prosody 13.0"></a>
</p>

**[nikescar/mycart:main_dure](https://github.com/nikescar/mycart/tree/main_dure)의 다운스트림 포크로 구축된 프로덕션 준비 전자상거래 시스템으로, [shurco/mycart:main](https://github.com/shurco/mycart)에서 파생되었습니다. 임베디드 프론트엔드를 포함한 단일 바이너리로 실행되며, 이중 데이터베이스 백엔드(SQLite/PostgreSQL)를 지원하고, Prosody 기반의 완전한 XMPP 고객 지원 시스템을 포함합니다.**

<table>
<tr><td><b>단일 바이너리</b></td><td><code>go:embed</code>로 임베디드된 관리자 및 스토어 프론트엔드. 프로덕션에서 별도의 Node.js 런타임 불필요.</td></tr>
<tr><td><b>이중 데이터베이스</b></td><td>SQLite(제로 구성 기본값)와 PostgreSQL을 동일한 기능으로 지원. 환경 변수로 런타임 전환 가능.</td></tr>
<tr><td><b>XMPP 고객 지원</b></td><td>MAM 동기화, 워크플로우 자동화, 관리자 패널을 갖춘 응답자 시스템. QUIC 및 Direct TLS를 지원하는 Prosody 13.0 통합.</td></tr>
<tr><td><b>sqlc 타입 안전 쿼리</b></td><td>기본적으로 sqlc 생성 타입 안전 쿼리 레이어 사용. 원시 SQL은 옵트인 빌드 태그로 사용 가능. 두 백엔드 모두 SQLite + PostgreSQL을 동일한 테스트 스위트로 지원.</td></tr>
<tr><td><b>제품 변형</b></td><td>업스트림에서 상속된 고급 제품 구성과 확장된 워크플로우 및 응답자 통합.</td></tr>
</table>

---

## 빠른 시작

| 명령어 | 목적 |
|---------|---------|
| `./dure-mycart init` | 데이터베이스 및 설정 초기화 |
| `./dure-mycart serve` | HTTP 서버 시작 (포트 8080) |
| `./dure-mycart install --email <email> --password <pass> --domain <domain>` | CLI 기반 설치 |

**Docker (권장):**

```bash
cd prosody-mycart-stack
cp .env.example .env
# .env 편집: XMPP_DOMAIN, MYCART_DOMAIN, XMPP_ADMIN 설정
docker compose up -d
```

**소스에서 빌드:**

```bash
git clone https://github.com/dure-one/dure-mycart.git
cd dure-mycart
go build -o dure-mycart ./cmd
./dure-mycart init
./dure-mycart serve
```

**바이너리 다운로드:**

```bash
curl -L https://github.com/dure-one/dure-mycart/releases/latest/download/dure-mycart-linux-amd64 -o dure-mycart
chmod +x dure-mycart
./dure-mycart init && ./dure-mycart serve
```

---

## 아키텍처

`internal/` 내부 애플리케이션 레이어:

```mermaid
flowchart TD
    subgraph Entry
        CMD["cmd/main.go"]
    end

    subgraph Core ["internal/app.go · server.go"]
        APP["Fiber app setup\nACME · static · embed"]
        ROUTES["routes/\nAdmin · Public · Site · Swagger"]
        MW["middleware/\nJWT · CORS · rate-limit"]
        WAF["waf/\nrequest filtering"]
    end

    subgraph Handlers ["internal/handlers/"]
        PUB["public/\nstore · SEO · payments\nwebhooks · well-known"]
        PRIV["private/\nadmin API · responder\nsellerinfo · digitalfiles"]
    end

    subgraph QueryLayer ["internal/queries/"]
        Q["raw SQL\n(opt-in)"]
        SQLC["sqlcgen/\n(default)"]
    end

    subgraph DB ["database backends"]
        SQ[("SQLite")]
        PG[("PostgreSQL")]
    end

    subgraph Features ["internal/ features"]
        SEO["seo/\nsitemap · robots · llms.txt"]
        RESP["responder/\nXMPP MAM worker · cron"]
        WOOK["webhook/\npayment events"]
        MAIL["mailer/"]
        CERT["certexport/\nACME TLS share → xmpp-proxy"]
    end

    CMD --> APP
    APP --> ROUTES
    ROUTES --> MW
    MW --> WAF
    ROUTES --> PUB
    ROUTES --> PRIV
    PUB --> Q
    PRIV --> Q
    SQLC -.->|build tag| Q
    Q --> SQ
    Q --> PG
    PRIV --> RESP
    PRIV --> WOOK
    APP --> MAIL
    APP --> CERT
    PUB --> SEO
```

---

## Make

```bash
make help   # 전체 타겟 목록
```

| 그룹 | 타겟 | 설명 |
|-------|--------|-------------|
| **설치** | `make setup` | 모든 사전 요구 사항 설치 (npm + Go 의존성) — 처음 실행 |
| **개발** | `make dev` | 캐시 정리, 프론트엔드 재빌드, 서버 시작 |
| | `make dev-fast` | 전체 프론트엔드 재빌드 없이 서버 시작 |
| **빌드** | `make build` | sqlc 백엔드 (기본값) |
| | `make build-sqlc` | 원시 SQL 백엔드 (옵트인) |
| | `make build-both` | 두 백엔드 나란히 빌드 |
| | `make build-all` | 두 프론트엔드 빌드 (관리자 + 스토어) |
| **테스트** | `make test` | 전체 Go 테스트 (SQLite) |
| | `make test-unit` | 단위 테스트만 (빠름) |
| | `make test-sqlite` | 통합 테스트 (SQLite) |
| | `make test-postgres` | 통합 테스트 (PostgreSQL, `TEST_POSTGRES_DSN` 필요) |
| | `make test-all` | SQLite 및 PostgreSQL 모두 테스트 |
| **쿼리 테스트** | `make test-queries-all` | 4가지 조합: raw+sqlc × SQLite+PostgreSQL |
| **프론트엔드** | `make e2e-all` | Playwright E2E 테스트 |
| **sqlc** | `make sqlc-generate` | 타입 안전 쿼리 코드 생성 |
| | `make sqlc-verify` | 생성된 코드가 최신인지 확인 |
| **데이터베이스** | `make migrate-up` | 마이그레이션 실행 (up) |
| | `make migrate-down` | 마이그레이션 롤백 (down) |
| **Docker** | `make docker-build-test` | ghcr.io에 테스트 이미지 빌드 및 푸시 |

---

## 데이터베이스 설정

**SQLite (기본값):** 제로 구성, `./lc_base/data.db`에 저장.

**PostgreSQL:**

```bash
export MYCART_DB_DRIVER=postgres
export MYCART_DB_DSN='postgres://user:password@host:5432/dure-mycart?sslmode=disable'
./dure-mycart serve
```

**Docker:**

```bash
# prosody-mycart-stack/.env에 추가:
# MYCART_DB_DRIVER=postgres
# MYCART_DB_DSN=postgres://...
docker compose up -d
```

---

## sqlc 지원

sqlc가 기본 백엔드입니다. 원시 SQL은 옵트인으로 사용 가능합니다. 두 백엔드 모두 SQLite + PostgreSQL을 동일한 테스트 커버리지로 지원합니다.

```bash
make install-sqlc       # sqlc 코드 생성기 설치
make sqlc-generate      # SQL에서 타입 안전 코드 생성
make build              # sqlc 백엔드로 빌드 (기본값)
make build-sqlc         # 원시 SQL 백엔드로 빌드 (옵트인)
make test-queries-all   # 4가지 조합 모두 테스트
```

새 쿼리 추가 및 PostgreSQL 테스트 설정은 [./docs/optional_sqlc_support.md](./docs/optional_sqlc_support.md)를 참고하세요.

---

## XMPP 스택 아키텍처

`prosody-mycart-stack/` Docker Compose 배포는 프로덕션 준비된 2-컨테이너 설계를 제공합니다. 전체 문서는 [prosody-mycart-stack/README.md](./prosody-mycart-stack/README.md)를 참고하세요.

**서비스:**
- **prosody-mycart** (통합 컨테이너): dure-mycart + xmpp-proxy + fail2ban-rs
- **prosody**: XMPP 서버 백엔드 (브리지 네트워크의 172.19.0.2)

**프로토콜 지원:**

| 포트 | 프로토콜 | 설명 |
|------|----------|-------------|
| `80/tcp` | HTTP | ACME 챌린지, HTTP 리다이렉트 |
| `443/tcp` | HTTPS | 웹 + WebSocket S2S + BOSH |
| `443/udp` | QUIC | XEP-0467 XMPP over QUIC |
| `5222/tcp` | Direct TLS | C2S 연결 |
| `5223/tcp` | Legacy SSL | 레거시 C2S 클라이언트 |
| `5269/tcp` | Direct TLS | S2S 페더레이션 |

---

## 포크 계층 구조

| 저장소 | 브랜치 | 추가된 기능 |
|------------|--------|----------------|
| `shurco/mycart` | `main` | • 제품 변형<br>• 제품 이미지 순서 |
| `nikescar/mycart` | `main_dure` | • 빌드 태그로 sqlc 쿼리 레이어 (기본값) + 원시 SQL 옵트인<br>• sqlc 생성 타입 안전 쿼리<br>• SEO (사이트맵, robots.txt, llms.txt, ai.txt)<br>• JWT 준수 강화<br>• 향상된 i18n 번역 |
| `dure-one/dure-mycart` | `main` | • 판매자 정보 관리자/사이트 페이지 및 API<br>• 응답자 (워크플로우, 메시지) 관리자/사이트 페이지 및 API<br>• Prosody docker-compose 통합<br>• XMPP 고객 지원 시스템 |

**sqlc 임포트 참고:** 생성된 패키지는 `dure-one/dure-mycart`에만 존재합니다. 임포트 경로는 `github.com/dure-one/dure-mycart/internal/queries/sqlcgen/*`을 참조하며, `github.com/shurco/mycart`는 기본 타입의 의존성으로 임포트됩니다. 커밋 `199b29c0` 참고.

---

## 개발

```bash
# 백엔드 테스트
go test ./... -count=1 -race
TEST_DB_DRIVER=postgres TEST_POSTGRES_DSN='postgres://...' go test ./... -count=1 -race

# 프론트엔드
cd web/admin && bun run dev
```

**문서:**
- `AGENTS.md` — 종합 개발 가이드
- `internal/database/AGENTS.md` — 데이터베이스 레이어 아키텍처
- `migrations/AGENTS.md` — 이식 가능한 SQL 마이그레이션 패턴
