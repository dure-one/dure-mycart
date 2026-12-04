---
layout: home
description: E-commerce platform with integrated XMPP customer support — Go + SvelteKit single-binary application.
alternates:
  - lang: ko
    url: /ko/
hero:
  name: dure-mycart
  text: Single-binary e-commerce
  tagline: Production-ready e-commerce with Go + SvelteKit, dual database backends, and integrated XMPP customer support — all in one binary.
  image:
    src: /assets/images/logo.svg
    alt: dure-mycart
    width: 200
    height: 200
  actions:
    - theme: brand
      text: Get Started
      link: https://github.com/dure-one/dure-mycart#quick-start
    - theme: alt
      text: View on GitHub
      link: https://github.com/dure-one/dure-mycart
    - theme: alt
      text: Releases
      link: https://github.com/dure-one/dure-mycart/releases
features:
  - title: Single Binary
    details: Embedded admin and store frontends via go:embed. No separate Node.js runtime in production.
  - title: Dual Database
    details: SQLite (zero-config default) and PostgreSQL with identical feature parity. Switch at runtime via environment variables.
  - title: XMPP Customer Support
    details: Responder system with MAM sync, workflow automation, and admin panel. Integrates Prosody 13.0 with QUIC and Direct TLS.
  - title: sqlc Type-safe Queries
    details: sqlc-generated type-safe query layer by default. Raw SQL available as an opt-in build tag.
  - title: Product Variants
    details: Advanced product configuration inherited from upstream with extended workflow and responder integrations.
  - title: SEO Built-in
    details: Sitemap, robots.txt, llms.txt, and ai.txt generated automatically. JWT compliance hardening included.
---
