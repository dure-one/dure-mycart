# Implementation Report: Product Scheduler Frontend

## Summary
Admin product form gains a ScheduleConfig panel (enable toggle, schedule type selector, mode, required flag, dynamic field editor). Customer product page renders a ScheduleForm when the product has schedule fields; collected data flows into the cart and checkout payload.

## Assessment vs Reality

| Metric | Predicted | Actual |
|---|---|---|
| Complexity | Medium | Medium |
| Files Changed | 10–12 | 12 |
| Deviations | — | 2 minor |

## Tasks Completed

| # | Task | Status | Notes |
|---|---|---|---|
| 1 | Admin types (models.ts) | Complete | |
| 2 | productForm.ts | Complete | |
| 3 | ScheduleConfig.svelte (admin) | Complete | Used `$effect` reactivity instead of per-field onchange wrappers |
| 4 | ProductForm.svelte integration | Complete | Imported `ScheduleConfig` as `ScheduleConfigType` to avoid name collision with Svelte component |
| 5 | Admin i18n en.json + ko.json | Complete | |
| 6 | Site types (models.ts) | Complete | |
| 7 | cart.ts store | Complete | No change needed; `add()` spreads CartItem which now includes schedule_data |
| 8 | toggleCartItem utils | Complete | Added `scheduleData` param |
| 9 | ScheduleForm.svelte (site) | Complete | |
| 10 | Product page integration | Complete | |
| 11 | checkout.ts (both map calls) | Complete | |
| 12 | Site i18n en.json + ko.json | Complete | |

## Validation Results

| Level | Status | Notes |
|---|---|---|
| Static Analysis (admin) | Pass | 0 errors, 83 pre-existing warnings |
| Static Analysis (site) | Pass | 0 errors, 8 pre-existing warnings |
| Go tests | Pass | 1641 passed in 44 packages |

## Files Changed

| File | Action | Notes |
|---|---|---|
| `web/admin/src/lib/types/models.ts` | UPDATED | Added ScheduleFieldDef, ScheduleConfig, schedule_config on Product |
| `web/admin/src/routes/products/productForm.ts` | UPDATED | schedule_config in form data, empty form, convert, prepare |
| `web/admin/src/lib/components/product/ScheduleConfig.svelte` | CREATED | Admin schedule config editor |
| `web/admin/src/routes/products/ProductForm.svelte` | UPDATED | Import + handler + ScheduleConfig component |
| `web/admin/src/lib/i18n/locales/en.json` | UPDATED | 11 schedule keys |
| `web/admin/src/lib/i18n/locales/ko.json` | UPDATED | 11 schedule keys (Korean) |
| `web/site/src/lib/types/models.ts` | UPDATED | ScheduleFieldDef, ScheduleConfig, schedule_config on Product, schedule_data on CartItem |
| `web/site/src/lib/utils/cart.ts` | UPDATED | scheduleData param on toggleCartItem |
| `web/site/src/lib/components/ScheduleForm.svelte` | CREATED | Customer-facing dynamic schedule form |
| `web/site/src/routes/products/[slug]/+page.svelte` | UPDATED | ScheduleForm integration |
| `web/site/src/lib/utils/checkout.ts` | UPDATED | schedule_data in both cart.map calls |
| `web/site/src/lib/i18n/locales/en.json` | UPDATED | 2 schedule keys |
| `web/site/src/lib/i18n/locales/ko.json` | UPDATED | 2 schedule keys (Korean) |

## Deviations from Plan

1. **Cart store Task 7**: No changes needed. `cart.ts` store's `add()` method spreads `CartItem`, so `schedule_data` flows through automatically once the type was updated.
2. **ScheduleConfig.svelte**: Used `$effect` with field-tracking for reactivity instead of per-field `onchange` wrappers. Avoids `FormSelect.onchange: (event: Event) => void` type mismatch.
3. **ProductForm.svelte import naming**: Svelte component import named `ScheduleConfig`; type alias imported as `ScheduleConfigType` to avoid collision.

## Next Steps
- [ ] Phase 2: `product_slot` table, slot management API, booking conflict detection
- [ ] Code review: `/code-review`
- [ ] PR: `/prp-pr`
