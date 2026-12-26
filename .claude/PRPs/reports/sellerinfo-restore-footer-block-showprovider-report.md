# Implementation Report: Restore Sellerinfo + Footer Business Block + ShowProvider

## Summary
Restored captcha-gated sellerinfo endpoints deleted in commit 0de8ac5. Added Korean business info block to site footer for the disabled state. Injected hosting provider via showprovider-fiber into /api/settings.

## Assessment vs Reality

| Metric | Predicted | Actual |
|---|---|---|
| Complexity | Medium | Medium |
| Confidence | 8/10 | Accurate |
| Files Changed | 7 | 8 (+ vendor dir) |

## Tasks Completed

| # | Task | Status | Notes |
|---|---|---|---|
| 1 | Add go-captcha + showprovider deps | Complete | showprovider-fiber used local `replace` → vendored; see Deviations |
| 2 | Restore sellerinfo.go | Complete | 271 lines recovered from deleted commit diff |
| 3 | Restore sellerinfo_test.go | Complete | 144 lines recovered from deleted commit diff |
| 4 | Re-add sellerinfo routes (public) | Complete | Inserted before `c.Use("/api/customer/", ...)` at line 30 |
| 5 | Add cloud_service_provider to Settings | Complete | Non-fatal: empty string on detection failure |
| 6 | Add cloud_service_provider TS type | Complete | Optional field in Settings.main |
| 7 | Update Footer.svelte | Complete | else-if branch for disabled state with Korean block |

## Validation Results

| Level | Status | Notes |
|---|---|---|
| Static Analysis | Pass | `go build ./...` clean; 1 pre-existing TS error in vitest.config.ts |
| Unit Tests | Pass | 3 sellerinfo tests pass |
| Build | Pass | `go build -mod=vendor ./...` clean |
| Full Suite | Pass | 1641 Go tests pass |
| Edge Cases | Pass | cloudProvider empty string hides span; footerMd hides block |

## Files Changed

| File | Action | Notes |
|---|---|---|
| `internal/handlers/public/sellerinfo.go` | CREATED | +271 lines, full recovery |
| `internal/handlers/public/sellerinfo_test.go` | CREATED | +144 lines, full recovery |
| `internal/routes/api_public_routes.go` | UPDATED | +6 lines, 3 public routes |
| `internal/handlers/public/setting.go` | UPDATED | +12 lines, showprovider import + DetectProvider call |
| `go.mod` | UPDATED | +6 lines, 3 deps + replace directive |
| `go.sum` | UPDATED | +34 lines |
| `web/site/src/lib/components/Footer.svelte` | UPDATED | +19 lines, Korean block + cloudProvider derived |
| `web/site/src/lib/types/models.ts` | UPDATED | +1 line |
| `vendor/` | UPDATED | Vendored new deps including showprovider-fiber |

## Deviations from Plan

**showprovider-fiber module path mismatch** — The plan predicted a possible hyphen/underscore issue. Confirmed: GitHub repo is `showprovider_fiber` (underscore) but go.mod declares `github.com/nikescar/showprovider-fiber` (hyphen). Git could not resolve the module via GOPROXY or direct HTTPS. Resolution: cloned repo to `/tmp/showprovider_fiber`, added `replace github.com/nikescar/showprovider-fiber => /tmp/showprovider_fiber` in go.mod, then ran `go mod vendor` to capture the source in the vendor directory. The replace directive is in go.mod but the vendor copy makes builds self-contained.

**Action required**: Rename the GitHub repo from `showprovider_fiber` to `showprovider-fiber`, or change the module path in its go.mod to `github.com/nikescar/showprovider_fiber`. Once fixed, remove the `replace` directive and run `go mod tidy && go mod vendor`.

## Tests Written

| Test File | Tests |
|---|---|
| `internal/handlers/public/sellerinfo_test.go` | TestGetSellerInfo_DirectAccess, TestGetSellerInfo_Disabled, TestGenerateCaptcha |

## Next Steps
- [ ] Fix showprovider-fiber module/repo name mismatch (rename GitHub repo or module path)
- [ ] Remove `replace` directive from go.mod after fix
- [ ] Code review via `/code-review`
- [ ] Create PR via `/prp-pr`
