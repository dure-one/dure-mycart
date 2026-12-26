# Local Review: feat/product-scheduler-type

**Reviewed**: 2026-12-26
**Branch**: feat/product-scheduler-type → main
**Decision**: REQUEST CHANGES

## Summary
Feature is well-structured and covers the full stack. One HIGH issue: PostgreSQL round-trip format corruption on `start_time`/`end_time` from TIMESTAMP column type. Two MEDIUM issues: Svelte stale-value closure in `handleTypeChange` and silent unmarshal errors for `schedule_config` column.

## Findings

### HIGH

**`migrations/20270103000000_product_slot.sql` + `internal/queries/product_slots.go`**
`start_time` and `end_time` are defined as `TIMESTAMP` but scanned as `sql.NullString`.
- SQLite stores TIMESTAMP as text, so it round-trips cleanly.
- PostgreSQL returns a `time.Time` for TIMESTAMP columns. `database/sql` `convertAssign` formats that as RFC3339 (`"2026-12-26T15:04:00Z"`) — different from the input `"2026-12-26T15:04"` format. Admin and site displays would show `"2026-12-26T15:04:00Z"`, and logic comparing the string to the input format would diverge.
- **Fix**: Change migration to `TEXT NOT NULL` for `start_time`/`end_time`. Values are user-provided strings — no arithmetic on them is performed.

### MEDIUM

**`web/admin/src/lib/components/product/ScheduleConfig.svelte` line ~110**
```svelte
onchange={() => handleTypeChange(cfg.krp_type)}
```
In Svelte 5, `bind:value` is a reactive binding. The native `change` event (carrying `onchange`) may fire before the runes scheduler flushes the bind update back to `cfg.krp_type`. If so, `cfg.krp_type` is the **old** type when `handleTypeChange` reads it, applying the wrong preset.
- **Fix**: Read from the event target instead:
```svelte
onchange={(e) => handleTypeChange((e.currentTarget as HTMLSelectElement).value)}
```
Note: FormSelect passes its inner `<select>`'s native event as `(event: Event)`, so `e.currentTarget` is the select element.

**`internal/queries/products_get.go:202` and `internal/queries/products_list.go:299`**
```go
if err := json.Unmarshal([]byte(r.scheduleConfig.String), cfg); err == nil {
    product.ScheduleConfig = cfg
}
```
Unmarshal errors are silently dropped. A row with corrupted `schedule_config` JSON returns a product with `ScheduleConfig = nil` — no log, no metric. A required-schedule product would appear unscheduled.
- **Fix**: Log the error at warn level before continuing.

### LOW

**`internal/handlers/private/product_slot.go` AddProductSlot**
No upper bound on `capacity`. A request with `capacity = MaxInt32` would succeed.
- **Fix**: Add `if slot.Capacity > 10000 { return webutil.StatusBadRequest(c, "capacity out of range") }`.

**`web/site/src/lib/components/ScheduleForm.svelte` — `role='product'` fields**
Fields with `role='product'` render as readonly inputs but are initialized to `''`. The intent (pre-fill from product data) has no implementation yet, so customers see an empty readonly box.
- Not blocking, but should be noted for the follow-up ticket.

## Validation Results

| Check | Result |
|---|---|
| go vet | Pass |
| go build | Pass |
| go test (1652 tests) | Pass |
| Admin TS (bun check) | Pass — 0 errors |
| Site TS (bun check) | Pass — 0 errors |

## Files Reviewed
- `internal/models/schedule.go` — Added
- `internal/models/cart.go` — Modified
- `internal/models/products.go` — Modified
- `internal/queries/product_slots.go` — Added
- `internal/queries/product_slots_test.go` — Added
- `internal/queries/cart_validate.go` — Modified
- `internal/queries/cart_test.go` — Modified
- `internal/queries/products_get.go` — Modified
- `internal/queries/products_list.go` — Modified
- `internal/queries/products_write.go` — Modified
- `internal/handlers/private/product_slot.go` — Added
- `internal/handlers/public/product_slot.go` — Added
- `internal/routes/api_private_routes.go` — Modified
- `internal/routes/api_public_routes.go` — Modified
- `migrations/20270102000000_product_schedule_config.sql` — Added
- `migrations/20270103000000_product_slot.sql` — Added
- `web/admin/src/lib/components/product/ScheduleConfig.svelte` — Added
- `web/admin/src/lib/components/product/ProductSlots.svelte` — Added
- `web/admin/src/lib/types/models.ts` — Modified
- `web/admin/src/lib/i18n/locales/en.json` — Modified
- `web/admin/src/lib/i18n/locales/ko.json` — Modified
- `web/admin/src/routes/products/ProductForm.svelte` — Modified
- `web/admin/src/routes/products/productForm.ts` — Modified
- `web/site/src/lib/components/ScheduleForm.svelte` — Added
- `web/site/src/lib/types/models.ts` — Modified
- `web/site/src/lib/utils/cart.ts` — Modified
- `web/site/src/lib/utils/checkout.ts` — Modified
- `web/site/src/routes/products/[slug]/+page.svelte` — Modified
