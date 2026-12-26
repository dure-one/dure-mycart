# Plan: Schedule Config UX & Field Presets

## Summary
Fix missing translations on the admin product schedule panel, simplify KRP type labels, remove the unused schedule mode selector, add `show_customer`/`role` to `ScheduleFieldDef`, update presets to match new field specs, and update the site form accordingly.

## User Story
As an admin, I want the schedule config UI to be fully translated, preset fields automatically on type selection, and show only customer-facing fields on the storefront.

## Problem → Solution
Admin panel shows `products.*` raw key strings → keys moved to correct namespace; no field presets on type select → auto-preset from `DefaultScheduleFields`; site shows setup-only fields to customers → skip `show_customer=false` fields.

## Metadata
- **Complexity**: Medium
- **Source PRD**: N/A
- **Estimated Files**: 9

---

## Files to Change

| File | Action | Justification |
|---|---|---|
| `internal/models/schedule.go` | UPDATE | Add `ShowCustomer`/`Role` to `ScheduleFieldDef`; replace `DefaultScheduleFields` |
| `internal/queries/cart_validate.go` | UPDATE | Skip `show_customer=false` fields in validation |
| `web/admin/src/lib/i18n/locales/en.json` | UPDATE | Move schedule/slot keys from `pages.*` to `products.*`; remove `scheduleMode` |
| `web/admin/src/lib/i18n/locales/ko.json` | UPDATE | Same |
| `web/admin/src/lib/types/models.ts` | UPDATE | Add `show_customer`/`role` to `ScheduleFieldDef` |
| `web/admin/src/lib/components/product/ScheduleConfig.svelte` | UPDATE | Fix `t()` calls, simplify type labels, remove mode selector, add preset-on-type-change |
| `web/admin/src/lib/components/product/ProductSlots.svelte` | UPDATE | Fix `t()` calls |
| `web/site/src/lib/types/models.ts` | UPDATE | Add `show_customer`/`role` to `ScheduleFieldDef` |
| `web/site/src/lib/components/ScheduleForm.svelte` | UPDATE | Skip `show_customer=false`; readonly display for `role=product`; text for `role=category` |

## NOT Building
- Sub-type selector within a KRP type (e.g., 식사예약 vs 포장예약 for KRP_FOOD — first variant used as default)
- Category product picker UI for `role=category` fields (renders as text input, marked with a placeholder note)
- Backend category validation
- Translations for locales other than en/ko (they fall back to English automatically)

---

## Mandatory Reading

| Priority | File | Lines | Why |
|---|---|---|---|
| P0 | `web/admin/src/lib/i18n/locales/en.json` | pages section | Keys to move |
| P0 | `web/admin/src/lib/components/product/ScheduleConfig.svelte` | all | Full rewrite needed |
| P0 | `internal/models/schedule.go` | all | Struct and defaults to update |
| P1 | `web/admin/src/lib/i18n/index.ts` | 80-100 | Translation fallback: en fallback confirmed |
| P1 | `internal/queries/cart_validate.go` | 115-171 | Loop to add ShowCustomer guard |
| P1 | `web/site/src/lib/components/ScheduleForm.svelte` | all | Fields rendering to update |
| P2 | `web/admin/src/lib/types/models.ts` | ScheduleFieldDef | Interface to extend |

---

## Patterns to Mirror

### I18N_KEY_LOCATION
// SOURCE: web/admin/src/lib/i18n/locales/en.json — products section
// All product page strings live under "products": { ... }
// Components call t('products.someKey')
"products": {
  "name": "Name",
  "scheduleConfig": "Schedule Config",   ← target structure
  ...
}

### SVELTE_EFFECT_PRESET
// SOURCE: web/admin/src/lib/components/product/ScheduleConfig.svelte:39-44
// Use $effect to react to config changes; track reactive fields with a tracker var
$effect(() => {
  const _track = cfg.krp_type + cfg.mode + ...
  void _track
  if (enabled) onchange(JSON.parse(JSON.stringify(cfg)))
})

### SCHEDULE_FIELD_DEF_GO
// SOURCE: internal/models/schedule.go:18-23
type ScheduleFieldDef struct {
    Key          string `json:"key"`
    Label        string `json:"label"`
    Type         string `json:"type"`
    Required     bool   `json:"required"`
    ShowCustomer bool   `json:"show_customer"` // NEW
    Role         string `json:"role,omitempty"` // NEW: "" | "product" | "category"
}

### CART_VALIDATE_SKIP
// SOURCE: internal/queries/cart_validate.go:156-170
// Skip non-customer fields before required check
for _, f := range cfg.Fields {
    if !f.ShowCustomer { continue }  // ← add this guard
    if !f.Required { continue }
    ...
}

---

## Step-by-Step Tasks

### Task 1: Update ScheduleFieldDef model and DefaultScheduleFields
- **ACTION**: Add `ShowCustomer bool` and `Role string` to `ScheduleFieldDef`; replace `DefaultScheduleFields` map with new presets.
- **IMPLEMENT**:
  ```go
  type ScheduleFieldDef struct {
      Key          string `json:"key"`
      Label        string `json:"label"`
      Type         string `json:"type"`
      Required     bool   `json:"required"`
      ShowCustomer bool   `json:"show_customer"`
      Role         string `json:"role,omitempty"`
  }
  ```
  Replace `DefaultScheduleFields` map (remove `KRPPublishing` entries, use new presets below).
  
  New presets (ShowCustomer/Role):
  ```go
  KRPCourier: {
      {Key: "transport_type", Label: "배송종류/운송차종류", Type: "text", Required: true, ShowCustomer: true, Role: "product"},
      {Key: "origin", Label: "출발지", Type: "text", Required: true, ShowCustomer: true},
      {Key: "destination", Label: "도착지", Type: "text", Required: true, ShowCustomer: true},
      {Key: "prep_time", Label: "준비시간", Type: "duration", Required: false, ShowCustomer: false},
      {Key: "depart_time", Label: "출발시간", Type: "datetime", Required: true, ShowCustomer: true},
      {Key: "duration", Label: "소요시간", Type: "duration", Required: true, ShowCustomer: true},
  },
  KRPDevelop: {
      {Key: "dev_type", Label: "개발종류", Type: "text", Required: true, ShowCustomer: true, Role: "product"},
      {Key: "completion_date", Label: "개발완료날짜", Type: "datetime", Required: true, ShowCustomer: true},
      {Key: "budget", Label: "예산", Type: "number", Required: true, ShowCustomer: true},
  },
  KRPFood: {
      {Key: "seat", Label: "현장예약자리", Type: "text", Required: true, ShowCustomer: true, Role: "product"},
      {Key: "food", Label: "음식", Type: "text", Required: true, ShowCustomer: true, Role: "category"},
      {Key: "prep_time", Label: "준비시간", Type: "duration", Required: false, ShowCustomer: false},
      {Key: "start_time", Label: "시작시간", Type: "datetime", Required: true, ShowCustomer: true},
  },
  KRPFreight: {
      {Key: "vehicle_type", Label: "운송차종류", Type: "text", Required: true, ShowCustomer: true, Role: "product"},
      {Key: "cargo_type", Label: "화물종류", Type: "text", Required: true, ShowCustomer: true, Role: "category"},
      {Key: "origin", Label: "출발지", Type: "text", Required: true, ShowCustomer: true},
      {Key: "destination", Label: "도착지", Type: "text", Required: true, ShowCustomer: true},
      {Key: "prep_time", Label: "준비시간", Type: "duration", Required: false, ShowCustomer: false},
      {Key: "depart_time", Label: "출발시간", Type: "datetime", Required: true, ShowCustomer: true},
      {Key: "duration", Label: "소요시간", Type: "duration", Required: true, ShowCustomer: true},
  },
  KRPLodging: {
      {Key: "room_type", Label: "방종류", Type: "text", Required: true, ShowCustomer: true, Role: "product"},
      {Key: "room_number", Label: "방번호", Type: "text", Required: true, ShowCustomer: true, Role: "category"},
      {Key: "prep_time", Label: "준비시간", Type: "duration", Required: false, ShowCustomer: false},
      {Key: "start_time", Label: "시작시간", Type: "datetime", Required: true, ShowCustomer: true},
      {Key: "end_time", Label: "종료시간", Type: "datetime", Required: true, ShowCustomer: true},
  },
  KRPMoving: {
      {Key: "vehicle_type", Label: "운송차종류", Type: "text", Required: true, ShowCustomer: true, Role: "product"},
      {Key: "move_type", Label: "이사종류", Type: "text", Required: true, ShowCustomer: true, Role: "category"},
      {Key: "origin", Label: "출발지", Type: "text", Required: true, ShowCustomer: true},
      {Key: "destination", Label: "도착지", Type: "text", Required: true, ShowCustomer: true},
      {Key: "start_time", Label: "시작시간", Type: "datetime", Required: true, ShowCustomer: true},
  },
  KRPTaxi: {
      {Key: "vehicle_type", Label: "운송차종류", Type: "text", Required: true, ShowCustomer: true, Role: "product"},
      {Key: "origin", Label: "출발지", Type: "text", Required: true, ShowCustomer: true},
      {Key: "destination", Label: "도착지", Type: "text", Required: true, ShowCustomer: true},
      {Key: "depart_time", Label: "출발시간", Type: "datetime", Required: true, ShowCustomer: true},
      {Key: "duration", Label: "소요시간", Type: "duration", Required: true, ShowCustomer: true},
  },
  KRPPublishing: {},
  ```
- **MIRROR**: SCHEDULE_FIELD_DEF_GO
- **GOTCHA**: `KRPPublishing` must remain in the map (backend validation allows it); just empty slice.
- **VALIDATE**: `go build ./internal/...`

### Task 2: Update cart_validate.go — skip non-customer fields
- **ACTION**: In `validateScheduleData`, add `if !f.ShowCustomer { continue }` before the required field check.
- **IMPLEMENT**:
  ```go
  for _, f := range cfg.Fields {
      if !f.ShowCustomer {  // ← add
          continue
      }
      if !f.Required {
          continue
      }
      ...
  ```
- **MIRROR**: CART_VALIDATE_SKIP
- **GOTCHA**: `ShowCustomer` defaults to `false` on the zero-value struct (old data with no ShowCustomer field). Old data would skip all fields! Fix: change guard to `if f.ShowCustomer == false && f.Role == "" && f.Key != "" { continue }` — NO. Instead: `ShowCustomer` defaults false but means "not set". Use pointer OR treat `ShowCustomer=false` as "unset/default=show" for zero-value migration compat.
  
  **Migration-safe approach**: The guard should read: skip if explicitly marked as not for customer. Since `ShowCustomer bool` defaults `false` (JSON `{}` or absent), old data would have `ShowCustomer: false` which means "hide". This BREAKS old data.
  
  **Fix**: Change the semantics. Use `HideFromCustomer bool` instead — zero-value is `false` = show (backward compatible). Name it `hide_from_customer` in JSON.
  
  Then the guard becomes: `if f.HideFromCustomer { continue }`.
  
  **Update Task 1**: Change `ShowCustomer bool` → `HideFromCustomer bool \`json:"hide_from_customer,omitempty"\`` throughout. Set to `true` for `()` fields. All existing data has `HideFromCustomer=false` (zero value = show = correct default).
- **VALIDATE**: `go test ./internal/queries/... -count=1`

### Task 3: Update admin i18n — move schedule/slot keys from pages to products
- **ACTION**: In en.json and ko.json: add all 18 schedule/slot keys under `products` section (remove `scheduleMode`); delete them from `pages` section.
- **IMPLEMENT**:
  Keys to move (from `pages` to `products`): scheduleConfig, scheduleEnable, scheduleType, scheduleRequired, scheduleAddField, scheduleFieldKey, scheduleFieldLabel, scheduleFieldType, scheduleFieldRequired, slots, slotStartTime, slotEndTime, slotCapacity, slotAdd, slotAdded, slotDeleted, slotFailedToAdd, slotFailedToDelete.
  Key to DROP: scheduleMode (no longer in UI).
  en.json values stay the same. ko.json values stay the same.
  Also add key: `scheduleFieldShowCustomer: "Show to customer"` / `"고객에게 표시"` and `scheduleFieldRole: "Role"` / `"역할"`.
- **MIRROR**: I18N_KEY_LOCATION
- **GOTCHA**: Use Python `json.load/dump` to edit JSON without corrupting structure. `ensure_ascii=False` for Korean. `indent=2`. Check other locale files don't need updating (they fall back to English).
- **VALIDATE**: `bun run check` in web/admin — no `products.*` missing key warnings.

### Task 4: Update admin TypeScript types
- **ACTION**: In `web/admin/src/lib/types/models.ts`, update `ScheduleFieldDef` interface.
- **IMPLEMENT**:
  ```typescript
  export interface ScheduleFieldDef {
    key: string
    label: string
    type: string  // 'text' | 'datetime' | 'duration' | 'number'
    required: boolean
    hide_from_customer?: boolean
    role?: '' | 'product' | 'category'
  }
  ```
- **GOTCHA**: `mode` field on `ScheduleConfig` stays in the TypeScript type (backend uses it); only removed from admin UI form.
- **VALIDATE**: `bun run check` in web/admin

### Task 5: Rewrite ScheduleConfig.svelte
- **ACTION**: Fix all `t()` calls from `products.*` (which now works after Task 3), simplify type labels (remove Korean), remove mode `<FormSelect>`, add preset-on-type-change, add `hide_from_customer` and `role` inputs per field.
- **IMPLEMENT**:
  ```svelte
  <script lang="ts">
    // ...
    const SCHEDULE_TYPE_OPTIONS: Record<string, string> = {
      KRP_COURIER: 'Courier',
      KRP_DEVELOP: 'Developer',
      KRP_FOOD: 'Restaurant',
      KRP_FREIGHT: 'Freight',
      KRP_LODGING: 'Lodging',
      KRP_MOVING: 'Moving',
      KRP_TAXI: 'Taxi',
    }

    // Mirror of Go DefaultScheduleFields — same structure
    const FIELD_PRESETS: Record<string, ScheduleFieldDef[]> = {
      KRP_COURIER: [
        { key: 'transport_type', label: '배송종류/운송차종류', type: 'text', required: true, role: 'product' },
        { key: 'origin', label: '출발지', type: 'text', required: true },
        { key: 'destination', label: '도착지', type: 'text', required: true },
        { key: 'prep_time', label: '준비시간', type: 'duration', required: false, hide_from_customer: true },
        { key: 'depart_time', label: '출발시간', type: 'datetime', required: true },
        { key: 'duration', label: '소요시간', type: 'duration', required: true },
      ],
      KRP_DEVELOP: [ ... ],
      KRP_FOOD: [ ... ],
      KRP_FREIGHT: [ ... ],
      KRP_LODGING: [ ... ],
      KRP_MOVING: [ ... ],
      KRP_TAXI: [ ... ],
    }

    function handleTypeChange(newType: string) {
      cfg.krp_type = newType
      if (FIELD_PRESETS[newType]) {
        cfg.fields = FIELD_PRESETS[newType].map(f => ({ ...f }))  // deep copy
      }
    }
  </script>
  ```
  Remove `<FormSelect>` for `schedule_mode`. Keep `bind:value={cfg.krp_type}` but change to call `handleTypeChange` via `onchange` event.
  In field editor: add `<input type="checkbox" bind:checked={field.hide_from_customer} />` and a role select (text, product, category).
  
  **GOTCHA**: `FormSelect` supports both `bind:value` and `onchange?: (event: Event) => void` (source: `web/admin/src/lib/components/form/Select.svelte:15`). Svelte applies `bind:value` before `onchange` fires, so by the time the handler runs `cfg.krp_type` already holds the new value:
  ```svelte
  <FormSelect ... bind:value={cfg.krp_type} onchange={() => handleTypeChange(cfg.krp_type)} ico="cube" />
  ```
  
- **MIRROR**: SVELTE_EFFECT_PRESET
- **VALIDATE**: `bun run check` in web/admin — 0 errors.

### Task 6: Fix ProductSlots.svelte t() calls
- **ACTION**: The `products.*` calls now have correct keys — no code changes needed after Task 3 fixes the i18n. Verify no raw key strings show.
- **VALIDATE**: Visual check or `bun run check` — no type errors.

### Task 7: Update site TypeScript types
- **ACTION**: In `web/site/src/lib/types/models.ts`, mirror Task 4 changes.
- **IMPLEMENT**: Same `ScheduleFieldDef` interface update as Task 4.
- **VALIDATE**: `bun run check` in web/site

### Task 8: Update site ScheduleForm.svelte
- **ACTION**: Skip `hide_from_customer=true` fields; show `role='product'` as readonly; show `role='category'` as text input (placeholder: "상품 선택 — category picker TBD").
- **IMPLEMENT**:
  ```svelte
  {#each config.fields.filter(f => !f.hide_from_customer) as field (field.key)}
    <div class="mb-3">
      <label ...>{field.label}{#if field.required}*{/if}</label>
      {#if field.role === 'product'}
        <input ... readonly class="... bg-gray-100" value={String(data[field.key] ?? '')} />
      {:else if field.role === 'category'}
        <input ... type="text" placeholder="선택..." ... />
      {:else if field.type === 'datetime'}
        ...
      {/if}
    </div>
  {/each}
  ```
- **GOTCHA**: `config.fields` could be undefined on old data without fields. Guard: `(config.fields ?? []).filter(...)`.
- **VALIDATE**: `bun run check` in web/site — 0 errors.

---

## Validation Commands

```bash
# Go build + tests
go build ./...
go test ./internal/... -count=1

# Admin type check
cd web/admin && bun run check

# Site type check
cd web/site && bun run check
```

---

## Acceptance Criteria
- [ ] Admin product edit page shows translated strings (not `products.*`)
- [ ] KRP type labels show English only (no Korean suffix)
- [ ] Mode selector absent from schedule config UI
- [ ] Selecting KRP type presets the fields array
- [ ] Fields have hide_from_customer and role inputs in admin
- [ ] Site form skips hide_from_customer=true fields
- [ ] go build + tests pass
- [ ] 0 TS errors in both frontends

## Risks
| Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|
| `ShowCustomer=false` default breaks old data | High | High | Use `HideFromCustomer` (inverted boolean, zero = show) |
| FormSelect doesn't support onchange callback | Medium | Medium | Replace with native `<select>` for type picker |
| Other locale files missing new products.* keys | Low | Low | i18n falls back to English automatically |

## Notes
- `mode` field stays in `ScheduleConfig` data model and backend logic (slot routing); only removed from admin form
- KRPFood uses 식사예약 as default preset; admin can manually edit fields for 포장예약
- `role=category` renders as text input; full category picker is a future phase
- `KRPPublishing` removed from SCHEDULE_TYPE_OPTIONS but kept in constants and DefaultScheduleFields (empty) for backward compat
