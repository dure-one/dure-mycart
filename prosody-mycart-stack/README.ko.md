<h1 align="center">
  dure-mycart XMPP Stack
</h1>

<p align="center">
  <a href="../LICENSE"><img src="https://img.shields.io/badge/License-MIT-green?style=for-the-badge" alt="License: MIT"></a>
  <a href="https://prosody.im/"><img src="https://img.shields.io/badge/Prosody-13.0-orange?style=for-the-badge&logo=xmpp&logoColor=white" alt="Prosody 13.0"></a>
  <a href="docker-compose.yml"><img src="https://img.shields.io/badge/Docker_Compose-stack-2496ED?style=for-the-badge&logo=docker&logoColor=white" alt="Docker Compose"></a>
  <a href="https://xmpp.org/"><img src="https://img.shields.io/badge/XMPP-federated-5cb85c?style=for-the-badge&logo=xmpp&logoColor=white" alt="XMPP"></a>
  <a href="https://xmpp.org/extensions/xep-0468.html"><img src="https://img.shields.io/badge/XEP--0468-S2S_WebSocket-blueviolet?style=for-the-badge" alt="XEP-0468"></a>
</p>

<p align="center">
  <a href="README.md">🇺🇸 English</a>
</p>

**[Prosody 13.0](https://prosody.im/) XMPP 서버와 [dure-mycart](https://github.com/dure-one/dure-mycart) — HTTP 서버, [xmpp-proxy](https://github.com/moparisthebest/xmpp-proxy) (QUIC + Direct TLS + STARTTLS), fail2ban-rs — 를 2-컨테이너 설계로 결합한 프로덕션 Docker Compose 스택.**

<table>
<tr><td><b>TLS 종료</b></td><td>xmpp-proxy가 STARTTLS, Direct TLS, QUIC (XEP-0467)를 처리하고 PROXY 프로토콜 헤더와 함께 평문 TCP를 Prosody로 전달.</td></tr>
<tr><td><b>S2S 페더레이션</b></td><td>포트 5269의 표준 S2S에 더해 커스텀 Prosody 모듈을 통한 WebSocket S2S (XEP-0468) 및 BOSH S2S 옵션 지원.</td></tr>
<tr><td><b>인증서 검증</b></td><td>모든 발신 S2S 연결은 xmpp-proxy의 <code>XmppServerCertVerifier</code> (CA 루트 + POSH + 키 피닝)를 사용. Prosody의 <code>s2s_secure_auth=false</code>는 안전 — 검증은 xmpp-proxy에서 수행.</td></tr>
<tr><td><b>IP 보존</b></td><td>xmpp-proxy에서 Prosody로의 PROXY 프로토콜 v1이 로깅 및 fail2ban-rs 차단을 위한 실제 클라이언트 IP를 보존.</td></tr>
<tr><td><b>침입 방지</b></td><td>fail2ban-rs가 Prosody, mycart, xmpp-proxy 로그를 모니터링하여 nftables를 통해 악의적인 IP를 차단.</td></tr>
<tr><td><b>커스텀 Prosody 모듈</b></td><td>mod_net_proxy (PROXY 프로토콜), mod_websocket_s2s (XEP-0468), mod_bosh_s2s (S2S over BOSH).</td></tr>
</table>

---

## 아키텍처

```mermaid
flowchart LR
    subgraph Internet
        C[XMPP Client]
        RS[Remote XMPP Server]
        B[Browser]
    end

    subgraph dure-mycart container
        direction TB
        XP["xmpp-proxy\n(QUIC · Direct TLS · STARTTLS)"]
        MC["mycart / Fiber\n(HTTP · ACME · WebSocket/BOSH proxy)"]
        F2B[fail2ban-rs]
    end

    subgraph prosody container
        P["Prosody 13.0"]
        NP[mod_net_proxy]
        WS[mod_websocket_s2s]
        BS[mod_bosh_s2s]
    end

    C -->|"QUIC 443/udp\nDirect TLS 5222/5223"| XP
    RS -->|"S2S 5269"| XP
    B -->|"HTTP 80 / HTTPS 443"| MC

    XP -->|"PROXY proto\n172.19.0.2:15222 / :15269"| NP
    MC -->|"WebSocket S2S\n/xmpp-s2s-websocket"| WS
    MC -->|"BOSH S2S\n/s2s-bosh"| BS
    MC -->|"BOSH C2S\n/http-bind"| P
    NP --> P
    WS --> P
    BS --> P
```

**초기화 서비스** (시작 시 한 번 실행 후 종료):

| 서비스 | 역할 |
|---|---|
| `prosody-modules-init` | 커뮤니티 모듈 설치 |
| `prosody-config-init` | `templates/prosody-proxy.cfg.lua.template` → `generated/proxy.cfg.lua` 렌더링 |
| `xmpp-proxy-config-init` | `templates/xmpp-proxy.toml.template` → `generated/xmpp-proxy.toml` 렌더링 |
| `prosody-permissions-init` | 데이터 디렉토리 권한 설정 (UID 1000:1000) |

---

## 빠른 시작

### 이미지 가져오기

```bash
docker pull ghcr.io/dure-one/prosody-mycart:latest
docker pull prosodyim/prosody:13.0
```

이미지 패키지: https://github.com/dure-one/dure-mycart/pkgs/container/prosody-mycart

### 설정

```bash
cd prosody-mycart-stack
cp .env.example .env
# .env 편집 — 최소한 XMPP_DOMAIN, MYCART_DOMAIN, XMPP_ADMIN 설정
```

### 데이터 디렉토리 생성

```bash
export DATA_DIR=/srv/data
sudo mkdir -p ${DATA_DIR}/{prosody,certs,logs,fail2ban,mycart/{lc_base,lc_uploads,lc_digitals}}
sudo chown -R 1000:1000 ${DATA_DIR}
```

### 시작

```bash
# 프로덕션
docker compose up -d

# 개발 (소스에서 빌드)
docker compose -f docker-compose.yml -f docker-compose.dev.yml up -d --build

# 테스트 (테스트 태그 이미지, 포트 충돌 없음)
MYCART_IMAGE_TAG=test docker compose up -d
```

---

## 환경 변수

| 변수 | 설명 | 필수 | 기본값 |
|---|---|---|---|
| `XMPP_DOMAIN` | XMPP 서버 도메인 | **Yes** | — |
| `MYCART_DOMAIN` | 웹 도메인 (`XMPP_DOMAIN`과 동일해야 함) | **Yes** | — |
| `XMPP_ADMIN` | 관리자 JID | **Yes** | `admin@${XMPP_DOMAIN}` |
| `MYCART_IMAGE_TAG` | 이미지 태그 (`latest`/`test`/SHA) | No | `latest` |
| `DATA_DIR` | 영구 데이터 루트 | No | `/srv/data` |
| `PROSODY_LOGLEVEL` | 로그 레벨 (`info`/`debug`) | No | `info` |
| `PROSODY_DEBUG` | `true`로 설정하면 `debug` 로그 레벨 강제 | No | — |
| `PROSODY_RETENTION_DAYS` | MAM 메시지 보존 기간 (일) | No | `90` |
| `PROSODY_ALLOW_REGISTRATION` | 사용자 자체 등록 허용 | No | `false` |
| `PROSODY_EXTERNAL_IP` | DNS 확인용 외부 IP | No | 자동 감지 |
| `PROSODY_S2S_STANZA_LIMIT` | S2S 스탠자 크기 제한 (바이트) | No | `512000` |
| `REVERSE_PROXY_BINDINGS` | 추가 HTTP 프록시 라우트 | No | `.env.example` 참고 |

`XMPP_DOMAIN`과 `MYCART_DOMAIN`은 TLS 인증서 공유 기능을 위해 일치해야 합니다.

---

## 포트

| 포트 | 프로토콜 | 서비스 | 비고 |
|---|---|---|---|
| `80/tcp` | HTTP | dure-mycart | ACME 챌린지, HTTP 리다이렉트 |
| `443/udp` | QUIC | dure-mycart (xmpp-proxy) | XEP-0467 XMPP over QUIC |
| `443/tcp` | HTTPS | dure-mycart (mycart) | 웹 + WebSocket S2S + BOSH |
| `5222/tcp` | Direct TLS | dure-mycart (xmpp-proxy) | C2S 연결 |
| `5223/tcp` | Legacy SSL | dure-mycart (xmpp-proxy) | 레거시 C2S 클라이언트 |
| `5269/tcp` | Direct TLS | dure-mycart (xmpp-proxy) | S2S 페더레이션 |

**내부 브리지 네트워크 (`xmpp-internal`, `172.19.0.0/16`):**

| 주소 | 서비스 |
|---|---|
| `172.19.0.2:15222` | PROXY 프로토콜을 사용하는 Prosody C2S |
| `172.19.0.2:15269` | PROXY 프로토콜을 사용하는 Prosody S2S |
| `172.19.0.2:5280` | Prosody HTTP (BOSH / WebSocket / 관리자) |
| `172.19.0.3` | dure-mycart 컨테이너 (xmpp-proxy 발신 `:15270`) |

---

## 커스텀 모듈

`custom-modules/`에 위치하며, Prosody 컨테이너 내부의 `/usr/lib/prosody/custom/`에서 로드됩니다.

### mod_net_proxy

Prosody용 PROXY 프로토콜 v1/v2 구현. xmpp-proxy로부터 연결을 수신하고 실제 클라이언트 IP를 Prosody 세션에 주입합니다.

- `proxy_port_mappings`, `proxy_trusted_proxies`, `proxy_secure_in`, `proxy_out`으로 설정
- 포트 `15222` (C2S) 및 `15269` (S2S)는 이 모듈이 독점 소유

### mod_websocket_s2s — XEP-0468

WebSocket을 통한 인바운드 S2S 연결 수신 (`wss://domain/xmpp-s2s-websocket`).

- 프레이밍 네임스페이스: `urn:ietf:params:xml:ns:xmpp-framing-server` (C2S XEP-0477과 구분)
- `portmanager.get_service("s2s").listener`를 사용해 코어 S2S 파이프라인으로 핸드오프
- `oc:top_tag()`를 통한 안전한 `<open>` 프레임 변환 (원시 속성 연결 없음)
- `s2s-read-timeout` 훅의 WebSocket ping으로 keepalive
- 활성화: `consider_websocket_s2s_secure = true` (템플릿에서 설정, `PROSODY_ENABLE_WEBSOCKET`으로 제어)

### mod_bosh_s2s — S2S over BOSH

BOSH HTTP를 통한 인바운드 S2S 연결 수신 (`https://domain/s2s-bosh`). 비표준 — 양쪽 엔드포인트를 명시적으로 설정해야 합니다.

- `s2smanager.new_incoming()`, `jabber:server` 네임스페이스, `sends2s` 별칭 사용
- `s2s-stream-features` 발행 (`stream-features` 아님)
- `xmlns:db`를 통한 Server Dialback (XEP-0220) 지원
- 활성화: `consider_bosh_s2s_secure = true` (템플릿에서 설정, `PROSODY_ENABLE_BOSH`으로 제어)

S2S WebSocket 및 BOSH S2S 엔드포인트 모두 `/.well-known/host-meta` 및 `/.well-known/host-meta.json`에 광고됩니다.

---

## 보안

### S2S 인증서 검증

이 아키텍처에서 **`s2s_secure_auth = false`는 올바르고 안전합니다**:

```
Prosody ──plain TCP──▶ xmpp-proxy ──TLS + cert validation──▶ Remote XMPP
        (localhost)                 XmppServerCertVerifier
                                    · CA root validation (webpki)
                                    · Hostname verification
                                    · Optional POSH (XEP-0360)
                                    · Optional key pinning
```

xmpp-proxy가 모든 발신 S2S 연결의 전체 인증서 검증을 수행합니다. Prosody는 발신 S2S를 위해 직접 네트워크에 도달하지 않습니다.

### 주요 보안 강화 설정 (적용됨)

| 설정 | 값 | 이유 |
|---|---|---|
| `proxy_trusted_proxies` | `["172.19.0.3"]` | xmpp-proxy IP만으로 한정 (전체 브리지 /12 아님) |
| `allow_registration` | `false` (기본값) | 스팸 계정 생성 방지; 환경 변수로 활성화 가능 |
| `s2s_require_encryption` | `false` | xmpp-proxy가 TLS 처리; 활성화하면 페더레이션 중단 |
| `http_interfaces` | `127.0.0.1, ::1, 172.19.0.2` | HTTP가 브리지 네트워크에만 바인딩, 호스트 아님 |

### fail2ban-rs

세 개의 감옥이 남용을 모니터링합니다:

| 감옥 | 로그 | 트리거 | 임계값 |
|---|---|---|---|
| `xmpp-auth` | `/logs/prosody/prosody.log` | `Failed authentication attempt.*from IP:` | 5회 / 10분 |
| `mycart-auth` | `/logs/mycart-stderr.log` | `"level":"warn".*"message":"authentication failed` | 5회 / 10분 |
| `xmpp-proxy-c2s` | `/logs/xmpp-proxy-stdout.log` | `\[ERROR\].*peer is incompatible\|not enough bytes\|stream ended` | 5회 / 10분 |
| `xmpp-proxy-s2s` | `/logs/xmpp-proxy-stdout.log` | 동일 패턴, S2S 컨텍스트 | 10회 / 10분 (높음 — 정상 실패 빈번) |

차단 시간: 1시간. 백엔드: nftables.

**상태 확인:**
```bash
docker exec dure-mycart fail2ban-rs status
docker exec dure-mycart nft list ruleset | grep -A5 fail2ban
```

**IP 차단 해제:**
```bash
docker exec dure-mycart fail2ban-rs unban <jail-name> <ip>
```

#### 옵션: MaxMind GeoIP

```bash
sudo mkdir -p /srv/data/maxmind
# geoipupdate 설치 및 /etc/GeoIP.conf 설정 후:
sudo geoipupdate
```

`docker-compose.yml`의 `dure-mycart` 볼륨에 추가:
```yaml
- /srv/data/maxmind:/maxmind:ro
```

`dure-mycart/fail2ban-rs-config.toml`에서 주석 해제:
```toml
[global]
maxmind_asn     = "/maxmind/GeoLite2-ASN.mmdb"
maxmind_country = "/maxmind/GeoLite2-Country.mmdb"
```

---

## 테스트

### 테스트 브랜치 워크플로우

`test` 브랜치에 푸시 → GitHub Actions가 `ghcr.io/dure-one/prosody-mycart:test`를 빌드합니다.

```bash
# 테스트 이미지 빌드
git checkout test && git merge main && git push origin test

# 서버에서 풀 및 실행 (포트 충돌 없음: 8080, 8443, 15222, 15269)
./pull-test-image.sh
```

| 서비스 | 프로덕션 포트 | 테스트 포트 |
|---|---|---|
| HTTP | 80 | 8080 |
| HTTPS | 443 | 8443 |
| XMPP C2S | 5222 | 15222 |
| XMPP S2S | 5269 | 15269 |

프로덕션과 테스트 컨테이너가 동시에 실행됩니다.

### 모듈 테스트

커스텀 Prosody 모듈의 정적 분석 TDD 테스트:

```bash
cd prosody-mycart-stack
bash tests/test_websocket_s2s_module.sh   # 13개 테스트
bash tests/test_bosh_s2s_module.sh        # 13개 테스트
bash tests/test_readme.sh                 # README + 정리 검증
```

---

## S2S 페더레이션 테스터

`tools/xmpp-s2s-tester/` — 모든 S2S 전송 방식을 테스트하는 Node.js 브라우저 기반 도구:

1. DNS SRV `_xmpp-server._tcp` (RFC 6120)
2. DNS SRV `_xmpps-server._tcp` (XEP-0368 Direct TLS)
3. TCP + STARTTLS
4. Direct TLS
5. `/.well-known/host-meta.json` (XEP-0156)
6. WebSocket S2S (XEP-0468) — 엔드포인트 발견 시
7. BOSH S2S — `/s2s-bosh` 엔드포인트 발견 시

```bash
cd tools/xmpp-s2s-tester
npm install
npm start
# http://localhost:8080 접속
```

---

## 볼륨

`DATA_DIR`로 설정 가능 (기본값: `/srv/data`):

| 경로 | 내용 |
|---|---|
| `${DATA_DIR}/prosody/` | Prosody XMPP 데이터베이스 |
| `${DATA_DIR}/certs/` | TLS 인증서 (공유: Prosody + mycart) |
| `${DATA_DIR}/logs/` | 애플리케이션 로그 (prosody, mycart, xmpp-proxy, fail2ban-rs) |
| `${DATA_DIR}/fail2ban/` | fail2ban-rs 상태 |
| `${DATA_DIR}/mycart/lc_base` | mycart SQLite 데이터베이스 |
| `${DATA_DIR}/mycart/lc_uploads` | 업로드된 파일 |
| `${DATA_DIR}/mycart/lc_digitals` | 디지털 제품 파일 |

---

## 운영 명령어

```bash
# 상태 확인
docker compose ps
docker exec prosody prosodyctl status
docker exec dure-mycart fail2ban-rs status

# 로그
docker logs prosody
docker logs dure-mycart
./check-logs.sh
./check-fail2ban.sh

# Prosody 설정 다시 로드 (템플릿 변경 후)
docker exec prosody prosodyctl reload

# 관리자 사용자 생성
docker exec -it prosody prosodyctl adduser admin@example.com

# 수신 포트
ss -tnlup | grep -E '5222|5269|80|443'
```
