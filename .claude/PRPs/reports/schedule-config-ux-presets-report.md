# Implementation Report: Schedule Config UX & Field Presets

## Summary
Fixed missing translations (keys were in `pages.*`, components used `products.*`), simplified KRP type labels, removed unused mode selector from admin UI, added `HideFromCustomer`/`Role` to `ScheduleFieldDef`, updated `DefaultScheduleFields` to new preset spec, preset fields auto-load on type selection in admin, and site form now skips hidden/setup fields.

## Assessment vs Reality

| Metric | Predicted | Actual |
|---|---|---|
| Complexity | Medium | Medium |
| Files Changed | 9 | 9 |

## Tasks Completed

| # | Task | Status | Notes |
|---|---|---|---|
| 1 | ScheduleFieldDef + DefaultScheduleFields | done | Added `HideFromCustomer`, `Role`; replaced preset map |
| 2 | cart_validate.go skip hidden fields | done | Added `HideFromCustomer` guard |
| 3 | Admin i18n move pages→products | done | Also renamed ShowCustomer→HideFromCustomer key |
| 4 | Admin TS types | done | |
| 5 | ScheduleConfig.svelte rewrite | done | Simplified labels, removed mode UI, added presets, role/hide inputs |
| 6 | ProductSlots.svelte | done | No changes needed — calls already used `products.*` |
| 7 | Site TS types | done | |
| 8 | Site ScheduleForm.svelte | done | Skips hidden fields; role=product=readonly; role=category=text |

## Validation Results

| Level | Status | Notes |
|---|---|---|
| Static Analysis (Go) | Pass | go build clean |
| Unit Tests | Pass | 1652 tests |
| Build (TS) | Pass | admin: 0 errors, site: 0 errors |

## Files Changed

| File | Action |
|---|---|
| `internal/models/schedule.go` | UPDATED — HideFromCustomer, Role fields; new DefaultScheduleFields |
| `internal/queries/cart_validate.go` | UPDATED — HideFromCustomer guard |
| `web/admin/src/lib/i18n/locales/en.json` | UPDATED — moved schedule/slot from pages to products |
| `web/admin/src/lib/i18n/locales/ko.json` | UPDATED — same |
| `web/admin/src/lib/types/models.ts` | UPDATED — ScheduleFieldDef +hide_from_customer, role |
| `web/admin/src/lib/components/product/ScheduleConfig.svelte` | UPDATED — full rewrite |
| `web/site/src/lib/types/models.ts` | UPDATED — ScheduleFieldDef +hide_from_customer, role |
| `web/site/src/lib/components/ScheduleForm.svelte` | UPDATED — hidden field filter, role rendering |

## Deviations from Plan
- `scheduleFieldShowCustomer` → renamed to `scheduleFieldHideFromCustomer` (inverted boolean semantics, clearer UI label)
- Role selector uses native `<select>` (not FormSelect) because empty-string key conflicts with FormSelect's disabled placeholder option

## Next Steps
- [ ] Code review via `/code-review`
- [ ] PR via `/prp-pr`
