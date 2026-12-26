# Plan: Restore Sellerinfo + Footer Business Block + ShowProvider

## Summary
Restore the captcha-gated sellerinfo endpoints deleted in commit 0de8ac5. Update the site footer to show a plain Korean business-info block when sellerinfo is disabled (and hide it when footer_md is set). Inject the hosting provider name into /api/settings using the showprovider_fiber middleware so the block can display `{{cloudserviceprovider}}`.

## User Story
As a site visitor, I want to either verify my identity via rotate-captcha to view seller details (when sellerinfo is enabled) or read the business registration data directly in the footer (when disabled), so that the shop meets Korean e-commerce disclosure requirements.

## Problem → Solution
Sellerinfo captcha endpoints were deleted in 0de8ac5 → restore handler + test + routes + go-captcha deps. Footer shows no business info when sellerinfo is disabled → add Korean reg block. Cloud provider unknown to frontend → add showprovider_fiber call in Settings handler, pipe result through /api/settings. When footer_md is set → both elements are hidden.

## Metadata
- **Complexity**: Medium
- **Source PRD**: N/A
- **PRD Phase**: N/A
- **Estimated Files**: 8

---

## UX Design

### Before (disabled state)
```
Footer bottom-right: [poweredBy link only]
(no business registration info visible)
```

### After (disabled state)
```
Footer bottom-right:
사업자등록번호 : 123-45-67890  통신판매업신고번호 : 2024-Seoul-1234  대표이사 : John Doe
사업자등록정보확인이메일 : contact@test.com
주소 : 123 Test St  호스팅 서비스 제공 : Naver Cloud
대표전화 010-1234-5678
```

### After (enabled state)
```
Footer bottom-right: [사업자 정보확인 button] (opens rotate-captcha modal → reveals info)
```

### Interaction Changes
| Touchpoint | Before | After | Notes |
|---|---|---|---|
| Footer / sellerinfo enabled | button opens captcha modal | same (restored) | was broken after 0de8ac5 |
| Footer / sellerinfo disabled | nothing | Korean biz info block | plain text, no captcha |
| Footer / footer_md set | sellerinfo button hidden | block also hidden | requirement 4 |
| /api/sellerinfo/captcha | 404 | rotate captcha image | restored |
| /api/sellerinfo/verify | 404 | angle verification | restored |
| /api/sellerinfo | 404 | gated seller info | restored |
| /api/settings main | no cloud_service_provider | adds cloud_service_provider | showprovider_fiber |

---

## Mandatory Reading

| Priority | File | Lines | Why |
|---|---|---|---|
| P0 | `internal/handlers/public/setting.go` | all | Settings handler pattern to follow when adding cloud_service_provider |
| P0 | `internal/routes/api_public_routes.go` | all | Where to re-add the 3 sellerinfo routes |
| P0 | `web/site/src/lib/components/Footer.svelte` | all | Where to add the disabled block |
| P1 | `web/site/src/lib/types/models.ts` | 74-100 | Settings and SellerinfoSettings types |
| P1 | `internal/models/setting_sellerinfo.go` | all | Sellerinfo struct fields (Enabled, BusinessRegNumber, etc.) |
| P2 | `web/site/src/lib/components/SellerInfoModal.svelte` | all | Calls /api/sellerinfo/captcha + /api/sellerinfo — verify these paths match |

## External Documentation

| Topic | Source | Key Takeaway |
|---|---|---|
| showprovider_fiber | github.com/nikescar/showprovider_fiber | `showprovider.DetectProvider()` returns `{CompanyName, Group, ExternalIP, ProviderSlug}`; caches after first call; module path `github.com/nikescar/showprovider-fiber` |
| go-captcha v2 | removed from go.mod in 0de8ac5 | `go get github.com/wenlng/go-captcha/v2@v2.0.5` and `github.com/wenlng/go-captcha-assets@v1.0.7` |

---

## Patterns to Mirror

### NAMING_CONVENTION
```go
// SOURCE: internal/handlers/public/setting.go:34-35
func Settings(c fiber.Ctx) error {
    db := queries.DB()
    log := logging.New()
```

### ERROR_HANDLING
```go
// SOURCE: internal/handlers/public/setting.go:38-42
settingMain, err := queries.GetSettingByGroup[models.Main](c.Context(), db)
if err != nil {
    log.ErrorStack(err)
    return webutil.StatusInternalServerError(c)
}
```

### RESPONSE_PATTERN
```go
// SOURCE: internal/handlers/public/setting.go:103-106
return webutil.Response(c, fiber.StatusOK, "Settings", map[string]any{
    "main": map[string]string{...},
    ...
})
```

### ROUTE_REGISTRATION
```go
// SOURCE: internal/routes/api_public_routes.go:26-30
// These 3 routes MUST sit before c.Use("/api/customer/", ...) at line 30.
// No Group, no JWT, no AuthLimiter — anonymous public access only.
c.Get("/api/settings", handlers.Settings)
c.Get("/api/sellerinfo/captcha", handlers.GenerateCaptcha)
c.Post("/api/sellerinfo/verify", handlers.VerifyCaptcha)
c.Get("/api/sellerinfo", handlers.GetSellerInfo) // auth: X-Access-Token from VerifyCaptcha only
```

### SVELTE5_DERIVED
```svelte
// SOURCE: web/site/src/lib/components/Footer.svelte:17-22
let settings = $derived($settingsStore)
let footerMd = $derived(settings?.main?.footer_md || '')
let sellerinfo = $derived(settings?.sellerinfo)
```

---

## Files to Change

| File | Action | Justification |
|---|---|---|
| `internal/handlers/public/sellerinfo.go` | CREATE | Restore deleted handler (GenerateCaptcha, VerifyCaptcha, GetSellerInfo) |
| `internal/handlers/public/sellerinfo_test.go` | CREATE | Restore deleted tests |
| `internal/routes/api_public_routes.go` | UPDATE | Re-add 3 sellerinfo routes |
| `internal/handlers/public/setting.go` | UPDATE | Add cloud_service_provider to main map via showprovider.DetectProvider() |
| `go.mod` | UPDATE | Add github.com/wenlng/go-captcha/v2, github.com/wenlng/go-captcha-assets, github.com/nikescar/showprovider-fiber |
| `web/site/src/lib/types/models.ts` | UPDATE | Add `cloud_service_provider?: string` to Settings.main |
| `web/site/src/lib/components/Footer.svelte` | UPDATE | Add disabled Korean biz block; keep footerMd hide logic |

## NOT Building
- Admin UI changes for sellerinfo (already exists)
- Persistent captcha store (in-memory map is the original design; production concurrency fix is out of scope)
- New sellerinfo fields beyond those in models.Sellerinfo
- Cloud provider detection for non-Korean providers (showprovider_fiber already limits to Korea CIDR)

---

## Step-by-Step Tasks

### Task 1: Restore go-captcha and add showprovider_fiber to go.mod
- **ACTION**: Add three Go dependencies
- **IMPLEMENT**:
  ```bash
  go get github.com/wenlng/go-captcha/v2@v2.0.5
  go get github.com/wenlng/go-captcha-assets@v1.0.7
  go get github.com/nikescar/showprovider-fiber
  ```
- **MIRROR**: Existing go.mod style (all require entries in one block)
- **GOTCHA**: Module name in go.mod may be `showprovider-fiber` (hyphen) while package import path uses `showprovider` as the package name. Confirm with `go get` output.
- **VALIDATE**: `go mod tidy` completes without errors; both packages appear in `go.mod`

### Task 2: Restore internal/handlers/public/sellerinfo.go
- **ACTION**: Create the file with the full content recovered from the deleted commit
- **IMPLEMENT**: Extract full content via:
  ```bash
  git show 0de8ac5f -- internal/handlers/public/sellerinfo.go | grep "^-" | sed 's/^-//'
  ```
  Write all 271 lines verbatim to `internal/handlers/public/sellerinfo.go`. Key functions: `GenerateCaptcha`, `VerifyCaptcha`, `GetSellerInfo`, `cleanupExpiredCaptchas`, `cleanupExpiredVerified`, `abs`.
- **IMPORTS** (from deleted file):
  ```go
  import (
      "crypto/rand"
      "encoding/base64"
      "time"
      "github.com/gofiber/fiber/v3"
      "github.com/wenlng/go-captcha-assets/resources/imagesv2"
      "github.com/wenlng/go-captcha/v2/rotate"
      "github.com/dure-one/dure-mycart/internal/models"
      "github.com/dure-one/dure-mycart/internal/queries"
      "github.com/dure-one/dure-mycart/pkg/logging"
      "github.com/dure-one/dure-mycart/pkg/webutil"
  )
  ```
- **GOTCHA**: `captchaStore` and `verifiedStore` are package-level vars — the test file seeds `verifiedStore` directly; keep them exported-enough for the test.
- **VALIDATE**: `go build ./internal/handlers/public/...` passes

### Task 3: Restore internal/handlers/public/sellerinfo_test.go
- **ACTION**: Create the test file with full content recovered from the deleted commit
- **IMPLEMENT**: Extract full content via:
  ```bash
  git show 0de8ac5f -- internal/handlers/public/sellerinfo_test.go | grep "^-" | sed 's/^-//'
  ```
  Three tests: `TestGetSellerInfo_DirectAccess`, `TestGetSellerInfo_Disabled`, `TestGenerateCaptcha`. Key pattern: seed `verifiedStore[testToken]` directly to bypass captcha in tests.
- **MIRROR**: ERROR_HANDLING pattern; uses `testutil.SetupTestApp(t)`
- **VALIDATE**: `go test ./internal/handlers/public/... -run TestGetSellerInfo -count=1` passes

### Task 4: Re-add sellerinfo routes (public — no admin auth)
- **ACTION**: Insert 3 routes into api_public_routes.go as bare, unauthenticated endpoints
- **IMPLEMENT**: Place all 3 routes immediately after the `/api/settings` line and **before** the first `c.Use(...)` call (currently line 30: `c.Use("/api/customer/", middleware.CSRFProtect())`). No middleware wrapper, no group, no JWT:
  ```go
  c.Get("/api/settings", handlers.Settings)

  // Seller info with captcha protection — public, no admin auth
  c.Get("/api/sellerinfo/captcha", handlers.GenerateCaptcha)
  c.Post("/api/sellerinfo/verify", handlers.VerifyCaptcha)
  c.Get("/api/sellerinfo", handlers.GetSellerInfo)
  ```
- **AUTH CONTRACT**: `GetSellerInfo` checks only `X-Access-Token` (issued by `VerifyCaptcha` after the user solves the rotate-captcha). It never checks a JWT or admin session. Any anonymous caller can run the full flow: captcha → verify → data.
- **GOTCHA**: Do NOT place these routes inside any `c.Group(...)` that carries a middleware, and do NOT add `middleware.JWTProtected()` or `middleware.AuthLimiter()` to them. The captcha is the access gate.
- **MIRROR**: ROUTE_REGISTRATION pattern (bare `c.Get`/`c.Post` on the top-level app, same as `/api/settings`)
- **VALIDATE**: Without any session cookie or Authorization header: `curl /api/sellerinfo/captcha` → 200; `curl /api/sellerinfo` without X-Access-Token → 400 (not 401 JWT, not 403)

### Task 5: Add cloud_service_provider to Settings handler
- **ACTION**: Call `showprovider.DetectProvider()` in `internal/handlers/public/setting.go` and add result to response
- **IMPLEMENT**:
  1. Add import: `showprovider "github.com/nikescar/showprovider-fiber"` (verify package name after go get)
  2. In `Settings` func, before the return:
     ```go
     cloudProvider := ""
     if info, err := showprovider.DetectProvider(); err == nil {
         cloudProvider = info.CompanyName
     }
     ```
  3. Add to main map:
     ```go
     "main": map[string]string{
         "site_name":              settingMain.SiteName,
         "domain":                 settingMain.Domain,
         "currency":               settingPayment.Currency,
         "footer_md":              settingMain.FooterMD,
         "date_time_format":       settingMain.DateTimeFormat,
         "cloud_service_provider": cloudProvider,
     },
     ```
- **MIRROR**: ERROR_HANDLING pattern (non-fatal: empty string on error, don't return 500)
- **GOTCHA**: `DetectProvider()` caches after first call — safe for high-traffic settings endpoint. If the module uses a different function signature (e.g., takes a resolver arg), adapt accordingly after reading the actual source.
- **VALIDATE**: `go build ./...` passes; `curl /api/settings | jq .result.main.cloud_service_provider` returns a string

### Task 6: Add cloud_service_provider to TypeScript types
- **ACTION**: Update `web/site/src/lib/types/models.ts`
- **IMPLEMENT**: In `Settings.main` add:
  ```ts
  cloud_service_provider?: string
  ```
  After `date_time_format?: string`
- **MIRROR**: Optional field pattern matching `footer_md?: string`, `date_time_format?: string`
- **VALIDATE**: `cd web/site && bun run check` passes (no type errors)

### Task 7: Update Footer.svelte with disabled Korean block
- **ACTION**: Add Korean business info block for the disabled state; keep footerMd hide logic
- **IMPLEMENT**: In `Footer.svelte`:
  1. Add derived: `let cloudProvider = $derived(settings?.main?.cloud_service_provider || '')`
  2. Replace the existing `{#if !footerMd}` div block so that it reads:
     ```svelte
     {#if !footerMd}
       <div class="flex flex-col gap-2">
         {#if settings?.sellerinfo?.enabled}
           <button
             onclick={() => showSellerModal = true}
             class="cursor-pointer text-xs font-black tracking-wider text-yellow-300 uppercase transition-colors duration-200 hover:text-white"
           >
             {t('footer.sellerInfo')}
           </button>
         {:else if settings?.sellerinfo?.business_reg_number}
           <div class="text-xs text-gray-400 leading-relaxed">
             <span>사업자등록번호 : {settings.sellerinfo.business_reg_number}</span>
             <span class="ml-2">통신판매업신고번호 : {settings.sellerinfo.ecommerce_license || ''}</span>
             <span class="ml-2">대표이사 : {settings.sellerinfo.representative || ''}</span>
             <br />
             <span>사업자등록정보확인이메일 : {settings.sellerinfo.email || ''}</span>
             <br />
             <span>주소 : {settings.sellerinfo.business_address || ''}</span>
             {#if cloudProvider}
               <span class="ml-2">호스팅 서비스 제공 : {cloudProvider}</span>
             {/if}
             <br />
             <span>대표전화 {settings.sellerinfo.customer_service || ''}</span>
           </div>
         {/if}
         <a
           target="_blank"
           rel="noopener noreferrer"
           href="https://github.com/dure-one/dure-mycart"
           class="cursor-pointer text-xs font-black tracking-wider text-yellow-300 uppercase transition-colors duration-200 hover:text-white"
         >
           {t('footer.poweredBy')}
         </a>
       </div>
     {/if}
     ```
- **MIRROR**: SVELTE5_DERIVED pattern; existing footer button class reused on the button
- **GOTCHA**: `{:else if settings?.sellerinfo?.business_reg_number}` guards prevent rendering an empty block when sellerinfo is entirely unset (e.g., fresh install). Do not render block when all fields are empty.
- **VALIDATE**: Dev server shows block in footer when sellerinfo.enabled=false and business_reg_number is set; block disappears when footer_md is set.

---

## Testing Strategy

### Unit Tests

| Test | Input | Expected Output | Edge Case? |
|---|---|---|---|
| TestGetSellerInfo_DirectAccess | valid access token + enabled sellerinfo | 200 + business fields | No |
| TestGetSellerInfo_Disabled | valid token + disabled sellerinfo | 404 | No |
| TestGenerateCaptcha | GET /api/sellerinfo/captcha | 200 + master_image, thumb_image, token | No |

### Edge Cases Checklist
- [ ] sellerinfo.enabled=false AND all fields empty → no block rendered
- [ ] footerMd set → neither button nor block visible
- [ ] showprovider detection fails (non-Korean IP) → cloud_service_provider="" → span hidden
- [ ] captcha token expired (5 min) → 400 on verify
- [ ] access token expired (10 min) → 401 on /api/sellerinfo

---

## Validation Commands

### Static Analysis
```bash
go build ./...
```
EXPECT: Zero errors

### Unit Tests
```bash
go test ./internal/handlers/public/... -run "TestGetSellerInfo|TestGenerateCaptcha" -count=1 -v
```
EXPECT: All pass

### Full Test Suite
```bash
go test ./... -count=1 -race
```
EXPECT: No regressions

### TypeScript Check
```bash
cd web/site && bun run check
```
EXPECT: Zero type errors

### Manual Validation
- [ ] Admin → Settings → Sellerinfo: enable, fill fields, save
- [ ] Site footer: button appears, click it, rotate-captcha loads, solve it, seller info shown
- [ ] Admin → Settings → Sellerinfo: disable
- [ ] Site footer: Korean biz block visible with correct field values and cloud provider name
- [ ] Admin → Settings → Main: set footer_md to any text, save
- [ ] Site footer: neither button nor block visible

---

## Acceptance Criteria
- [ ] /api/sellerinfo/captcha returns rotate captcha image data
- [ ] /api/sellerinfo/verify validates angle and returns access token
- [ ] /api/sellerinfo returns seller fields behind access token
- [ ] /api/settings includes `cloud_service_provider` in main object
- [ ] Footer shows captcha button when sellerinfo.enabled=true and footerMd is empty
- [ ] Footer shows Korean biz block when sellerinfo.enabled=false and business_reg_number is set and footerMd is empty
- [ ] Footer hides both when footerMd is set
- [ ] All tests pass, no type errors

## Risks
| Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|
| showprovider-fiber module path mismatch (hyphen vs underscore) | Medium | Build fails | Confirm with `go get` output; check go.mod entry |
| showprovider.DetectProvider() signature differs from README | Low | Compile error | Read actual .go source after `go get`, adapt call |
| go-captcha-assets imagesv2 path changed in v1.0.7 | Low | Compile error | Run `go get` and confirm import path from module source |
| In-memory captchaStore/verifiedStore not safe under -race | Low | Test failure with -race | Out of scope; original code had same design |
| Routes placed after a c.Use() or inside a Group with middleware | Low | Unexpected 401/403/CSRF on public endpoints | Task 4 GOTCHA: insert before line 30 |

## Notes
- sellerinfo_test.go test `TestGenerateCaptcha` calls the real `imagesv2.GetImages()` — test will be slow on first run as it unpacks embedded images.
- `abs()` helper in sellerinfo.go conflicts if another file in the package already defines it. Check before creating; rename to `captchaAbs` if needed.
- After Task 1 (`go get`), run `go mod tidy` to prune go.sum before committing.
