# Plan: Product Scheduler Type (Phase 1 — Config + Cart Data)

## Summary
Add a `schedule_config` JSON column to `product` and a `schedule_data` JSON field
to `CartProduct` so each KRP business type can require/accept schedule metadata at
checkout. No slot-availability table in this phase — that is Phase 2.

## User Story
As an admin, I want to mark a product with a KRP schedule type and define which
fields are required at checkout, so customers must supply schedule info (time,
location, etc.) when ordering.

## Problem → Solution
Products only track quantity. → Products also carry a `schedule_config` that
names the KRP type, whether schedule is mandatory, and which field keys to
collect. `CartProduct` carries the customer-supplied values as `schedule_data`.

## Metadata
- **Complexity**: Medium
- **Source PRD**: N/A
- **PRD Phase**: N/A
- **Estimated Files**: 8–10

---

## KRP Type Reference

| KRP code | Business | Schedule mode | Required fields | Optional fields |
|---|---|---|---|---|
| KRP_COURIER | 늘찬배달업 | slot | origin, destination, transport_type, depart_time, duration | vehicle_type, prep_time |
| KRP_DEVELOP | 소프트웨어개발업 | slot | dev_type, completion_date, budget | — |
| KRP_FOOD | 요식업 (식사/포장) | slot | food, start_time | prep_time, cleanup_time |
| KRP_FREIGHT | 화물업 | slot | cargo_type, origin, destination, depart_time, duration | vehicle_type, prep_time |
| KRP_LODGING | 숙박업 | slot | room_number, start_time, end_time | prep_time |
| KRP_MOVING | 이사업 | slot | move_type, origin, destination, start_time | vehicle_type |
| KRP_PUBLISHING | 출판업 | product | — (standard purchase) | — |
| KRP_TAXI | 택시업 | slot | origin, destination, depart_time, duration | passengers, vehicle_type |

`schedule_mode`:
- `slot` — customer must provide schedule fields; eventually linked to slot
  availability (Phase 2).
- `product` — standard purchase, no schedule fields (KRP_PUBLISHING or when
  admin leaves schedule_config null/empty).

---

## UX Design

### Admin — product form (after)
```
[ existing product fields ]

▼ Schedule Configuration  (collapsible, default closed)

  KRP Type:        [ KRP_FOOD ▾ ]
  Schedule mode:   (●) slot   (○) product
  Schedule required: [✓] mandatory at checkout

  Field definitions (auto-populated from KRP type, editable):
  ┌─────────────────┬──────────────┬──────────┐
  │ Key             │ Label (ko)   │ Required │
  ├─────────────────┼──────────────┼──────────┤
  │ food            │ 음식         │ [✓]      │
  │ prep_time       │ 준비시간     │ [ ]      │
  │ start_time      │ 시작시간     │ [✓]      │
  │ cleanup_time    │ 뒤처리시간   │ [ ]      │
  └─────────────────┴──────────────┴──────────┘
```

### Customer — cart / checkout (after)
```
Product: 점심식사 예약              ×1   ₩15,000

  📅 Schedule info  ← shown only when schedule_config present
  음식 *:        [ ___________       ]
  시작시간 *:    [ date+time picker  ]
  준비시간:      [ ___ min           ]
```

---

## Mandatory Reading

| Priority | File | Lines | Why |
|---|---|---|---|
| P0 | `internal/models/products.go` | all | Product model to extend |
| P0 | `internal/models/cart.go` | all | CartProduct to extend |
| P0 | `migrations/AGENTS.md` | all | Migration conventions |
| P0 | `migrations/20261226130000_custom_category_name_path.sql` | all | Last migration — timestamp reference |
| P1 | `internal/queries/products_get.go` | all | Scan pattern for product queries |
| P1 | `internal/queries/products_write.go` | all | Write pattern |
| P1 | `internal/handlers/private/product.go` | all | Admin CRUD handler pattern |
| P1 | `internal/handlers/public/product.go` | all | Public product handler |
| P2 | `migrations/20230714135923_init_db.sql` | 62–80 | product table baseline |

---

## Patterns to Mirror

### NAMING_CONVENTION
```go
// SOURCE: internal/models/products.go:30
type Product struct {
    Core
    Name   string `json:"name"`
    // new fields follow the same lowercase json tag pattern
    ScheduleConfig *ScheduleConfig `json:"schedule_config,omitempty"`
}
```

### ERROR_HANDLING
```go
// SOURCE: internal/handlers/private/product.go
if err := c.Bind().Body(&input); err != nil {
    return webutil.StatusBadRequest(c, err)
}
if err := input.Validate(); err != nil {
    return webutil.StatusBadRequest(c, err)
}
```

### JSON_COLUMN_PATTERN
```go
// SOURCE: internal/queries/products_get.go — metadata and attribute columns
// TEXT column stored as JSON, unmarshalled after Scan:
var rawMeta string
_ = json.Unmarshal([]byte(rawMeta), &product.Metadata)
```

### MIGRATION_PATTERN
```sql
-- SOURCE: migrations/20261225000000_product_category.sql
-- +goose Up
-- +goose StatementBegin
ALTER TABLE product ADD COLUMN category_id   TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE product DROP COLUMN category_id;
-- +goose StatementEnd
```

### VALIDATION_PATTERN
```go
// SOURCE: internal/models/products.go:Validate()
func (v Product) Validate() error {
    return validation.ValidateStruct(&v,
        validation.Field(&v.Name, validation.Length(3, 100)),
        validation.Field(&v.ScheduleConfig),  // new — delegates to ScheduleConfig.Validate()
    )
}
```

---

## Files to Change

| File | Action | Justification |
|---|---|---|
| `migrations/20270102000000_product_schedule_config.sql` | CREATE | Add `schedule_config` TEXT column to `product` |
| `internal/models/products.go` | UPDATE | Add `ScheduleConfig` struct + field on Product |
| `internal/models/cart.go` | UPDATE | Add `ScheduleData` to CartProduct |
| `internal/queries/products_get.go` | UPDATE | Scan `schedule_config` into Product |
| `internal/queries/products_write.go` | UPDATE | Write `schedule_config` on insert/update |
| `internal/queries/products_list.go` | UPDATE | Include `schedule_config` in list scan if present |
| `internal/handlers/private/product.go` | UPDATE | Accept schedule_config in admin CRUD |
| `internal/handlers/public/product.go` | UPDATE | Expose schedule_config in public product detail |

Cart handler / checkout validation:
| `internal/handlers/public/payment.go` (or cart handler) | UPDATE | Validate schedule_data against product's schedule_config |

---

## NOT Building

- Slot availability table (`product_slot`) — Phase 2.
- Slot booking / conflict detection — Phase 2.
- Slot selection UI — Phase 2.
- Per-KRP-type custom validation rules beyond required/optional — Phase 2.
- Frontend SvelteKit components for admin form — separate frontend task.

---

## Step-by-Step Tasks

### Task 1: Migration — add schedule_config column
- **ACTION**: Create `migrations/20270102000000_product_schedule_config.sql`
- **IMPLEMENT**:
```sql
-- +goose Up
-- +goose StatementBegin
ALTER TABLE product ADD COLUMN schedule_config TEXT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE product DROP COLUMN schedule_config;
-- +goose StatementEnd
```
- **MIRROR**: MIGRATION_PATTERN
- **GOTCHA**: NULL default (no `DEFAULT`) — existing products have no schedule, `omitempty` on model hides it. Do NOT use `DEFAULT ''` or `DEFAULT '{}'` — empty string is not valid JSON and will break `json.Unmarshal`.
- **VALIDATE**: `go test ./migrations/... -count=1`; schema_conformance_test must pass on both engines.

### Task 2: Model — ScheduleConfig struct and Product field
- **ACTION**: Update `internal/models/products.go`
- **IMPLEMENT**:
```go
// KRP schedule type constants
const (
    KRPCourier    = "KRP_COURIER"
    KRPDevelop    = "KRP_DEVELOP"
    KRPFood       = "KRP_FOOD"
    KRPFreight    = "KRP_FREIGHT"
    KRPLodging    = "KRP_LODGING"
    KRPMoving     = "KRP_MOVING"
    KRPPublishing = "KRP_PUBLISHING"
    KRPTaxi       = "KRP_TAXI"
)

// ScheduleFieldDef defines one field the customer must/may supply at checkout.
type ScheduleFieldDef struct {
    Key      string `json:"key"`
    Label    string `json:"label"`    // Korean label shown to customer
    Type     string `json:"type"`     // "text" | "datetime" | "duration" | "number"
    Required bool   `json:"required"`
}

// ScheduleConfig holds the schedule settings for a schedulable product.
type ScheduleConfig struct {
    KRPType  string             `json:"krp_type"`
    Mode     string             `json:"mode"`      // "slot" | "product"
    Required bool               `json:"required"`  // whether schedule_data is mandatory at checkout
    Fields   []ScheduleFieldDef `json:"fields"`
}

func (v ScheduleConfig) Validate() error {
    return validation.ValidateStruct(&v,
        validation.Field(&v.KRPType, validation.Required,
            validation.In(KRPCourier, KRPDevelop, KRPFood, KRPFreight,
                KRPLodging, KRPMoving, KRPPublishing, KRPTaxi)),
        validation.Field(&v.Mode, validation.Required, validation.In("slot", "product")),
        validation.Field(&v.Fields, validation.Length(0, 20)),
    )
}
```
Add to `Product` struct:
```go
ScheduleConfig *ScheduleConfig `json:"schedule_config,omitempty"`
```
Add to `Product.Validate()`:
```go
validation.Field(&v.ScheduleConfig),
```
- **MIRROR**: NAMING_CONVENTION, VALIDATION_PATTERN
- **GOTCHA**: Use pointer `*ScheduleConfig` so zero-value products don't emit `schedule_config: {}`.
- **VALIDATE**: `go build ./internal/models/...`

### Task 3: Model — ScheduleData on CartProduct
- **ACTION**: Update `internal/models/cart.go`
- **IMPLEMENT**: Add field to CartProduct:
```go
ScheduleData map[string]any `json:"schedule_data,omitempty"`
```
- **MIRROR**: NAMING_CONVENTION
- **GOTCHA**: `cart` DB column is JSON blob — adding this field is backward-compatible because existing rows decode fine with `omitempty` marshalling and `map[string]any` default nil.
- **VALIDATE**: `go build ./internal/models/...`

### Task 4: Queries — scan schedule_config in product reads
- **ACTION**: Update `internal/queries/products_get.go` (and `products_list.go` if it scans the column)
- **IMPLEMENT**: Follow the metadata scan pattern:
```go
// in scanArgs / Scan block
var rawScheduleConfig sql.NullString
// add to Scan call: &rawScheduleConfig
// after Scan:
if rawScheduleConfig.Valid && rawScheduleConfig.String != "" {
    cfg := &models.ScheduleConfig{}
    if err := json.Unmarshal([]byte(rawScheduleConfig.String), cfg); err == nil {
        product.ScheduleConfig = cfg
    }
}
```
- **MIRROR**: JSON_COLUMN_PATTERN
- **GOTCHA**: Use `sql.NullString` not plain `string` — the column is nullable.
- **VALIDATE**: `go test ./internal/queries/... -count=1 -run TestProduct`

### Task 5: Queries — write schedule_config on product insert/update
- **ACTION**: Update `internal/queries/products_write.go`
- **IMPLEMENT**: Marshal ScheduleConfig to JSON before writing:
```go
var scheduleConfigJSON *string
if product.ScheduleConfig != nil {
    b, err := json.Marshal(product.ScheduleConfig)
    if err != nil {
        return errors.Wrap(err, "marshal schedule_config")
    }
    s := string(b)
    scheduleConfigJSON = &s
}
// pass scheduleConfigJSON to the INSERT / UPDATE query
// in SQL: schedule_config = $N  (or ?, depending on driver)
```
- **MIRROR**: JSON_COLUMN_PATTERN
- **VALIDATE**: `go test ./internal/queries/... -count=1 -run TestProductCreate`

### Task 6: Handler — admin product CRUD
- **ACTION**: Update `internal/handlers/private/product.go`
- **IMPLEMENT**: The handler already binds the whole Product struct; because
  ScheduleConfig is a field on Product, binding and validation work automatically.
  Ensure the SQL query string in the write path includes the new column.
- **GOTCHA**: If the handler hard-codes column lists in a query string rather than
  delegating entirely to the query layer, add `schedule_config` there too.
- **VALIDATE**: `go test ./internal/handlers/private/... -count=1 -run TestProduct`

### Task 7: Handler — public product detail
- **ACTION**: Update `internal/handlers/public/product.go`
- **IMPLEMENT**: No change needed to handler code if `ScheduleConfig` is already
  populated by the query layer — the JSON response will include it via
  `omitempty`. Verify the product detail endpoint includes it.
- **VALIDATE**: `curl -s http://localhost:8080/api/products/<id> | jq .schedule_config`
  returns the config for a product that has one, `null`/absent for one that doesn't.

### Task 8: Cart validation — schedule_data check at checkout
- **ACTION**: Find the cart validation function (likely `internal/models/cart.go` or
  `internal/queries/cart*.go`) and add schedule_data validation.
- **IMPLEMENT**:
```go
// When a CartProduct references a product that has ScheduleConfig.Required == true,
// schedule_data must be non-nil and must supply every field where Required == true.
func ValidateCartSchedule(cp CartProduct, cfg *models.ScheduleConfig) error {
    if cfg == nil || !cfg.Required {
        return nil
    }
    if cp.ScheduleData == nil {
        return fmt.Errorf("product %s requires schedule data", cp.ProductID)
    }
    for _, f := range cfg.Fields {
        if f.Required {
            if v, ok := cp.ScheduleData[f.Key]; !ok || v == "" {
                return fmt.Errorf("schedule field %q is required", f.Key)
            }
        }
    }
    return nil
}
```
  Call this during cart validation, after fetching the product.
- **VALIDATE**: `go test ./internal/... -count=1 -run TestCart`

---

## Default Field Sets (use as seed for admin UI)

```go
// DefaultScheduleFields returns the conventional field set for a KRP type.
// Admin can override after creation.
var DefaultScheduleFields = map[string][]ScheduleFieldDef{
    KRPCourier: {
        {Key: "origin", Label: "출발지", Type: "text", Required: true},
        {Key: "destination", Label: "도착지", Type: "text", Required: true},
        {Key: "transport_type", Label: "운송종류", Type: "text", Required: true},
        {Key: "vehicle_type", Label: "운송차종류", Type: "text", Required: false},
        {Key: "prep_time", Label: "준비시간", Type: "duration", Required: false},
        {Key: "depart_time", Label: "출발시간", Type: "datetime", Required: true},
        {Key: "duration", Label: "소요시간", Type: "duration", Required: true},
    },
    KRPDevelop: {
        {Key: "dev_type", Label: "개발종류", Type: "text", Required: true},
        {Key: "completion_date", Label: "개발완료날짜", Type: "datetime", Required: true},
        {Key: "budget", Label: "예산", Type: "number", Required: true},
    },
    KRPFood: {
        {Key: "food", Label: "음식", Type: "text", Required: true},
        {Key: "prep_time", Label: "준비시간", Type: "duration", Required: false},
        {Key: "start_time", Label: "시작시간", Type: "datetime", Required: true},
        {Key: "cleanup_time", Label: "뒤처리시간", Type: "duration", Required: false},
    },
    KRPFreight: {
        {Key: "cargo_type", Label: "화물종류", Type: "text", Required: true},
        {Key: "vehicle_type", Label: "운송차종류", Type: "text", Required: false},
        {Key: "origin", Label: "출발지", Type: "text", Required: true},
        {Key: "destination", Label: "도착지", Type: "text", Required: true},
        {Key: "prep_time", Label: "준비시간", Type: "duration", Required: false},
        {Key: "depart_time", Label: "출발시간", Type: "datetime", Required: true},
        {Key: "duration", Label: "소요시간", Type: "duration", Required: true},
    },
    KRPLodging: {
        {Key: "room_number", Label: "방번호", Type: "text", Required: true},
        {Key: "prep_time", Label: "준비시간", Type: "duration", Required: false},
        {Key: "start_time", Label: "시작시간", Type: "datetime", Required: true},
        {Key: "end_time", Label: "종료시간", Type: "datetime", Required: true},
    },
    KRPMoving: {
        {Key: "move_type", Label: "이사종류", Type: "text", Required: true},
        {Key: "vehicle_type", Label: "운송차종류", Type: "text", Required: false},
        {Key: "origin", Label: "출발지", Type: "text", Required: true},
        {Key: "destination", Label: "도착지", Type: "text", Required: true},
        {Key: "start_time", Label: "시작시간", Type: "datetime", Required: true},
    },
    KRPPublishing: {},  // standard purchase — no schedule fields
    KRPTaxi: {
        {Key: "origin", Label: "출발지", Type: "text", Required: true},
        {Key: "destination", Label: "도착지", Type: "text", Required: true},
        {Key: "passengers", Label: "탑승인원", Type: "number", Required: false},
        {Key: "vehicle_type", Label: "운송차종류", Type: "text", Required: false},
        {Key: "depart_time", Label: "출발시간", Type: "datetime", Required: true},
        {Key: "duration", Label: "소요시간", Type: "duration", Required: true},
    },
}
```

Place in `internal/models/products.go` or a new `internal/models/schedule.go`.

---

## Testing Strategy

### Unit Tests

| Test | Input | Expected Output | Edge Case? |
|---|---|---|---|
| ScheduleConfig.Validate() | invalid KRPType | error | yes |
| ScheduleConfig.Validate() | valid KRP_FOOD | nil | no |
| ValidateCartSchedule | required=true, nil schedule_data | error | yes |
| ValidateCartSchedule | required=false, nil schedule_data | nil | no |
| ValidateCartSchedule | required=true, missing required field | error | yes |
| ValidateCartSchedule | required=true, all fields present | nil | no |
| Product round-trip | create with ScheduleConfig, read back | config equal | no |

### Edge Cases Checklist
- [ ] Product with `schedule_config = NULL` in DB — model field nil, no crash
- [ ] Product with `schedule_config = '{}'` (empty JSON) — unmarshal to empty struct, Validate catches missing KRPType
- [ ] CartProduct with `schedule_data` for a product with no ScheduleConfig — ignored gracefully
- [ ] KRP_PUBLISHING product ordered without schedule_data — passes (required=false default)

---

## Validation Commands

### Static Analysis
```bash
go build ./...
```
EXPECT: Zero errors

### Unit Tests
```bash
go test ./internal/models/... ./internal/queries/... -count=1 -race
```
EXPECT: All pass

### Full Test Suite
```bash
go test ./... -count=1 -race
```
EXPECT: No regressions

### Database Validation
```bash
go test ./migrations/... -count=1
# with postgres:
TEST_DB_DRIVER=postgres TEST_POSTGRES_DSN='...' go test ./migrations/... -count=1
```
EXPECT: Schema conformance test passes on both engines

### Manual Validation
- [ ] Admin creates a product, sets KRP_FOOD schedule config — saved and returned in GET
- [ ] Public product detail includes `schedule_config` when set
- [ ] Cart checkout with required schedule product but no schedule_data — 400 error
- [ ] Cart checkout with required schedule product and all required fields — proceeds

---

## Acceptance Criteria
- [ ] Migration applies on SQLite and PostgreSQL without error
- [ ] Admin can create/update product with schedule_config via API
- [ ] Public product detail API returns schedule_config
- [ ] CartProduct accepts schedule_data
- [ ] Checkout rejects cart when schedule_data missing for required-schedule product
- [ ] Existing products (no schedule_config) continue to work unchanged
- [ ] All tests pass

## Completion Checklist
- [ ] Migration file timestamp > 20261226130000
- [ ] No DEFAULT '{}' or DEFAULT '' on nullable JSON column
- [ ] `sql.NullString` used for nullable TEXT scan
- [ ] KRP constants defined for type safety
- [ ] DefaultScheduleFields map available for admin UI seed
- [ ] Pointer `*ScheduleConfig` to avoid empty JSON object in responses
- [ ] `omitempty` on ScheduleData in CartProduct

## Risks

| Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|
| `cart` JSON blob grows — old clients send no schedule_data | High | Low | `omitempty` + nil check in validation |
| sqlc-generated files need re-generation | Medium | Medium | Run `go generate ./...` after migration; check if sqlc is used for product writes |
| query layer hard-codes column list | Medium | Medium | Read products_write.go carefully before Task 5 |
| Phase 2 slot table conflicts with this schema | Low | Low | schedule_config.mode="slot" is a forward-compatible hint; slot table adds its own FK |

## Notes

- `internal/queries/sqlcgen/` contains generated files — if the codebase uses sqlc
  for product writes (check `products_write_sqlc.go`), the `.sql` query files in
  `internal/queries/sql/` (or similar) must also be updated and sqlc re-run.
  If the `//go:build !sqlc` tag is on the hand-written files, the hand-written
  path is active and no sqlc regen is needed for this change.
- Phase 2 adds `product_slot` table, slot CRUD API, and slot-availability check
  at checkout.
- `duration` field type is a free-form integer (minutes) in this phase; Phase 2
  can tighten it.
