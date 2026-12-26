# Plan: Product Slot — Phase 2 (Slot Table, Management API, Availability Check)

## Summary
Add a `product_slot` table so admin can define bookable time windows per product.
Expose CRUD API (private) and an availability query (public). Cart validation checks
that the selected slot exists when `schedule_config.mode == "slot"`.
Admin product form gains a slot manager panel; customer ScheduleForm shows a slot
picker instead of free-form fields when mode=slot.

## User Story
As a shop admin, I want to define bookable time slots for a schedulable product,
so customers can reserve a specific window at checkout.

## Problem → Solution
Slots are undefined → `product_slot` table + CRUD + availability check in cart validation.

## Metadata
- **Complexity**: Large
- **Source PRD**: N/A
- **PRD Phase**: Phase 2 (from product-scheduler-type-report.md)
- **Estimated Files**: 12

---

## UX Design

### Admin — Before
Slot products have no time windows; ScheduleConfig shows enable/fields but no slot list.

### Admin — After
When `mode=slot`, a "Slots" section appears below ScheduleConfig in edit mode.
Admin adds (start_time, end_time, capacity) or deletes slots from the list.

### Customer — Before
ScheduleForm always renders free-form field inputs.

### Customer — After
When `mode=slot`, ScheduleForm fetches available slots from the API and renders
a `<select>` of `"start – end (N left)"` options. The chosen slot_id goes into
`schedule_data.slot_id`.

### Interaction Changes
| Touchpoint | Before | After | Notes |
|---|---|---|---|
| Admin product form | No slot list | Slots panel (edit, mode=slot) | Below ScheduleConfig |
| Customer product page | Free-form schedule fields | Slot picker dropdown | mode=slot only |
| Cart validation | Required field check only | + slot existence check | mode=slot only |

---

## Mandatory Reading

| Priority | File | Lines | Why |
|---|---|---|---|
| P0 | `internal/queries/products.go` | 1–20 | `ProductQueries` struct, `//go:build !sqlc` tag |
| P0 | `internal/queries/queries.go` | 1–60 | `Base` struct, how to register a new query group |
| P0 | `internal/queries/cart_validate.go` | 1–145 | `ValidateCartItems`, `validateCartItem`, `validateScheduleData` |
| P0 | `internal/models/schedule.go` | all | Existing `ScheduleConfig`, constants |
| P0 | `migrations/20270102000000_product_schedule_config.sql` | all | Migration file format |
| P1 | `internal/queries/responder_contacts.go` | 1–80 | New query file pattern: DB access, Scan, error wrapping |
| P1 | `internal/handlers/private/product.go` | 1–80 | Private handler pattern: logging, binding, error codes |
| P1 | `internal/routes/api_private_routes.go` | 83–110 | Route group pattern under `/api/_/products` |
| P1 | `internal/handlers/public/product.go` | 1–50 | Public handler pattern |
| P1 | `web/admin/src/routes/products/ProductImages.svelte` | all | Sub-resource panel component pattern |
| P2 | `migrations/20261001000000_responder_tables.sql` | 1–60 | Multi-table migration with FK and indexes |
| P2 | `web/admin/src/lib/components/product/ScheduleConfig.svelte` | all | ScheduleConfig component (slot panel will follow same style) |

---

## Patterns to Mirror

### BUILD_TAG
```go
// SOURCE: internal/queries/products.go:1
//go:build !sqlc

package queries
```
Every hand-written query file for products uses `//go:build !sqlc`.

### QUERY_STRUCT
```go
// SOURCE: internal/queries/products.go:13-17
type ProductQueries struct {
    DB *database.Conn
}
```
Add slot methods directly to `ProductQueries` (not a new struct).

### QUERY_METHOD
```go
// SOURCE: internal/queries/responder_contacts.go:16-45
func (r *ResponderQueries) GetOrCreateContact(ctx context.Context, ...) (..., error) {
    query := fmt.Sprintf(`
        SELECT id, ... FROM customer_contact WHERE ... = ?
    `, r.DB.Dialect().Epoch("created"))
    err := r.DB.QueryRowContext(ctx, query, ...).Scan(...)
    if err == sql.ErrNoRows { ... }
    return ...
}
```
Use `q.DB.Dialect().Epoch(col)` for timestamp columns. Use `?` placeholders.
`q.DB.PrepareContext` + `q.DB.QueryContext` for multi-row reads.

### MIGRATION
```sql
-- SOURCE: migrations/20261001000000_responder_tables.sql:1-14
-- +goose Up
-- +goose StatementBegin
CREATE TABLE customer_contact (
    id          TEXT PRIMARY KEY NOT NULL,
    customer_id TEXT NOT NULL,
    type        TEXT NOT NULL CHECK (type IN ('sms', 'xmpp')),
    active      BOOLEAN DEFAULT TRUE NOT NULL,
    created     TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (customer_id) REFERENCES customer(id) ON DELETE CASCADE
);
CREATE INDEX idx_customer_contact_customer_id ON customer_contact(customer_id);
-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_customer_contact_customer_id;
DROP TABLE customer_contact;
-- +goose StatementEnd
```
Text `PRIMARY KEY`, `TIMESTAMP DEFAULT CURRENT_TIMESTAMP`, `FOREIGN KEY ... ON DELETE CASCADE`,
index on FK column. Down reverses Up, indexes dropped before table.

### PRIVATE_HANDLER
```go
// SOURCE: internal/handlers/private/product.go:27-45
func Products(c fiber.Ctx) error {
    db := queries.DB()
    log := logging.New()
    p := webutil.ParsePagination(c)
    products, err := db.ListProducts(c.Context(), ...)
    if err != nil {
        log.ErrorStack(err)
        return webutil.StatusInternalServerError(c)
    }
    return webutil.Response(c, fiber.StatusOK, "Products", products)
}
```
Always `queries.DB()`, `logging.New()`, check err → `log.ErrorStack` + 500.
`webutil.StatusBadRequest(c)` / `webutil.StatusNotFound(c)` for client errors.

### ROUTE_REGISTRATION
```go
// SOURCE: internal/routes/api_private_routes.go:83-99
product := c.Group("/api/_/products", middleware.JWTProtected())
product.Get("/:product_id<len(15)>/digital", handlers.ProductDigital)
product.Post("/:product_id<len(15)>/digital", handlers.AddProductDigital)
product.Delete("/:product_id<len(15)>/digital/:digital_id<len(15)>", handlers.DeleteProductDigital)
```
Slots follow the same sub-resource pattern under `/:product_id<len(15)>/slots`.

### SVELTE_SUBRESOURCE_COMPONENT
```svelte
<!-- SOURCE: web/admin/src/routes/products/ProductImages.svelte:1-20 -->
<script lang="ts">
  interface Props {
    productId: string
    // ... other props
    onuploaded?: () => void  // callback to parent after mutation
  }
  let { productId, ... }: Props = $props()
  // apiGet / apiPost to /api/_/products/{productId}/images
</script>
```
Sub-resource panel receives `productId`, loads its own data, mutates via API.

### CART_VALIDATION_ERROR
```go
// SOURCE: internal/queries/cart_validate.go:112-141
func validateScheduleData(index int, requested models.CartProduct, cfg *models.ScheduleConfig) *models.CartValidationError {
    if cfg == nil || !cfg.Required { return nil }
    ...
    return &models.CartValidationError{
        ItemIndex: index,
        ProductID: requested.ProductID,
        VariantID: requested.VariantID,
        ErrorType: "schedule_field_required",
    }
}
```
New slot error types: `"slot_id_required"`, `"slot_not_found"`, `"slot_unavailable"`.

### TEST_STRUCTURE
```go
// SOURCE: internal/queries/responder_contacts_test.go:1-25
package queries

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestXxx(t *testing.T) {
    db, ctx := bootstrap(t)
    // ... test logic
}
```
`bootstrap(t)` returns `(*Base, context.Context)`. Use `require.NoError`, `assert.Equal`.

---

## Files to Change

| File | Action | Justification |
|---|---|---|
| `internal/models/schedule.go` | UPDATE | Add `ProductSlot`, `ProductSlots` types |
| `migrations/20270103000000_product_slot.sql` | CREATE | `product_slot` table |
| `internal/queries/product_slots.go` | CREATE | Slot CRUD + availability methods on `ProductQueries` |
| `internal/queries/queries.go` | — | No change needed; slots are on `ProductQueries` already in `Base` |
| `internal/queries/cart_validate.go` | UPDATE | Pass `ctx, db` through; add slot existence check |
| `internal/handlers/private/product_slot.go` | CREATE | `ListSlots`, `AddSlot`, `DeleteSlot` handlers |
| `internal/handlers/public/product_slot.go` | CREATE | `AvailableSlots` public handler |
| `internal/routes/api_private_routes.go` | UPDATE | Register slot sub-routes |
| `internal/routes/api_public_routes.go` | UPDATE | Register public available-slots route |
| `web/admin/src/lib/types/models.ts` | UPDATE | Add `ProductSlot` interface |
| `web/admin/src/lib/components/product/ProductSlots.svelte` | CREATE | Slot manager panel |
| `web/admin/src/routes/products/ProductForm.svelte` | UPDATE | Add ProductSlots panel (edit + mode=slot) |
| `web/admin/src/lib/i18n/locales/en.json` | UPDATE | Slot management keys |
| `web/admin/src/lib/i18n/locales/ko.json` | UPDATE | Slot management keys (Korean) |
| `web/site/src/lib/types/models.ts` | UPDATE | Add `ProductSlot` interface |
| `web/site/src/lib/components/ScheduleForm.svelte` | UPDATE | Slot picker mode when mode=slot |
| `web/site/src/lib/i18n/locales/en.json` | UPDATE | Slot picker keys |
| `web/site/src/lib/i18n/locales/ko.json` | UPDATE | Slot picker keys (Korean) |

## NOT Building
- Automatic slot booking at payment (Phase 3: decrement capacity on payment success)
- Slot booking release on order cancellation / refund
- Recurring/repeating slot generation (cron-based)
- Slot conflict detection across overlapping time ranges (Phase 3)
- Waiting list / overbooking support

---

## Step-by-Step Tasks

### Task 1: ProductSlot model
- **ACTION**: Add `ProductSlot` and `ProductSlots` to `internal/models/schedule.go`
- **IMPLEMENT**:
```go
// ProductSlot is a bookable time window for a schedulable product.
type ProductSlot struct {
    ID        string `json:"id"`
    ProductID string `json:"product_id"`
    StartTime string `json:"start_time"` // ISO-8601 datetime
    EndTime   string `json:"end_time"`   // ISO-8601 datetime
    Capacity  int    `json:"capacity"`
    Created   int64  `json:"created"`
}

type ProductSlots struct {
    Slots []ProductSlot `json:"slots"`
    Total int           `json:"total"`
}
```
- **MIRROR**: QUERY_STRUCT (same package)
- **IMPORTS**: none — stays in `models` package
- **GOTCHA**: `StartTime`/`EndTime` stored as `TEXT` in DB (Goose TIMESTAMP → SQLite stores as text, Postgres as timestamptz). Read via `sql.NullString` and pass through; no epoch conversion needed here since we don't need Unix epoch for these.
- **VALIDATE**: `go build ./internal/models/...`

### Task 2: Migration
- **ACTION**: Create `migrations/20270103000000_product_slot.sql`
- **IMPLEMENT**:
```sql
-- +goose Up
-- +goose StatementBegin
CREATE TABLE product_slot (
    id         TEXT    PRIMARY KEY NOT NULL,
    product_id TEXT    NOT NULL REFERENCES product(id) ON DELETE CASCADE,
    start_time TIMESTAMP NOT NULL,
    end_time   TIMESTAMP NOT NULL,
    capacity   INTEGER NOT NULL DEFAULT 1,
    created    TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_product_slot_product_id ON product_slot(product_id);
CREATE INDEX idx_product_slot_start_time ON product_slot(start_time);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_product_slot_start_time;
DROP INDEX IF EXISTS idx_product_slot_product_id;
DROP TABLE IF EXISTS product_slot;
-- +goose StatementEnd
```
- **MIRROR**: MIGRATION (responder_tables pattern)
- **GOTCHA**: SQLite stores `TIMESTAMP` values as text. Queries that filter by time should compare text strings directly (ISO-8601 sorts lexicographically). No `CURRENT_TIMESTAMP` in Down.
- **VALIDATE**: `go test ./migrations/... -count=1` — schema conformance test must pass

### Task 3: Slot queries
- **ACTION**: Create `internal/queries/product_slots.go`
- **IMPLEMENT**: file starts with `//go:build !sqlc` + `package queries`. Methods on `*ProductQueries`:

```go
// ListSlots returns all slots for a product, ordered by start_time.
func (q *ProductQueries) ListSlots(ctx context.Context, productID string) ([]models.ProductSlot, error)

// AddSlot inserts a new slot and returns it with generated ID and created timestamp.
func (q *ProductQueries) AddSlot(ctx context.Context, slot *models.ProductSlot) (*models.ProductSlot, error)

// DeleteSlot removes a slot by id, scoped to productID for safety.
func (q *ProductQueries) DeleteSlot(ctx context.Context, productID, slotID string) error

// SlotExists returns true if a slot with given id belongs to productID.
func (q *ProductQueries) SlotExists(ctx context.Context, productID, slotID string) (bool, error)
```

For `ListSlots` SELECT:
```sql
SELECT id, product_id, start_time, end_time, capacity, %s
FROM product_slot
WHERE product_id = ?
ORDER BY start_time ASC
```
using `q.DB.Dialect().Epoch("created")`.

For `AddSlot`: INSERT with `security.RandomString()` ID, `RETURNING %s` epoch.

For `DeleteSlot`: `DELETE FROM product_slot WHERE id = ? AND product_id = ?` — check `RowsAffected() == 0` → `errors.ErrNotFound`.

For `SlotExists`: `SELECT COUNT(1) FROM product_slot WHERE id = ? AND product_id = ?` → `count > 0`.

Scan `start_time` and `end_time` as `sql.NullString`, assign `.String` to model fields.

- **MIRROR**: QUERY_METHOD, BUILD_TAG, QUERY_STRUCT
- **IMPORTS**: `context`, `database/sql`, `fmt`, `github.com/dure-one/dure-mycart/internal/database`, `../models`, `../../pkg/errors`, `../../pkg/security`
- **GOTCHA**: `Rebind` is called automatically by `q.DB`; use `?` not `$1`. Wrap `fmt.Errorf("list slots: %w", err)` for every error path.
- **VALIDATE**: `go build ./internal/queries/...`

### Task 4: Cart validation — slot check
- **ACTION**: Update `internal/queries/cart_validate.go` to check slot existence when mode=slot
- **IMPLEMENT**:

Add `ctx context.Context, db *Base` to `validateCartItem` and `validateScheduleData` signatures.

In `ValidateCartItems`, pass `ctx, db` when calling `validateCartItem`:
```go
validationError, correctedItem := validateCartItem(ctx, db, i, requested, productMap)
```

In `validateScheduleData`, add slot check for mode=slot:
```go
if cfg.Mode == "slot" {
    slotID, ok := requested.ScheduleData["slot_id"]
    if !ok || slotID == nil || slotID == "" {
        return &models.CartValidationError{..., ErrorType: "slot_id_required"}
    }
    exists, err := db.SlotExists(ctx, requested.ProductID, fmt.Sprintf("%v", slotID))
    if err != nil || !exists {
        return &models.CartValidationError{..., ErrorType: "slot_not_found"}
    }
}
```

- **MIRROR**: CART_VALIDATION_ERROR
- **IMPORTS**: add `fmt` if not present; `ctx context.Context` parameter
- **GOTCHA**: `validateCartItem` is called in a loop — passing `ctx` and `db` is safe; they are read-only here. `ScheduleData` values are `any` from JSON unmarshal — convert to string via `fmt.Sprintf("%v", v)`.
- **VALIDATE**: `go test ./internal/queries/... -count=1 -run TestValidate`

### Task 5: Private slot handlers
- **ACTION**: Create `internal/handlers/private/product_slot.go`
- **IMPLEMENT**:

```go
package handlers

// ListProductSlots returns all slots for a product.
// @Router /api/_/products/{product_id}/slots [get]
func ListProductSlots(c fiber.Ctx) error

// AddProductSlot creates a new slot for a product.
// @Router /api/_/products/{product_id}/slots [post]
// Body: { start_time: string, end_time: string, capacity: int }
func AddProductSlot(c fiber.Ctx) error

// DeleteProductSlot removes a slot from a product.
// @Router /api/_/products/{product_id}/slots/{slot_id} [delete]
func DeleteProductSlot(c fiber.Ctx) error
```

For `AddProductSlot`: bind body to `models.ProductSlot`, set `ProductID = c.Params("product_id")`, validate `StartTime`, `EndTime` non-empty and `Capacity >= 1`, call `db.AddSlot`.

For `DeleteProductSlot`: call `db.DeleteSlot(ctx, productID, slotID)`, map `errors.ErrNotFound` → `webutil.StatusNotFound`.

- **MIRROR**: PRIVATE_HANDLER
- **IMPORTS**: `fiber/v3`, `../models`, `../queries`, `../../pkg/errors`, `../../pkg/logging`, `../../pkg/webutil`
- **GOTCHA**: Use `c.Params("product_id")` and `c.Params("slot_id")` (Fiber v3 syntax). Validate that `product_id` refers to an existing product: call `db.IsProduct`... actually `IsProduct` checks by slug, not id. Use a lightweight `SELECT COUNT(1) FROM product WHERE id = ?` or just let the FK constraint reject the insert. For simplicity, trust FK.
- **VALIDATE**: `go build ./internal/handlers/...`

### Task 6: Public available-slots handler
- **ACTION**: Create `internal/handlers/public/product_slot.go`
- **IMPLEMENT**:

```go
package handlers

// ProductSlots returns available (future) slots for a product.
// @Router /api/products/{product_slug}/slots [get]
func ProductSlots(c fiber.Ctx) error {
    db := queries.DB()
    log := logging.New()
    slug := c.Params("product_slug")
    // Resolve slug → id via db.ProductBySlug or similar
    product, err := db.ProductBySlug(c.Context(), slug)
    if err != nil { log.ErrorStack(err); return webutil.StatusInternalServerError(c) }
    if product == nil { return webutil.StatusNotFound(c) }
    slots, err := db.ListSlots(c.Context(), product.ID)
    if err != nil { log.ErrorStack(err); return webutil.StatusInternalServerError(c) }
    return webutil.Response(c, fiber.StatusOK, "Slots", slots)
}
```

- **MIRROR**: PRIVATE_HANDLER (public version: same pattern, no JWT middleware)
- **GOTCHA**: Check how to resolve slug → product ID. `ProductBySlug` may not exist; look at `db.ProductBySlugOrID` or similar in `products_get.go`. Read that file first.

  **Before writing**, run:
  ```bash
  grep -n 'func.*ProductBySlug\|func.*Slug' internal/queries/products_get.go | head -5
  ```
  Use whatever public query exists. If none, add `func (q *ProductQueries) ProductIDBySlug(ctx context.Context, slug string) (string, error)` to `product_slots.go`.

- **VALIDATE**: `go build ./internal/handlers/...`

### Task 7: Route registration
- **ACTION**: Update `internal/routes/api_private_routes.go` and `api_public_routes.go`
- **IMPLEMENT**:

In `api_private_routes.go`, after the existing product sub-routes (~line 105):
```go
product.Get("/:product_id<len(15)>/slots", handlers.ListProductSlots)
product.Post("/:product_id<len(15)>/slots", handlers.AddProductSlot)
product.Delete("/:product_id<len(15)>/slots/:slot_id<len(15)>", handlers.DeleteProductSlot)
```

In `api_public_routes.go`, after existing product routes (~line 36):
```go
product.Get("/:product_slug/slots", handlers.ProductSlots)
```

- **MIRROR**: ROUTE_REGISTRATION
- **GOTCHA**: Public product route uses `product_slug` (string param), not `len(15)` constraint — the slug can be longer. Private uses `len(15)` for IDs (all IDs are `security.RandomString()` = 15 chars).
- **VALIDATE**: `go build ./...`

### Task 8: Admin types + i18n
- **ACTION**: Add `ProductSlot` to `web/admin/src/lib/types/models.ts`; add i18n keys to en.json and ko.json
- **IMPLEMENT**:

In `models.ts`, add before or after `ScheduleConfig`:
```ts
export interface ProductSlot {
  id?: string
  product_id?: string
  start_time: string
  end_time: string
  capacity: number
  created?: number
}
```

In `en.json` products section (after `scheduleFieldRequired`):
```json
"slots": "Slots",
"slotStartTime": "Start time",
"slotEndTime": "End time",
"slotCapacity": "Capacity",
"slotAdd": "Add slot",
"slotAdded": "Slot added",
"slotDeleted": "Slot deleted",
"slotFailedToAdd": "Failed to add slot",
"slotFailedToDelete": "Failed to delete slot"
```

In `ko.json` products section: same keys with Korean values:
```json
"slots": "일정 슬롯",
"slotStartTime": "시작 시간",
"slotEndTime": "종료 시간",
"slotCapacity": "정원",
"slotAdd": "슬롯 추가",
"slotAdded": "슬롯 추가됨",
"slotDeleted": "슬롯 삭제됨",
"slotFailedToAdd": "슬롯 추가 실패",
"slotFailedToDelete": "슬롯 삭제 실패"
```

- **MIRROR**: existing i18n pattern (see existing schedule keys added in Phase 1)
- **VALIDATE**: `cd web/admin && bun run check` — 0 errors

### Task 9: Admin ProductSlots.svelte + ProductForm.svelte
- **ACTION**: Create `web/admin/src/lib/components/product/ProductSlots.svelte`; integrate in `ProductForm.svelte`
- **IMPLEMENT**:

`ProductSlots.svelte` props:
```ts
interface Props {
  productId: string
}
```

Internally: `let slots = $state<ProductSlot[]>([])`. Load via `apiGet('/api/_/products/{productId}/slots')` on mount (`$effect`).

Render: table of slots with start_time, end_time, capacity, delete button.

Add form at bottom: inputs for `start_time` (datetime-local), `end_time` (datetime-local), `capacity` (number, min=1). On submit: `apiPost('/api/_/products/{productId}/slots', data)`, refresh list.

Delete: `apiDelete('/api/_/products/{productId}/slots/{slot.id}')`, remove from list.

Pattern: follow `ProductImages.svelte` — receive productId, manage own list state, show/hide add form.

In `ProductForm.svelte`, after the existing `<ScheduleConfig>` component (and only when `mode === 'edit' && product && formData.schedule_config?.mode === 'slot'`):
```svelte
{#if mode === 'edit' && product && formData.schedule_config?.mode === 'slot'}
  <ProductSlots productId={product.id} />
{/if}
```

Add import:
```svelte
import ProductSlots from '$lib/components/product/ProductSlots.svelte'
```

- **MIRROR**: SVELTE_SUBRESOURCE_COMPONENT (ProductImages)
- **IMPORTS**: `apiGet` from `$lib/utils/api`, `showMessage` from `$lib/utils`, `ProductSlot` type, `translate`
- **GOTCHA**: `formData.schedule_config?.mode` may be `undefined` before the user enables schedule. Use optional chaining. The `mode` is the form drawer mode (add/edit), distinct from `schedule_config.mode` (slot/product).
- **VALIDATE**: `cd web/admin && bun run check` — 0 errors

### Task 10: Customer ScheduleForm slot picker
- **ACTION**: Update `web/site/src/lib/components/ScheduleForm.svelte` to show slot picker when `config.mode === 'slot'`; add `ProductSlot` to site `models.ts`; add i18n keys
- **IMPLEMENT**:

In `web/site/src/lib/types/models.ts`, add `ProductSlot` (same as admin).

In `ScheduleForm.svelte`:
- Add `let availableSlots = $state<ProductSlot[]>([])`
- In a `$effect`, when `config.mode === 'slot'`, fetch `GET /api/products/{productSlug}/slots` via `apiGet`
- The component needs `productSlug` as a prop (add to Props interface)
- Render a `<select>` of slots: `option value={slot.id}>{slot.start_time} – {slot.end_time} (정원 {slot.capacity})</option>`
- On change: `update('slot_id', selectedSlotId)` — clears other field data
- When mode !== 'slot': render existing field-based form

Props change: add `productSlug?: string` to Props. When `mode === 'slot'` and `productSlug` is set, fetch slots.

In `+page.svelte`, pass `productSlug={product.slug}` to `<ScheduleForm>`.

In site `en.json` product section (after `scheduleDurationPlaceholder`):
```json
"slotSelect": "Select a time slot",
"slotNoAvailable": "No available slots"
```
Korean ko.json:
```json
"slotSelect": "시간 슬롯 선택",
"slotNoAvailable": "예약 가능한 슬롯 없음"
```

- **MIRROR**: existing ScheduleForm patterns; site ProductPage API call patterns
- **IMPORTS**: `apiGet` from `$lib/utils/api`, `ProductSlot` from `$lib/types/models`
- **GOTCHA**: `apiGet` import path in site: `$lib/utils/api` (same as admin? verify). The `ProductSlot[]` list may be empty if no slots are defined — show `t('product.slotNoAvailable')`. The `update('slot_id', value)` call triggers `onchange` upstream in page.svelte.
- **VALIDATE**: `cd web/site && bun run check` — 0 errors

---

## Testing Strategy

### Unit Tests — Go

| Test | File | Assertions |
|---|---|---|
| `TestListSlots` | `internal/queries/product_slots_test.go` | add product, add 2 slots, list → 2 results ordered by start_time |
| `TestAddSlot` | same | add slot → has ID, correct product_id, created timestamp set |
| `TestDeleteSlot` | same | add then delete → list returns 0; delete nonexistent → error |
| `TestSlotExists` | same | add slot → exists=true; random ID → exists=false |
| `TestValidateCartSlotRequired` | `internal/queries/cart_validate.go` test file | mode=slot + no slot_id in schedule_data → `slot_id_required` error |
| `TestValidateCartSlotNotFound` | same | mode=slot + wrong slot_id → `slot_not_found` error |

### Edge Cases Checklist
- [ ] Delete slot for a different product_id: must NOT delete (WHERE product_id = ?)
- [ ] `SlotExists` with empty string slotID returns false without DB error
- [ ] `validateScheduleData` with `cfg.Mode = "product"` skips slot check even if slot_id present
- [ ] `validateScheduleData` with `cfg = nil` returns nil (no panic)
- [ ] ListSlots returns empty slice (not nil) when no slots exist

---

## Validation Commands

### Go Build
```bash
go build ./...
```
EXPECT: zero errors

### Go Tests
```bash
go test ./internal/queries/... -count=1 -race
go test ./migrations/... -count=1
```
EXPECT: all pass, no races

### Full Test Suite
```bash
go test ./... -count=1
```
EXPECT: 1641+ tests pass

### Admin Type Check
```bash
cd web/admin && bun run check
```
EXPECT: 0 errors

### Site Type Check
```bash
cd web/site && bun run check
```
EXPECT: 0 errors

### Manual Validation (dev server)
```bash
go run ./cmd serve &
cd web/admin && bun run dev
```
- [ ] Admin: edit a schedule-enabled product, `mode=slot`, slot panel visible, can add/delete a slot
- [ ] Customer: product page shows slot picker when mode=slot, selecting a slot updates cart
- [ ] Cart validation: checkout with no slot_id selected → server rejects with `slot_id_required`
- [ ] Cart validation: checkout with valid slot_id → passes

---

## Acceptance Criteria
- [ ] `product_slot` table created by migration; schema conformance test passes
- [ ] Admin can list, add, delete slots via API
- [ ] Customer can fetch available slots for a product (public API)
- [ ] Cart validation rejects checkout for mode=slot products without valid slot_id
- [ ] Admin product form shows slot manager panel (edit mode, mode=slot only)
- [ ] Customer product page shows slot picker when mode=slot
- [ ] All Go tests pass; 0 type errors in both frontends

## Completion Checklist
- [ ] `//go:build !sqlc` on `product_slots.go`
- [ ] All query methods scope by `product_id` (no cross-product slot leakage)
- [ ] Down migration reverses Up exactly
- [ ] No `booked` counter yet (Phase 3)
- [ ] `validateScheduleData` mode=slot check skipped when `cfg.Mode != "slot"`
- [ ] Admin panel only shows for `mode === 'edit' && formData.schedule_config?.mode === 'slot'`

## Risks
| Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|
| `ProductBySlug` doesn't exist in public queries | Medium | Blocks Task 6 | Read `products_get.go` first; add `ProductIDBySlug` helper if needed |
| `validateScheduleData` DB call adds latency to every cart validation | Low | Low | Slot existence check is single-row PK lookup; acceptable |
| SQLite text comparison for datetimes incorrect ordering | Low | Low | ISO-8601 strings sort lexicographically → correct if times are stored as `YYYY-MM-DDTHH:MM:SS` |

## Notes
- **No `booked` counter**: Phase 2 tracks slot existence, not booking capacity. Phase 3 adds `booked INTEGER NOT NULL DEFAULT 0` via a separate migration and updates `AddSlot`/checkout flow.
- **Task 6 prerequisite**: Read `internal/queries/products_get.go` before writing the public handler to find the correct slug→ID resolution method. Do not write `ProductIDBySlug` if one already exists.
- **Cart validation refactor**: passing `ctx, db` to `validateCartItem` is a minor but required signature change. Update the call in `ValidateCartItems` and all call sites (check with `grep -rn validateCartItem`).
