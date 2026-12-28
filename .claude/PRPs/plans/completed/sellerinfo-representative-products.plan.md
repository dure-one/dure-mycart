# Plan: Sellerinfo Representative Products

## Summary
Add 3 ordered product slots to the sellerinfo settings page. Admin searches for products via a Combobox, picks up to 3, reorders them with up/down buttons, and saves. The public sellerinfo API exposes these product IDs (and names) so dure.one can display them.

## User Story
As an admin, I want to select up to 3 products to feature on the dure.one business directory, so that visitors see representative products when browsing the directory listing.

## Problem → Solution
Sellerinfo settings only holds business registration data → add 3 ordered product slots that the admin can fill with any active product, exposed via the public sellerinfo API.

## Metadata
- **Complexity**: Medium
- **Source PRD**: N/A
- **PRD Phase**: N/A
- **Estimated Files**: 4
- **Estimated Tasks**: 4

---

## UX Design

### Before
Sellerinfo settings form ends at "Email" field + Save button.

### After
Below the Email field, a new section "Representative Products (up to 3)" appears with:
- A combobox search input to find and add a product
- A list of up to 3 selected products, each row showing: product name | ↑ ↓ | × remove
- Save button unchanged (data saved together with rest of sellerinfo)

### Interaction Changes
| Touchpoint | Before | After |
|---|---|---|
| Sellerinfo save payload | 7 string fields | +3 `representative_product_1/2/3` string (product IDs) |
| Public sellerinfo API | returns 7 fields | +3 product ID + name pairs |

---

## Mandatory Reading

| Priority | File | Why |
|---|---|---|
| P0 | `internal/models/setting_sellerinfo.go:1-14` | Model to extend |
| P0 | `internal/queries/setting_fields.go:213-224` | sellerinfoFields() to extend |
| P0 | `internal/handlers/public/sellerinfo.go:224-244` | Public API response to extend |
| P1 | `web/admin/src/routes/settings/sellerinfo/+page.svelte` | Frontend to extend |
| P1 | `web/admin/src/lib/components/product/AttributeSearchCombobox.svelte` | Combobox pattern to mirror |
| P2 | `web/admin/src/routes/products/productsList.svelte.ts:8-12` | ProductsResponse type |

---

## Patterns to Mirror

### SETTINGS_MODEL
```go
// SOURCE: internal/models/setting_sellerinfo.go:5-14
type Sellerinfo struct {
    Enabled           bool   `json:"enabled"`
    BusinessName      string `json:"business_name"`
    // ... existing fields
    Email             string `json:"email"`
    // NEW:
    RepresentativeProduct1 string `json:"representative_product_1"`
    RepresentativeProduct2 string `json:"representative_product_2"`
    RepresentativeProduct3 string `json:"representative_product_3"`
}
```

### SETTINGS_FIELDS_MAP
```go
// SOURCE: internal/queries/setting_fields.go:213-224
func sellerinfoFields(s *models.Sellerinfo) map[string]any {
    return map[string]any{
        "dureone_enabled":              &s.Enabled,
        // ... existing keys
        "dureone_rep_product_1": &s.RepresentativeProduct1,
        "dureone_rep_product_2": &s.RepresentativeProduct2,
        "dureone_rep_product_3": &s.RepresentativeProduct3,
    }
}
```

### COMBOBOX_PATTERN
```svelte
<!-- SOURCE: web/admin/src/lib/components/product/AttributeSearchCombobox.svelte:76-131 -->
<Combobox.Root type="single" bind:value={handle} items={allItems}>
  <Combobox.Input class="form-input field" placeholder="Search…" oninput={...} />
  <Combobox.Trigger class="ico cursor-pointer text-gray-400 hover:text-gray-600">...</Combobox.Trigger>
  <Combobox.Portal>
    <Combobox.Content class="z-[1000] max-h-64 w-[var(--bits-combobox-anchor-width)] overflow-hidden rounded border border-gray-200 bg-white py-1 shadow-lg" sideOffset={4}>
      <Combobox.Viewport class="max-h-60 overflow-y-auto">
        {#each displayItems as item (item.id)}
          <Combobox.Item value={item.id} label={item.name} class="flex cursor-pointer items-center justify-between px-3 py-1.5 text-sm data-highlighted:bg-green-50">
            {item.name}
          </Combobox.Item>
        {/each}
      </Combobox.Viewport>
    </Combobox.Content>
  </Combobox.Portal>
</Combobox.Root>
```

### SETTINGS_FRONTEND_PATTERN
```ts
// SOURCE: web/admin/src/routes/settings/sellerinfo/+page.svelte:12-61
interface SellerInfoSettings {
  enabled: boolean
  // string fields ...
}
let formData = $state<SellerInfoSettings>({ ... })
onMount(async () => {
  const loaded = await loadSettings<SellerInfoSettings>('sellerinfo', formData)
  if (loaded) formData = loaded
})
async function handleSubmit(event: SubmitEvent) {
  event.preventDefault()
  await saveSettings('sellerinfo', formData)
}
```

### PUBLIC_API_RESPONSE
```go
// SOURCE: internal/handlers/public/sellerinfo.go:236-244
return webutil.Response(c, fiber.StatusOK, "Seller info", map[string]any{
    "business_name":       sellerinfo.BusinessName,
    // ... existing
    "email":               sellerinfo.Email,
    // NEW:
    "representative_products": []map[string]string{...},
})
```

---

## Files to Change

| File | Action | Justification |
|---|---|---|
| `internal/models/setting_sellerinfo.go` | UPDATE | Add 3 product ID string fields |
| `internal/queries/setting_fields.go` | UPDATE | Map 3 new fields to DB keys |
| `internal/handlers/public/sellerinfo.go` | UPDATE | Expose product IDs+names in API response |
| `web/admin/src/routes/settings/sellerinfo/+page.svelte` | UPDATE | Add product picker UI |

## NOT Building
- Drag-and-drop reorder (use ↑/↓ buttons — simpler, no extra dep)
- Product image preview in picker (product name is enough)
- Automatic lookup of product names in public API from DB (store ID in settings, do JOIN in handler)
- More than 3 slots

---

## Step-by-Step Tasks

### Task 1: Extend Sellerinfo model
- **ACTION**: Add 3 string fields to `models.Sellerinfo`
- **IMPLEMENT**:
  ```go
  RepresentativeProduct1 string `json:"representative_product_1"`
  RepresentativeProduct2 string `json:"representative_product_2"`
  RepresentativeProduct3 string `json:"representative_product_3"`
  ```
- **MIRROR**: SETTINGS_MODEL pattern
- **GOTCHA**: Keep JSON keys snake_case to match frontend `formData` field names
- **VALIDATE**: `go build ./internal/models/...`

### Task 2: Register new fields in sellerinfoFields()
- **ACTION**: Add 3 entries to `sellerinfoFields()` in `internal/queries/setting_fields.go`
- **IMPLEMENT**:
  ```go
  "dureone_rep_product_1": &s.RepresentativeProduct1,
  "dureone_rep_product_2": &s.RepresentativeProduct2,
  "dureone_rep_product_3": &s.RepresentativeProduct3,
  ```
- **MIRROR**: SETTINGS_FIELDS_MAP — prefix `dureone_`, underscore-separated
- **GOTCHA**: DB settings rows are created on demand by the generic save code; no migration needed for string settings stored as key-value rows
- **VALIDATE**: `go build ./internal/queries/...`

### Task 3: Expose products in public sellerinfo API
- **ACTION**: Update `GetSellerInfo` in `internal/handlers/public/sellerinfo.go` to include representative products
- **IMPLEMENT**: Change return map from `map[string]string` to `map[string]any`, add:
  ```go
  // Build the 3-slot product list (IDs only; consumer can resolve names if needed)
  repProducts := []string{}
  for _, id := range []string{
      sellerinfo.RepresentativeProduct1,
      sellerinfo.RepresentativeProduct2,
      sellerinfo.RepresentativeProduct3,
  } {
      if id != "" {
          repProducts = append(repProducts, id)
      }
  }
  // add to response map:
  "representative_products": repProducts,
  ```
- **MIRROR**: PUBLIC_API_RESPONSE — use `webutil.Response`, return consistent JSON
- **GOTCHA**: Return `[]string` (empty slice not nil) so consumers always get an array
- **VALIDATE**: `go build ./internal/handlers/...`

### Task 4: Add product picker UI to sellerinfo settings page
- **ACTION**: Extend `web/admin/src/routes/settings/sellerinfo/+page.svelte` with product search + 3-slot picker
- **IMPLEMENT**:

  Extend `SellerInfoSettings` interface:
  ```ts
  representative_product_1: string
  representative_product_2: string
  representative_product_3: string
  ```
  Add to `formData` defaults: `representative_product_1: '', representative_product_2: '', representative_product_3: ''`

  Fetch products list on mount (after settings load):
  ```ts
  import { loadData } from '$lib/utils/apiHelpers'
  import type { Product } from '$lib/types/models'
  import { Combobox } from 'bits-ui'

  interface ProductsResponse { products: Product[]; total: number; currency: string }
  let allProducts = $state<Product[]>([])
  let productSearch = $state('')

  onMount(async () => {
    const loaded = await loadSettings<SellerInfoSettings>('sellerinfo', formData)
    if (loaded) formData = loaded
    const pr = await loadData<ProductsResponse>('/api/_/products?limit=200', 'Failed to load products')
    if (pr) allProducts = pr.products
    loading = false
  })
  ```

  Computed helpers:
  ```ts
  const selectedSlots = $derived([
    formData.representative_product_1,
    formData.representative_product_2,
    formData.representative_product_3,
  ])
  const productMap = $derived(new Map(allProducts.map(p => [p.id, p.name])))
  const filteredProducts = $derived(
    productSearch
      ? allProducts.filter(p => p.name.toLowerCase().includes(productSearch.toLowerCase()))
      : allProducts
  )
  const availableProducts = $derived(
    filteredProducts.filter(p => !selectedSlots.includes(p.id))
  )
  ```

  Slot management functions:
  ```ts
  function addProduct(id: string) {
    const slots = ['representative_product_1', 'representative_product_2', 'representative_product_3'] as const
    for (const slot of slots) {
      if (!formData[slot]) { formData[slot] = id; productSearch = ''; return }
    }
  }
  function removeProduct(slot: 'representative_product_1' | 'representative_product_2' | 'representative_product_3') {
    formData[slot] = ''
    // compact: shift remaining slots up
    const vals = [formData.representative_product_1, formData.representative_product_2, formData.representative_product_3].filter(Boolean)
    formData.representative_product_1 = vals[0] ?? ''
    formData.representative_product_2 = vals[1] ?? ''
    formData.representative_product_3 = vals[2] ?? ''
  }
  function moveUp(index: number) {
    if (index === 0) return
    const vals = [formData.representative_product_1, formData.representative_product_2, formData.representative_product_3]
    ;[vals[index - 1], vals[index]] = [vals[index], vals[index - 1]]
    formData.representative_product_1 = vals[0]; formData.representative_product_2 = vals[1]; formData.representative_product_3 = vals[2]
  }
  function moveDown(index: number) {
    const vals = [formData.representative_product_1, formData.representative_product_2, formData.representative_product_3]
    if (index >= vals.filter(Boolean).length - 1) return
    ;[vals[index], vals[index + 1]] = [vals[index + 1], vals[index]]
    formData.representative_product_1 = vals[0]; formData.representative_product_2 = vals[1]; formData.representative_product_3 = vals[2]
  }
  ```

  Template section (add before the Save button `<div class="pt-4">`):
  ```svelte
  <!-- Representative Products section -->
  <div class="space-y-2">
    <h3 class="text-sm font-medium text-gray-700">{t('settings.representativeProducts')}</h3>
    <p class="text-xs text-gray-500">{t('settings.representativeProductsHint')}</p>

    <!-- Selected slots -->
    {#each selectedSlots.filter(Boolean) as productId, i (productId)}
      <div class="flex items-center gap-2 rounded border border-gray-200 bg-gray-50 px-3 py-2">
        <span class="flex-1 truncate text-sm">{productMap.get(productId) ?? productId}</span>
        <button type="button" onclick={() => moveUp(i)} disabled={i === 0} class="text-gray-400 hover:text-gray-600 disabled:opacity-30" aria-label="Move up">↑</button>
        <button type="button" onclick={() => moveDown(i)} disabled={i >= selectedSlots.filter(Boolean).length - 1} class="text-gray-400 hover:text-gray-600 disabled:opacity-30" aria-label="Move down">↓</button>
        <button type="button" onclick={() => {
          const slot = (['representative_product_1','representative_product_2','representative_product_3'] as const)[i]
          // compact after removal
          const vals = [formData.representative_product_1, formData.representative_product_2, formData.representative_product_3]
          vals.splice(i, 1)
          while (vals.length < 3) vals.push('')
          formData.representative_product_1 = vals[0]; formData.representative_product_2 = vals[1]; formData.representative_product_3 = vals[2]
        }} class="text-red-400 hover:text-red-600" aria-label="Remove">×</button>
      </div>
    {/each}

    <!-- Add slot (only if < 3 selected) -->
    {#if selectedSlots.filter(Boolean).length < 3}
      <Combobox.Root
        type="single"
        items={availableProducts.map(p => ({ value: p.id, label: p.name }))}
        onValueChange={(id) => { if (id) addProduct(id) }}
      >
        <div class="relative">
          <Combobox.Input
            class="w-full rounded border border-gray-300 px-3 py-2 text-sm focus:border-green-500 focus:outline-none"
            placeholder={t('settings.searchProductPlaceholder')}
            bind:value={productSearch}
            oninput={(e) => { productSearch = e.currentTarget.value }}
          />
          <Combobox.Portal>
            <Combobox.Content
              class="z-[1000] max-h-64 w-[var(--bits-combobox-anchor-width)] overflow-hidden rounded border border-gray-200 bg-white py-1 shadow-lg"
              sideOffset={4}
            >
              <Combobox.Viewport class="max-h-60 overflow-y-auto">
                {#each availableProducts.slice(0, 50) as p (p.id)}
                  <Combobox.Item
                    value={p.id}
                    label={p.name}
                    class="flex cursor-pointer items-center px-3 py-1.5 text-sm text-gray-700 data-highlighted:bg-green-50 data-highlighted:text-green-900"
                  >{p.name}</Combobox.Item>
                {:else}
                  <div class="px-3 py-2 text-xs italic text-gray-400">{t('common.noResults')}</div>
                {/each}
              </Combobox.Viewport>
            </Combobox.Content>
          </Combobox.Portal>
        </div>
      </Combobox.Root>
    {/if}
  </div>
  ```
- **MIRROR**: COMBOBOX_PATTERN, SETTINGS_FRONTEND_PATTERN
- **GOTCHA**: `Combobox.Root onValueChange` fires with the selected value — use it to add then reset the input; don't bind `value` to a persistent state or the previously-selected item will appear pre-selected on next open
- **IMPORTS**: `import { Combobox } from 'bits-ui'` — already a project dep; `import type { Product } from '$lib/types/models'`
- **VALIDATE**: `bun run check` in `web/admin/`; visually confirm in dev server: select 3 products, reorder, save, reload page — slots persist

---

## i18n Keys to Add

Add to all locale files in `web/admin/src/lib/i18n/locales/`:

```json
"settings.representativeProducts": "Representative Products",
"settings.representativeProductsHint": "Select up to 3 products to feature on dure.one",
"settings.searchProductPlaceholder": "Search products…"
```

---

## Validation Commands

```bash
# Backend
go build ./...
go test ./internal/queries/... -count=1 -run TestSellerinfo

# Frontend
cd web/admin && bun run check
```

---

## Acceptance Criteria
- [ ] Admin can search and pick up to 3 products in sellerinfo settings
- [ ] Slots persist across page reload
- [ ] ↑/↓ changes display order; order saved correctly
- [ ] Public `/api/sellerinfo` returns `representative_products` array (IDs, ordered, no empty strings)
- [ ] No type errors, build passes

## Risks
| Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|
| `GET /api/_/products` with no filters returns too many products | Low | UI slow | Limit 200 on fetch; search filters client-side |
| Product deleted after being saved as rep product | Medium | Stale ID shown | Public API returns IDs; consumer resolves names, can handle 404 |

## Notes
- DB storage: settings key-value rows, no migration needed (string fields stored generically)
- The user provided `Command` (bits-ui) docs; `Combobox` (also bits-ui) is already used in the codebase and fits better for a search-to-select flow; this plan uses Combobox
- Public API exposes IDs only; dure.one would call the product endpoint to resolve names — keeping API simple
