# showprovider-fiber

GoFiber middleware that identifies the hosting provider of this server's external IP using a bundled Korea CIDR table.

The external IP is resolved once on the first request and cached. Five public endpoints are tried in random order; the first valid IP wins.

## Installation

```bash
go get github.com/nikescar/showprovider-fiber
```

## Usage

```go
package main

import (
    "github.com/gofiber/fiber/v3"
    showprovider "github.com/nikescar/showprovider-fiber"
)

func main() {
    app := fiber.New()

    app.Use(showprovider.New())

    app.Get("/", func(c fiber.Ctx) error {
        return c.SendString("ok")
    })

    app.Listen(":3000")
}
```

### Custom configuration

```go
app.Use(showprovider.New(showprovider.Config{
    Header: "X-Hosting-Provider", // response header name; defaults to "X-Provider"
    Next: func(c fiber.Ctx) bool {
        return c.Get("X-Internal") == "true" // skip middleware when true
    },
}))
```

## Behaviour

1. Resolves this server's external IP via one of five public endpoints (random order, first success wins).
2. Looks up the IP in a bundled Korea CIDR table.
3. Sets the response header (`X-Provider` by default) to the provider's company name.
4. If the IP matches no known CIDR, the header value is `"Unknown"`.

### Response header

| Header | Value |
|---|---|
| `X-Provider` (default) | Hosting provider company name, e.g. `Naver Cloud` |

## Using DetectProvider directly

```go
info, err := showprovider.DetectProvider()
if err != nil {
    log.Fatal(err)
}
fmt.Println(info.CompanyName)  // e.g. "Naver Cloud"
fmt.Println(info.Group)        // e.g. "Cloud/IDC"
fmt.Println(info.ExternalIP)   // e.g. "101.101.1.1"
fmt.Println(info.ProviderSlug) // e.g. "nbp-net"
```

`DetectProvider` caches its result after the first successful call.

## Provider groups

| Group | Examples |
|---|---|
| `Telecom` | KT, SK Broadband, LG Uplus |
| `Cloud/IDC` | Naver Cloud, NHN Cloud, Google Cloud Korea (구글클라우드코리아(유)), Cafe24, Gabia, KINX |
| `Cable` | LG HelloVision, D'Live, CMB, JCN |
| `Enterprise` | Shinsegae I&C, Lotte Innovate, Koscom |
| `Public` | KISTI, KERIS, NIA |
