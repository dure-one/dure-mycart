# Implementation Report: Product Scheduler Type (Phase 1)

## Summary
Added `schedule_config` JSON column to the `product` table and `ScheduleData`
to `CartProduct`. All 8 KRP business types defined with their conventional field
sets. Cart validation rejects checkout when a product requires schedule data but
none is supplied.

## Assessment vs Reality

| Metric | Predicted (Plan) | Actual |
|---|---|---|
| Complexity | Medium | Medium |
| Files Changed | 8–10 | 8 (+ 1 golden snapshot) |

## Tasks Completed

| # | Task | Status | Notes |
|---|---|---|---|
| 1 | Migration — schedule_config column | Complete | NULL default, no empty string |
| 2 | Model — ScheduleConfig struct | Complete | Placed in new `internal/models/schedule.go` |
| 3 | Model — ScheduleData on CartProduct | Complete | `map[string]any`, omitempty |
| 4 | Queries — scan schedule_config (detail) | Complete | `sql.NullString`, JSON decode |
| 5 | Queries — write schedule_config | Complete | `scheduleConfigOrNull` helper |
| 5b | Queries — scan schedule_config (list) | Complete | Required for cart validation path |
| 8 | Cart validation — schedule_data check | Complete | `validateScheduleData` in cart_validate.go |

## Deviations from Plan

- ScheduleConfig types placed in new `internal/models/schedule.go` (not appended to `products.go`) — cleaner separation.
- Handlers (Tasks 6 & 7) required no changes — binding and JSON serialisation are automatic via the model field.

## Validation Results

| Level | Status | Notes |
|---|---|---|
| Static Analysis | Pass | `go build ./...` zero errors |
| Unit Tests | Pass | 1641 passed, 44 packages |
| Migrations | Pass | SQLite schema conformance passes |
| SQL Golden | Pass | Updated with `-update` flag |

## Files Changed

| File | Action | Lines |
|---|---|---|
| `migrations/20270102000000_product_schedule_config.sql` | CREATED | +8 |
| `internal/models/schedule.go` | CREATED | +110 |
| `internal/models/products.go` | UPDATED | +3 |
| `internal/models/cart.go` | UPDATED | +2 |
| `internal/queries/products_get.go` | UPDATED | +10 |
| `internal/queries/products_list.go` | UPDATED | +13 |
| `internal/queries/products_write.go` | UPDATED | +30 |
| `internal/queries/cart_validate.go` | UPDATED | +39 |
| `internal/queries/testdata/sql_golden.txt` | UPDATED | +19/-4 |

## Next Steps
- [ ] Frontend: admin product form schedule_config fields (SvelteKit)
- [ ] Frontend: customer checkout schedule_data fields
- [ ] Phase 2: `product_slot` table, slot management API, booking conflict detection
