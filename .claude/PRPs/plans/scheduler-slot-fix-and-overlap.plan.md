# Plan: Scheduler Slot Fix and Overlap Detection

## Summary
Three problems in the product scheduler: (1) admin UI lost the slot-mode toggle after mode selector removal, making slot management inaccessible for new products; (2) site product page shows "예약 가능한 슬롯 없음" with no loading state when mode='slot' slots haven't been created; (3) no overlap detection at slot creation time and no capacity oversubscription check at cart validation.

## User Story
As an admin, I want to create slot-based schedulable products and have the system prevent double-booking; as a customer I want clear slot availability feedback.

## Problem → Solution
Admin UI lost mode toggle → re-add "slot mode" checkbox to ScheduleConfig.
Site shows "no slots" immediately on mount → add loading state.
No overlap detection → add `SlotOverlapExists` check on AddSlot (rejects any new slot whose time window intersects an existing slot for same product).
No capacity oversubscription check → add per-slot booking count query using portable JSON extraction, enforce at cart validation.

## Metadata
- **Complexity**: Medium
- **Source PRD**: N/A
- **PRD Phase**: N/A
- **Estimated Files**: 10

---

## UX Design

### Before (admin)
```
[✓] Enable schedule
  Type: [Courier ▼]        [✓] Required
  [field rows...]
  (no way to switch to slot mode → ProductSlots never shown)
```

### After (admin)
```
[✓] Enable schedule
  Type: [Courier ▼]        [✓] Required   [✓] 슬롯 모드
  {if slot mode}
    -- ProductSlots management appears --
  {else}
    [field rows...]
```

### Before (site, slot mode, no slots)
```
[Booking Form]
Immediately: "예약 가능한 슬롯 없음"
```

### After (site)
```
[Booking Form]
During fetch: "슬롯 불러오는 중..." (spinner text)
After fetch, no slots: "현재 예약 가능한 슬롯이 없습니다."
After fetch, slots exist: slot dropdown
```

### Interaction Changes
| Touchpoint | Before | After | Notes |
|---|---|---|---|
| Admin schedule config | No mode toggle | "슬롯 모드" checkbox | Toggles mode='slot'\|'product' |
| Admin ProductSlots | Only if mode was already 'slot' | Shown when checkbox checked | |
| Site slot picker | No loading state | Shows loading → result | |
| AddSlot handler | No overlap check | 400 on time overlap | any existing slot for same product with overlapping window |
| Cart validate slot | Only checks existence | Also checks capacity | counts active bookings |

---

## Mandatory Reading

| Priority | File | Lines | Why |
|---|---|---|---|
| P0 | `web/admin/src/lib/components/product/ScheduleConfig.svelte` | all | Full current state |
| P0 | `web/admin/src/routes/products/ProductForm.svelte` | 340-360 | ProductSlots condition |
| P0 | `web/site/src/lib/components/ScheduleForm.svelte` | all | Loading state to add |
| P0 | `internal/queries/product_slots.go` | all | AddSlot + new methods |
| P0 | `internal/queries/cart_validate.go` | 125-170 | validateScheduleData |
| P1 | `internal/database/dialect.go` | 27-58 | Dialect interface to extend |
| P1 | `internal/database/dialect_sqlite.go` | all | Implementation pattern |
| P1 | `internal/database/dialect_postgres.go` | all | Implementation pattern |
| P2 | `web/site/src/lib/i18n/locales/en.json` | — | For new i18n keys |
| P2 | `web/site/src/lib/i18n/locales/ko.json` | — | For new i18n keys |
| P2 | `web/admin/src/lib/i18n/locales/en.json` | — | slotMode key |
| P2 | `web/admin/src/lib/i18n/locales/ko.json` | — | slotMode key |

## External Documentation
N/A — feature uses established internal patterns.

---

## Patterns to Mirror

### DIALECT_METHOD
// SOURCE: internal/database/dialect.go:41-55
```go
// JSONObject renders a JSON object from "key, value, key, value" pairs.
JSONObject(pairs string) string
// JSONAgg renders an aggregate collecting rows into a JSON array.
JSONAgg(inner string) string
```
// SOURCE: internal/database/dialect_sqlite.go
```go
func (sqliteDialect) JSONObject(pairs string) string { return "json_object(" + pairs + ")" }
func (sqliteDialect) JSONAgg(inner string) string    { return "json_group_array(" + inner + ")" }
```

### SLOT_QUERY
// SOURCE: internal/queries/product_slots.go:97-107
```go
func (q *ProductQueries) SlotExists(ctx context.Context, productID, slotID string) (bool, error) {
	var count int
	err := q.DB.QueryRowContext(ctx,
		`SELECT COUNT(1) FROM product_slot WHERE id = ? AND product_id = ?`,
		slotID, productID,
	).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("slot exists: %w", err)
	}
	return count > 0, nil
}
```

### CART_VALIDATE_ERROR
// SOURCE: internal/queries/cart_validate.go:140-149
```go
return &models.CartValidationError{
    ItemIndex: index,
    ProductID: requested.ProductID,
    VariantID: requested.VariantID,
    ErrorType: "slot_id_required",
}, nil
```

### SVELTE_EFFECT_ASYNC
// SOURCE: web/site/src/lib/components/ScheduleForm.svelte:21-29
```svelte
$effect(() => {
  if (config.mode === 'slot' && productSlug) {
    apiGet<{ slots: ProductSlot[] }>(`/api/products/${productSlug}/slots`).then((res) => {
      if (res.success && res.result?.slots) {
        availableSlots = res.result.slots
      }
    })
  }
})
```

### ADMIN_CHECKBOX_PATTERN
// SOURCE: web/admin/src/lib/components/product/ScheduleConfig.svelte:111-115
```svelte
<label class="flex items-center gap-2 text-sm mb-2 cursor-pointer">
  <input type="checkbox" bind:checked={cfg.required} />
  {t('products.scheduleRequired')}
</label>
```

### TEST_SLOT
// SOURCE: internal/queries/product_slots_test.go:24-42
```go
func TestAddSlot(t *testing.T) {
	db, ctx := bootstrap(t)
	p, err := db.AddProduct(ctx, validProductInput())
	require.NoError(t, err)
	slot := &models.ProductSlot{ ... }
	created, err := db.AddSlot(ctx, slot)
	require.NoError(t, err)
	assert.NotEmpty(t, created.ID)
}
```

---

## Files to Change

| File | Action | Justification |
|---|---|---|
| `internal/database/dialect.go` | UPDATE | Add JSONArrayElements + JSONItemAttr to interface |
| `internal/database/dialect_sqlite.go` | UPDATE | Implement new methods |
| `internal/database/dialect_postgres.go` | UPDATE | Implement new methods |
| `internal/queries/product_slots.go` | UPDATE | Add SlotDuplicateExists + SlotBookingCount |
| `internal/handlers/private/product_slot.go` | UPDATE | Call SlotDuplicateExists before AddSlot |
| `internal/queries/cart_validate.go` | UPDATE | Check slot capacity in validateScheduleData |
| `web/admin/src/lib/components/product/ScheduleConfig.svelte` | UPDATE | Add slot mode checkbox |
| `web/admin/src/routes/products/ProductForm.svelte` | UPDATE | ProductSlots visibility uses cfg mode |
| `web/site/src/lib/components/ScheduleForm.svelte` | UPDATE | Add loading state for slot fetch |
| `web/admin/src/lib/i18n/locales/en.json` | UPDATE | Add slotMode key |
| `web/admin/src/lib/i18n/locales/ko.json` | UPDATE | Add slotMode key |
| `web/site/src/lib/i18n/locales/en.json` | UPDATE | Add slotLoading key |
| `web/site/src/lib/i18n/locales/ko.json` | UPDATE | Add slotLoading key |

## NOT Building
- `role: 'start'` / `role: 'end'` and `order_schedule` table (separate plan — overlap detection for field-mode products, not slot-mode)
- Booking cancellation / slot release logic
- Admin slot capacity editing after creation
- Customer-facing slot booking confirmation email

---

## Step-by-Step Tasks

### Task 1: Dialect — JSONArrayElements + JSONItemAttr

- **ACTION**: Add two methods to `Dialect` interface in `internal/database/dialect.go`:
  - `JSONArrayElements(col string) string` — FROM fragment for iterating a JSON array column
  - `JSONItemAttr(alias, path string) string` — extracts a string attribute (possibly nested) from the iterator alias
- **IMPLEMENT**:
  ```go
  // In dialect.go interface (after JSONArrayAttrFilter):
  // JSONArrayElements returns a FROM clause fragment for iterating over a JSON array column.
  JSONArrayElements(col string) string
  // JSONItemAttr extracts a string attribute from an iterator element.
  // path supports one level of nesting with "parent.child" syntax.
  JSONItemAttr(alias, path string) string
  ```
  SQLite (`dialect_sqlite.go`):
  ```go
  func (sqliteDialect) JSONArrayElements(col string) string {
      return "json_each(" + col + ")"
  }
  func (sqliteDialect) JSONItemAttr(alias, path string) string {
      return "json_extract(" + alias + ".value, '$." + path + "')"
  }
  ```
  PostgreSQL (`dialect_postgres.go`):
  ```go
  func (postgresDialect) JSONArrayElements(col string) string {
      return "jsonb_array_elements(" + col + "::jsonb)"
  }
  func (postgresDialect) JSONItemAttr(alias, path string) string {
      // "schedule_data.slot_id" → (alias -> 'schedule_data' ->> 'slot_id')
      // "id" → (alias ->> 'id')
      parts := strings.SplitN(path, ".", 2)
      if len(parts) == 1 {
          return "(" + alias + " ->> '" + parts[0] + "')"
      }
      return "(" + alias + " -> '" + parts[0] + "' ->> '" + parts[1] + "')"
  }
  ```
  Add `"strings"` import to `dialect_postgres.go`.

- **MIRROR**: DIALECT_METHOD pattern
- **IMPORTS**: `"strings"` in dialect_postgres.go only
- **GOTCHA**: PostgreSQL's `jsonb_array_elements` requires `::jsonb` cast since the column is TEXT. SQLite's `json_each` works directly on TEXT.
- **VALIDATE**: `go build ./internal/database/...` — no errors; both structs still implement Dialect interface.

---

### Task 2: Query — SlotOverlapExists

- **ACTION**: Add `SlotOverlapExists(ctx, productID, startTime, endTime string) (bool, error)` to `ProductQueries` in `internal/queries/product_slots.go`.
- **IMPLEMENT**:
  ```go
  // SlotOverlapExists returns true if any existing slot for the product overlaps the given time window.
  // Overlap condition: existing.start_time < newEnd AND existing.end_time > newStart.
  // ISO 8601 strings ("2027-11-15T09:30") sort correctly as strings, so string comparison is valid.
  func (q *ProductQueries) SlotOverlapExists(ctx context.Context, productID, startTime, endTime string) (bool, error) {
      var count int
      err := q.DB.QueryRowContext(ctx,
          `SELECT COUNT(1) FROM product_slot WHERE product_id = ? AND start_time < ? AND end_time > ?`,
          productID, endTime, startTime,
      ).Scan(&count)
      if err != nil {
          return false, fmt.Errorf("slot overlap check: %w", err)
      }
      return count > 0, nil
  }
  ```
- **MIRROR**: SLOT_QUERY pattern
- **IMPORTS**: already in file (`context`, `fmt`)
- **GOTCHA**: 
  - ISO 8601 strings sort lexicographically = chronologically only when timezone and format are consistent. All slot times are stored as "2006-01-02T15:04" (no TZ, local time), so comparison is safe.
  - Exact duplicates (same start AND end) satisfy `start < newEnd AND end > newStart` and are caught as a special case.
  - Slots for different products never conflict — query filters by `product_id`.
  - Point-in-time slots (KRP_COURIER/KRP_TAXI where start=end) need endTime > startTime for the overlap to fire; store end as start+1min or treat equal start/end as non-overlapping depending on UX.
- **VALIDATE**: `go build ./internal/queries/...`

---

### Task 3: Query — SlotBookingCount

- **ACTION**: Add `SlotBookingCount(ctx, productID, slotID string) (int, error)` to `ProductQueries` using the new dialect methods.
- **IMPLEMENT**:
  ```go
  // SlotBookingCount returns the number of active carts (not canceled/failed) that have
  // booked the given slot_id for the given product.
  func (q *ProductQueries) SlotBookingCount(ctx context.Context, productID, slotID string) (int, error) {
      d := q.DB.Dialect()
      query := fmt.Sprintf(`
          SELECT COUNT(DISTINCT c.id)
          FROM cart AS c, %s AS item
          WHERE %s = ?
            AND %s = ?
            AND c.payment_status NOT IN ('canceled', 'failed')
      `,
          d.JSONArrayElements("c.cart"),
          d.JSONItemAttr("item", "id"),
          d.JSONItemAttr("item", "schedule_data.slot_id"),
      )
      var count int
      err := q.DB.QueryRowContext(ctx, query, productID, slotID).Scan(&count)
      if err != nil {
          return 0, fmt.Errorf("slot booking count: %w", err)
      }
      return count, nil
  }
  ```
- **MIRROR**: SLOT_QUERY pattern + DIALECT_METHOD
- **IMPORTS**: already in file
- **GOTCHA**: 
  - `c.cart` is the column name `cart` in table `cart`, aliased as `c`. Use `c.cart` to avoid ambiguity.
  - PostgreSQL: `jsonb_array_elements(c.cart::jsonb)` — the `c.cart` TEXT column is cast to jsonb.
  - Counts DISTINCT cart IDs: a cart with multiple items for same slot only counts once.
  - `payment_status NOT IN ('canceled', 'failed')` includes NEW, UNPAID, PROCESSED, PAID, TEST.
- **VALIDATE**: `go build ./internal/queries/...`; `go test ./internal/queries/ -run TestSlotBookingCount`

---

### Task 4: Handler — Overlap Check in AddProductSlot

- **ACTION**: In `internal/handlers/private/product_slot.go`, `AddProductSlot`:
  1. After time validation (`tStart.Before(tEnd)`), call `SlotOverlapExists`; return 400 if true.
  2. Capacity check at booking time is in cart_validate, not here.
- **IMPLEMENT**:
  ```go
  // After tStart.Before(tEnd) check:
  overlap, err := db.SlotOverlapExists(c.Context(), productID, slot.StartTime, slot.EndTime)
  if err != nil {
      log.ErrorStack(err)
      return webutil.StatusInternalServerError(c)
  }
  if overlap {
      return webutil.StatusBadRequest(c, "slot overlaps with an existing slot")
  }
  ```
- **MIRROR**: ERROR_HANDLING in handlers (existing in product_slot.go)
- **IMPORTS**: already imported (`logging`, `webutil`)
- **GOTCHA**: `db` is `*queries.Base` from `queries.DB()`. `ProductQueries` methods are promoted. Use `db.SlotOverlapExists(...)`.
- **VALIDATE**: `go test ./internal/queries/ -run TestAddSlot_OverlapPrevented`

---

### Task 5: Cart Validate — Capacity Check

- **ACTION**: In `internal/queries/cart_validate.go`, `validateScheduleData`, after `SlotExists` succeeds, check capacity.
- **IMPLEMENT** (after the `!exists` check, before `return nil, nil`):
  ```go
  // Capacity check: count active bookings for this slot
  slot, err := db.SlotByID(ctx, requested.ProductID, slotID)
  if err != nil {
      return nil, fmt.Errorf("slot capacity check: %w", err)
  }
  booked, err := db.SlotBookingCount(ctx, requested.ProductID, slotID)
  if err != nil {
      return nil, fmt.Errorf("slot booking count: %w", err)
  }
  if booked >= slot.Capacity {
      return &models.CartValidationError{
          ItemIndex: index,
          ProductID: requested.ProductID,
          VariantID: requested.VariantID,
          ErrorType: "slot_full",
      }, nil
  }
  ```
- **ALSO ADD** `SlotByID(ctx, productID, slotID string) (*models.ProductSlot, error)` to `product_slots.go`:
  ```go
  func (q *ProductQueries) SlotByID(ctx context.Context, productID, slotID string) (*models.ProductSlot, error) {
      query := fmt.Sprintf(`
          SELECT id, product_id, start_time, end_time, capacity, %s
          FROM product_slot WHERE id = ? AND product_id = ?
      `, q.DB.Dialect().Epoch("created"))
      var s models.ProductSlot
      var startTime, endTime sql.NullString
      var created sql.NullInt64
      err := q.DB.QueryRowContext(ctx, query, slotID, productID).
          Scan(&s.ID, &s.ProductID, &startTime, &endTime, &s.Capacity, &created)
      if err != nil {
          if errors.Is(err, sql.ErrNoRows) {
              return nil, errors.ErrNotFound
          }
          return nil, fmt.Errorf("slot by id: %w", err)
      }
      s.StartTime = startTime.String
      s.EndTime = endTime.String
      s.Created = created.Int64
      return &s, nil
  }
  ```
- **MIRROR**: SLOT_QUERY pattern
- **IMPORTS**: `"database/sql"` already in product_slots.go; `"github.com/dure-one/dure-mycart/pkg/errors"` already in product_slots.go
- **GOTCHA**: `SlotExists` already confirmed the slot exists. `SlotByID` will not return ErrNotFound in practice, but handle it defensively. Capacity=1 is the default minimum.
- **VALIDATE**: `go test ./internal/queries/ -run TestValidateCartItems_SlotFull`

---

### Task 6: Admin ScheduleConfig.svelte — Slot Mode Checkbox

- **ACTION**: In `web/admin/src/lib/components/product/ScheduleConfig.svelte`, add a "슬롯 모드" checkbox that toggles `cfg.mode` between `'slot'` and `'product'`.
- **IMPLEMENT**:
  - Add `useSlots` state derived from `cfg.mode`:
    ```svelte
    let useSlots = $state(cfg.mode === 'slot')
    ```
  - Add toggle function:
    ```svelte
    function toggleSlotMode() {
      useSlots = !useSlots
      cfg.mode = useSlots ? 'slot' : 'product'
    }
    ```
  - Add checkbox AFTER the `scheduleRequired` checkbox in the flex row:
    ```svelte
    <label class="flex items-center gap-2 text-sm mb-2 cursor-pointer">
      <input type="checkbox" checked={useSlots} onchange={toggleSlotMode} />
      {t('products.scheduleSlotMode')}
    </label>
    ```
  - Update `$effect` tracker to include `cfg.mode`:
    ```svelte
    const _track = cfg.krp_type + cfg.mode + String(cfg.required) + JSON.stringify(cfg.fields)
    ```
  - Remove field editor when in slot mode (fields not needed for slot-based scheduling):
    ```svelte
    {#if !useSlots}
      {#each cfg.fields as field, i (field)}
        ...
      {/each}
      <div class="flex justify-end">
        <button ... onclick={addField}>{t('products.scheduleAddField')}</button>
      </div>
    {/if}
    ```
- **MIRROR**: ADMIN_CHECKBOX_PATTERN
- **IMPORTS**: none new
- **GOTCHA**: `useSlots` must be kept in sync with `cfg.mode`. Initialize from existing `cfg.mode` value so edit mode for existing slot-mode products works. The `$effect` tracker must include `cfg.mode` or it won't emit when mode changes.
- **VALIDATE**: `bun run check` in `web/admin` — 0 errors

---

### Task 7: Admin ProductForm.svelte — ProductSlots Always Respects Mode

- **ACTION**: The `ProductSlots` visibility condition in `ProductForm.svelte` already uses `formData.schedule_config?.mode === 'slot'`. With the ScheduleConfig now emitting correct mode on toggle, this should work without changes. Verify the condition is correct:
  ```svelte
  {#if mode === 'edit' && product && formData.schedule_config?.mode === 'slot'}
    <ProductSlots productId={product.id} />
  {/if}
  ```
- **IMPLEMENT**: No code change needed — just verify the existing condition.
- **VALIDATE**: `bun run check` in `web/admin` — 0 errors

---

### Task 8: i18n — New Keys

- **ACTION**: Add `scheduleSlotMode` to admin locales and `slotLoading` to site locales.
- **IMPLEMENT**:
  `web/admin/src/lib/i18n/locales/en.json` — add under `products.*`:
  ```json
  "scheduleSlotMode": "Use slot mode"
  ```
  `web/admin/src/lib/i18n/locales/ko.json`:
  ```json
  "scheduleSlotMode": "슬롯 모드 사용"
  ```
  `web/site/src/lib/i18n/locales/en.json` — add under `product.*`:
  ```json
  "slotLoading": "Loading available slots..."
  ```
  `web/site/src/lib/i18n/locales/ko.json`:
  ```json
  "slotLoading": "예약 가능한 슬롯을 불러오는 중..."
  ```
- **GOTCHA**: Admin uses `products.*` namespace. Site uses `product.*` namespace. Don't mix.
- **VALIDATE**: `bun run check` in both frontends — 0 errors; i18n keys resolve at runtime.

---

### Task 9: Site ScheduleForm.svelte — Loading State

- **ACTION**: Add `slotsLoading` state; show loading text during async fetch; update i18n text.
- **IMPLEMENT**:
  ```svelte
  let slotsLoading = $state(false)

  // Update the $effect for slot fetch:
  $effect(() => {
    if (config.mode === 'slot' && productSlug) {
      slotsLoading = true
      apiGet<{ slots: ProductSlot[] }>(`/api/products/${productSlug}/slots`).then((res) => {
        if (res.success && res.result?.slots) {
          availableSlots = res.result.slots
        }
        slotsLoading = false
      })
    }
  })
  ```
  Update template:
  ```svelte
  {#if config.mode === 'slot'}
    {#if slotsLoading}
      <p class="text-sm text-gray-500">{t('product.slotLoading')}</p>
    {:else if availableSlots.length === 0}
      <p class="text-sm text-gray-500">{t('product.slotNoAvailable')}</p>
    {:else}
      ... slot select ...
    {/if}
  ```
- **MIRROR**: SVELTE_EFFECT_ASYNC pattern
- **IMPORTS**: none new
- **GOTCHA**: `slotsLoading` must be set false on both success and failure paths. Use `.then(...).catch(() => { slotsLoading = false })` or `finally`.
- **VALIDATE**: `bun run check` in `web/site` — 0 errors

---

## Testing Strategy

### Unit Tests

| Test | File | Input | Expected |
|---|---|---|---|
| `TestSlotOverlapExists_NoOverlap` | `product_slots_test.go` | Slots on different days | returns false |
| `TestSlotOverlapExists_ExactDuplicate` | `product_slots_test.go` | Same start+end+product | returns true |
| `TestSlotOverlapExists_PartialOverlap` | `product_slots_test.go` | Slot B starts inside slot A's window | returns true |
| `TestSlotOverlapExists_Adjacent` | `product_slots_test.go` | Slot B starts exactly when slot A ends | returns false (not `>`, strict) |
| `TestAddSlot_OverlapPrevented` | `product_slots_test.go` | Add two overlapping slots → second returns error | error |
| `TestSlotByID` | `product_slots_test.go` | Valid slot | returns slot with correct fields |
| `TestSlotBookingCount_Zero` | `product_slots_test.go` | Slot with no bookings | 0 |
| `TestSlotBookingCount_Active` | `product_slots_test.go` | Requires inserting a cart row with JSON | non-zero count |
| `TestValidateCartItems_SlotFull` | `cart_test.go` | Slot at capacity, another booking | ErrorType=slot_full |
| `TestDialect_JSONArrayElements` | `internal/database/dialect_test.go` or inline | SQLite + Postgres impls | returns correct SQL fragment |

### Edge Cases Checklist
- [ ] Adjacent slots (B.start == A.end) → NOT rejected (allowed by strict `>`)
- [ ] Partial overlap (B starts inside A) → rejected
- [ ] Different product, same time window → allowed (product_id filter)
- [ ] Empty slotID → SlotBookingCount returns 0 (no cross-slot match)
- [ ] Slot capacity=1, 1 active booking → slot_full
- [ ] Slot capacity=2, 1 active booking → not full
- [ ] Canceled/failed carts do not count toward booking capacity
- [ ] New product with mode='slot', no slots → site shows loading then "no available slots"
- [ ] Existing product with mode='product' → slot mode checkbox unchecked on admin open

---

## Validation Commands

### Static Analysis
```bash
go build ./...
go vet ./...
```
EXPECT: Zero errors

### Unit Tests
```bash
go test ./internal/queries/ -run 'TestSlot' -v
go test ./internal/queries/ -run 'TestValidateCartItems_SlotFull' -v
```
EXPECT: All pass

### Full Test Suite
```bash
go test ./... -count=1
```
EXPECT: No regressions (all prior tests still pass)

### Frontend TS Check
```bash
cd web/admin && bun run check
cd web/site && bun run check
```
EXPECT: 0 errors each

---

## Acceptance Criteria
- [ ] Admin can toggle slot mode from ScheduleConfig.svelte checkbox
- [ ] ProductSlots management appears when slot mode is checked
- [ ] Site shows "loading" then correct state (slots or no-slots message)
- [ ] AddSlot returns 400 on exact duplicate slot creation
- [ ] Cart validation returns `slot_full` when slot capacity is exhausted
- [ ] All prior tests pass (1655+)
- [ ] 0 TS errors in admin and site

## Completion Checklist
- [ ] Dialect methods added and both dialects compile
- [ ] `SlotDuplicateExists`, `SlotByID`, `SlotBookingCount` added to product_slots.go
- [ ] Handler updated with duplicate check
- [ ] Cart validate checks capacity
- [ ] Admin checkbox toggles mode and shows/hides field editor
- [ ] Site loading state added
- [ ] i18n keys added to all 4 locale files
- [ ] Tests written and green

## Risks
| Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|
| PostgreSQL JSON cast failure | Medium | SlotBookingCount broken | Use `::jsonb` cast in JSONArrayElements |
| useSlots desync from cfg.mode | Low | Admin saves wrong mode | Initialize useSlots from cfg.mode on mount; $effect tracks cfg.mode |
| ISO 8601 comparison breaks on mixed formats | Low | Overlap check misses conflict | All stored times use "2006-01-02T15:04" — validate format on input, reject others |
| SlotBookingCount counts items in same cart twice | Low | Overcounts capacity | COUNT(DISTINCT c.id) counts carts not items |

## Notes
- `SlotBookingCount` counts DISTINCT cart IDs, not line items. A cart ordering 2 of the same slot still counts as 1 booking (the slot_id is on the item, not per-quantity). If quantity > 1 should count multiple capacity units, adjust to `SUM(item.quantity)` with `JSONItemAttr("item", "quantity")` — deferred.
- Slot-mode overlap detection (`SlotOverlapExists`) uses ISO 8601 string comparison: valid because all times are stored as "2006-01-02T15:04" (no TZ). Adjacent slots (B.start == A.end) are allowed — the condition is strict `>` not `>=`.
- The `role: 'start'` / `role: 'end'` architectural path is out of scope — it handles overlap for field-mode products, not slot-mode. Slot-mode overlap is fully covered by `SlotOverlapExists`.
- KRP_PUBLISHING has empty DefaultScheduleFields intentionally; it stays in constants but not in the admin type selector.
