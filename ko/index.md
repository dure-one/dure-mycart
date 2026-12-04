---
layout: home
description: 통합 XMPP 고객 지원 기능을 갖춘 전자상거래 플랫폼 — Go + SvelteKit 단일 바이너리 애플리케이션.
alternates:
  - lang: en
    url: /
hero:
  name: dure-mycart
  text: 단일 바이너리 전자상거래
  tagline: Go + SvelteKit, 이중 데이터베이스 백엔드, 통합 XMPP 고객 지원을 갖춘 프로덕션 준비 전자상거래 — 하나의 바이너리로.
  image:
    src: /assets/images/logo.svg
    alt: dure-mycart
    width: 200
    height: 200
  actions:
    - theme: brand
      text: 시작하기
      link: https://github.com/dure-one/dure-mycart#quick-start
    - theme: alt
      text: GitHub에서 보기
      link: https://github.com/dure-one/dure-mycart
    - theme: alt
      text: 릴리즈
      link: https://github.com/dure-one/dure-mycart/releases
features:
  - title: 단일 바이너리
    details: go:embed로 임베디드된 관리자 및 스토어 프론트엔드. 프로덕션에서 별도의 Node.js 런타임 불필요.
  - title: 이중 데이터베이스
    details: SQLite(제로 구성 기본값)와 PostgreSQL을 동일한 기능으로 지원. 환경 변수로 런타임 전환 가능.
  - title: XMPP 고객 지원
    details: MAM 동기화, 워크플로우 자동화, 관리자 패널을 갖춘 응답자 시스템. QUIC 및 Direct TLS를 지원하는 Prosody 13.0 통합.
  - title: sqlc 타입 안전 쿼리
    details: 기본적으로 sqlc 생성 타입 안전 쿼리 레이어 사용. 원시 SQL은 옵트인 빌드 태그로 사용 가능.
  - title: 제품 변형
    details: 업스트림에서 상속된 고급 제품 구성과 확장된 워크플로우 및 응답자 통합.
  - title: 내장 SEO
    details: 사이트맵, robots.txt, llms.txt, ai.txt 자동 생성. JWT 준수 강화 포함.
---
