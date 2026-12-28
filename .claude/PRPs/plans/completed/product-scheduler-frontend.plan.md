# Plan: Product Scheduler Frontend (Admin + Customer)

## Summary
Add schedule config UI to the admin product form and schedule data collection to
the customer product page and checkout. Follows the existing Svelte 5 runes
pattern used by `VariantManager`, `Digital`, `RecordsSection`, and `RemovableRow`.

## User Story
As an admin, I want to configure schedule fields on a product form, so customers
see those fields when adding to cart and the schedule data flows through checkout.

## Problem → Solution
Backend stores `schedule_config` on products and validates `schedule_data` on
cart items, but no UI exposes either. → Admin form gains a schedule section;
customer product page gains a schedule form; checkout forwards schedule_data.

## Metadata
- **Complexity**: Medium
- **Source PRD**: `N/A`
- **PRD Phase**: N/A
- **Estimated Files**: 10–12

---

## UX Design

### Admin — before
```
[ product fields ]
[ variant manager ]
[ quantity ]
[ images ]
[ description ]
[ submit ]
```

### Admin — after
```
[ product fields ]
[ variant manager ]
[ quantity ]
──────────────────────────────
 Schedule Configuration
 Schedule Type:  [ Restaurant/음식점 ▾ ]
 Schedule required: [✓]
 Fields:
   ┌─────────────────┬──────────┬──────────┐
   │ food            │ 시작시간 │ [✓]      │ [×]
   │ prep_time       │ 준비시간 │ [ ]      │ [×]
   └─────────────────┴──────────┴──────────┘
   [ + Add field ]
──────────────────────────────
[ images ]
[ description ]
[ submit ]
```

### Customer — before
```
[ product image + name + price ]
[ add to cart ]
```

### Customer — after (when schedule_config present)
```
[ product image + name + price ]
 📅 Schedule info
 음식 *:       [ _____________ ]
 시작시간 *:   [ datetime picker ]
 준비시간:     [ ___ ]
[ add to cart ]   ← enabled only when required fields filled
```

### Interaction Changes

| Touchpoint | Before | After | Notes |
|---|---|---|---|
| Admin product form | No schedule section | Schedule section under quantity | Collapsible, only shown/saved when non-empty |
| Product page (site) | Add to cart button always present | Schedule form above button when config present | Button disabled until required fields filled |
| Cart page (site) | Quantity only | Shows schedule summary per item | Read-only display |
| Checkout POST | `{id, variant_id, quantity}` | `{id, variant_id, quantity, schedule_data?}` | Added only when non-null |

---

## Mandatory Reading

| Priority | File | Lines | Why |
|---|---|---|---|
| P0 | `web/admin/src/routes/products/ProductForm.svelte` | all | Integration point for schedule section |
| P0 | `web/admin/src/routes/products/productForm.ts` | all | ProductFormData type, prepareSubmitData |
| P0 | `web/admin/src/lib/types/models.ts` | 48–90 | Product interface to extend |
| P0 | `web/site/src/lib/types/models.ts` | 62–105 | Site Product + CartItem to extend |
| P0 | `web/site/src/lib/stores/cart.ts` | all | add() signature to extend |
| P0 | `web/site/src/lib/utils/cart.ts` | all | toggleCartItem signature |
| P0 | `web/site/src/lib/utils/checkout.ts` | 44–55 | products map — add schedule_data |
| P1 | `web/site/src/routes/products/[slug]/+page.svelte` | 1–80 | Product page state + toggleCartItem call |
| P1 | `web/admin/src/routes/products/RecordsSection.svelte` | all | Section pattern to reuse |
| P1 | `web/admin/src/routes/products/RemovableRow.svelte` | all | Row pattern to reuse |
| P1 | `web/admin/src/lib/components/product/Digital.svelte` | 1–50 | Drawer sub-component structure |
| P2 | `web/admin/src/lib/i18n/locales/en.json` | all | Key naming convention |
| P2 | `web/site/src/lib/i18n/locales/en.json` | product section | Key naming for site |

---

## Patterns to Mirror

### SVELTE5_COMPONENT
```svelte
<!-- SOURCE: web/admin/src/lib/components/product/Digital.svelte:1-15 -->
<script lang="ts">
  import { FormInput, FormSelect } from '$lib/components'
  import type { Product } from '$lib/types/models'
  import { translate } from '$lib/i18n'
  let t = $derived($translate)

  interface Props { ... }
  let { foo = $bindable() }: Props = $props()
</script>
```

### RECORDS_SECTION_PATTERN
```svelte
<!-- SOURCE: web/admin/src/routes/products/ProductForm.svelte:229-240 -->
<RecordsSection title={t('products.metadata')} addLabel={t('products.addMetadataRecord')} onadd={addMetadataRecord}>
  {#each formData.metadata || [] as metadata, index (index)}
    <RemovableRow onremove={() => deleteMetadataRecord(index)}>
      ...
    </RemovableRow>
  {/each}
</RecordsSection>
```

### FORM_SECTION_HEADER
```svelte
<!-- SOURCE: web/admin/src/routes/products/ProductForm.svelte:343-345 -->
<hr />
<p class="font-semibold">{t('...')}</p>
```

### FORMSELECT_USAGE
```svelte
<!-- SOURCE: web/admin/src/routes/products/ProductForm.svelte:218-224 -->
<FormSelect
  id="digital_type"
  title={t('products.digitalType')}
  options={['file', 'data', 'api']}
  bind:value={formData.digital.type}
  ico="cube"
/>
```

### SITE_CART_ADD
```ts
// SOURCE: web/site/src/lib/utils/cart.ts:toggleCartItem
export function toggleCartItem(
  product: Product,
  cartItems: CartItem[],
  selectedVariant?: ProductVariant | null,
  quantity: number = 1
): void {
  // ...
  cartStore.add({ ...item })
}
```

### CHECKOUT_PRODUCTS_MAP
```ts
// SOURCE: web/site/src/lib/utils/checkout.ts:47-50
products: cart.map((item) => ({
  id: item.id,
  variant_id: item.variant_id || undefined,
  quantity: item.quantity
}))
```

### I18N_ADMIN_USAGE
```svelte
<!-- SOURCE: ProductForm.svelte throughout -->
let t = $derived($translate)
// Keys: 'products.scheduleConfig', 'products.scheduleType', etc.
t('products.scheduleConfig')
```

---

## Files to Change

| File | Action | Justification |
|---|---|---|
| `web/admin/src/lib/types/models.ts` | UPDATE | Add ScheduleConfig, ScheduleFieldDef interfaces; add to Product |
| `web/admin/src/routes/products/productForm.ts` | UPDATE | Add schedule_config to ProductFormData, emptyProductForm, prepareSubmitData |
| `web/admin/src/lib/components/product/ScheduleConfig.svelte` | CREATE | Schedule section component for admin product form |
| `web/admin/src/routes/products/ProductForm.svelte` | UPDATE | Import and render ScheduleConfig component |
| `web/admin/src/lib/i18n/locales/en.json` | UPDATE | Add schedule i18n keys |
| `web/admin/src/lib/i18n/locales/ko.json` | UPDATE | Add schedule Korean i18n keys |
| `web/site/src/lib/types/models.ts` | UPDATE | Add ScheduleConfig, ScheduleFieldDef; add to Product; add schedule_data to CartItem |
| `web/site/src/lib/stores/cart.ts` | UPDATE | CartItem add() to carry schedule_data |
| `web/site/src/lib/utils/cart.ts` | UPDATE | toggleCartItem accepts scheduleData param |
| `web/site/src/lib/components/ScheduleForm.svelte` | CREATE | Customer-facing schedule field form |
| `web/site/src/routes/products/[slug]/+page.svelte` | UPDATE | Add schedule form state + pass schedule_data |
| `web/site/src/lib/utils/checkout.ts` | UPDATE | Include schedule_data in cart products POST |
| `web/site/src/lib/i18n/locales/en.json` | UPDATE | Add product.schedule* i18n keys |
| `web/site/src/lib/i18n/locales/ko.json` | UPDATE | Add Korean schedule i18n keys |

## NOT Building
- Slot availability display/selection (Phase 2)
- Schedule data shown in cart item detail beyond text summary
- Per-field type validation on client (datetime picker, number min/max)
- Schedule data in admin cart view
- Other locale files beyond en + ko (follow the same key structure)

---

## Step-by-Step Tasks

### Task 1: Admin types — ScheduleConfig interfaces
- **ACTION**: Update `web/admin/src/lib/types/models.ts`
- **IMPLEMENT**:
```ts
// Add after the last import or before Product interface

export interface ScheduleFieldDef {
  key: string
  label: string    // Korean label shown to customer
  type: 'text' | 'datetime' | 'duration' | 'number'
  required: boolean
}

export interface ScheduleConfig {
  krp_type: string
  mode: 'slot' | 'product'
  required: boolean
  fields: ScheduleFieldDef[]
}
```
Add to `Product` interface:
```ts
  schedule_config?: ScheduleConfig | null
```
- **MIRROR**: SVELTE5_COMPONENT (import patterns)
- **GOTCHA**: `ScheduleConfig | null` needed because emptyProductForm sets it to `null` and JSON returns `null` for unset products.
- **VALIDATE**: `cd web/admin && bun run check` — zero type errors

### Task 2: Admin productForm.ts — add schedule_config to form type
- **ACTION**: Update `web/admin/src/routes/products/productForm.ts`
- **IMPLEMENT**:

Add to `ProductFormData`:
```ts
  schedule_config?: ScheduleConfig | null
```

Add to `emptyProductForm()` return:
```ts
    schedule_config: null,
```

Update `prepareSubmitData()` — `schedule_config` already passes through via `...formData` spread. No extra line needed unless it needs cleaning (it doesn't — it's already a plain object by this point).

Add import at top of file:
```ts
import type { Product, ProductOption, ProductVariant, ProductAttribute, ScheduleConfig } from '$lib/types/models'
```
- **MIRROR**: SVELTE5_COMPONENT
- **GOTCHA**: `emptyProductForm` is what populates the form for a new product, and also for editing (`productToFormData`). Check `productToFormData` — if it exists, add `schedule_config: product.schedule_config ?? null` there too.
- **VALIDATE**: `cd web/admin && bun run check`

### Task 3: Admin ScheduleConfig.svelte — schedule section component
- **ACTION**: Create `web/admin/src/lib/components/product/ScheduleConfig.svelte`
- **IMPLEMENT**:
```svelte
<script lang="ts">
  import { FormInput, FormSelect } from '$lib/components'
  import RemovableRow from '$lib/../../../routes/products/RemovableRow.svelte'
  import type { ScheduleConfig, ScheduleFieldDef } from '$lib/types/models'
  import { translate } from '$lib/i18n'

  let t = $derived($translate)

  const SCHEDULE_TYPES: Array<{ value: string; label: string }> = [
    { value: 'KRP_COURIER',    label: 'Courier / 늘찬배달업' },
    { value: 'KRP_DEVELOP',    label: 'Developer / 소프트웨어개발업' },
    { value: 'KRP_FOOD',       label: 'Restaurant / 음식점' },
    { value: 'KRP_FREIGHT',    label: 'Freight / 화물업' },
    { value: 'KRP_LODGING',    label: 'Lodging / 숙박업' },
    { value: 'KRP_MOVING',     label: 'Moving / 포장이사' },
    { value: 'KRP_TAXI',       label: 'Taxi / 택시업' },
  ]
  const FIELD_TYPES = ['text', 'datetime', 'duration', 'number']

  interface Props {
    value: ScheduleConfig | null | undefined
    onchange: (cfg: ScheduleConfig | null) => void
  }

  let { value, onchange }: Props = $props()

  // Local mutable copy
  let cfg = $state<ScheduleConfig>(
    value ?? { krp_type: '', mode: 'slot', required: false, fields: [] }
  )
  let enabled = $state(value != null && value.krp_type !== '')

  function toggle() {
    enabled = !enabled
    if (!enabled) {
      onchange(null)
    } else {
      onchange(cfg)
    }
  }

  function emit() {
    if (enabled) onchange({ ...cfg, fields: [...cfg.fields] })
  }

  function addField() {
    cfg.fields = [...cfg.fields, { key: '', label: '', type: 'text', required: false }]
    emit()
  }

  function removeField(i: number) {
    cfg.fields = cfg.fields.filter((_, idx) => idx !== i)
    emit()
  }
</script>

<hr />
<div class="flex items-center gap-3">
  <p class="font-semibold">{t('products.scheduleConfig')}</p>
  <label class="flex items-center gap-1 text-sm text-zinc-600 dark:text-zinc-400 cursor-pointer">
    <input type="checkbox" bind:checked={enabled} onchange={toggle} />
    {t('products.scheduleEnable')}
  </label>
</div>

{#if enabled}
  <div class="space-y-3 mt-2">
    <div class="flex gap-3 flex-wrap">
      <div>
        <label class="block text-xs font-medium text-zinc-600 dark:text-zinc-400 mb-1" for="schedule_krp_type">{t('products.scheduleType')}</label>
        <select id="schedule_krp_type" bind:value={cfg.krp_type} oninput={emit}
          class="rounded border border-zinc-300 dark:border-zinc-600 bg-transparent px-3 py-2 text-sm focus:outline-none">
          <option value="">—</option>
          {#each SCHEDULE_TYPES as opt}
            <option value={opt.value}>{opt.label}</option>
          {/each}
        </select>
      </div>
      <FormSelect
        id="schedule_mode"
        title={t('products.scheduleMode')}
        options={['slot', 'product']}
        bind:value={cfg.mode}
        oninput={emit}
        ico="clock"
      />
      <label class="flex items-center gap-2 text-sm mt-6 cursor-pointer">
        <input type="checkbox" bind:checked={cfg.required} onchange={emit} />
        {t('products.scheduleRequired')}
      </label>
    </div>

    {#each cfg.fields as field, i (i)}
      <RemovableRow onremove={() => removeField(i)}>
        <div class="flex gap-2 flex-wrap grow">
          <FormInput id="sf-key-{i}" title={t('products.scheduleFieldKey')} bind:value={field.key} oninput={emit} />
          <FormInput id="sf-label-{i}" title={t('products.scheduleFieldLabel')} bind:value={field.label} oninput={emit} />
          <FormSelect id="sf-type-{i}" title={t('products.scheduleFieldType')} options={FIELD_TYPES} bind:value={field.type} oninput={emit} />
          <label class="flex items-center gap-1 text-sm mt-6 cursor-pointer">
            <input type="checkbox" bind:checked={field.required} onchange={emit} />
            {t('products.scheduleFieldRequired')}
          </label>
        </div>
      </RemovableRow>
    {/each}

    <div class="flex justify-end">
      <button type="button" class="shrink-0 rounded-lg bg-gray-200 p-2 text-sm font-medium text-gray-700" onclick={addField}>
        {t('products.scheduleAddField')}
      </button>
    </div>
  </div>
{/if}
```
- **MIRROR**: RECORDS_SECTION_PATTERN, FORM_SECTION_HEADER, FORMSELECT_USAGE, SVELTE5_COMPONENT
- **GOTCHA**: `RemovableRow` lives in `routes/products/`, not `lib/components/`. Use relative import path `../../routes/products/RemovableRow.svelte` from `lib/components/product/`. Check the exact relative path from the new file's location.
  - New file: `web/admin/src/lib/components/product/ScheduleConfig.svelte`
  - RemovableRow: `web/admin/src/routes/products/RemovableRow.svelte`
  - Relative: `../../../routes/products/RemovableRow.svelte`
- **VALIDATE**: `cd web/admin && bun run check`

### Task 4: Admin ProductForm.svelte — integrate schedule section
- **ACTION**: Update `web/admin/src/routes/products/ProductForm.svelte`
- **IMPLEMENT**:

Add import near the top of the `<script>`:
```ts
import ScheduleConfig from '$lib/components/product/ScheduleConfig.svelte'
```

Add handler function in script:
```ts
function handleScheduleChange(cfg: import('$lib/types/models').ScheduleConfig | null) {
  formData.schedule_config = cfg
}
```

Add after the quantity `FormInput` block (before the `{#if mode === 'edit' && product}` images section), i.e. after the closing `{/if}` of the `{#if !formData.has_variants}` block:
```svelte
<ScheduleConfig value={formData.schedule_config} onchange={handleScheduleChange} />
```
- **MIRROR**: FORM_SECTION_HEADER, RECORDS_SECTION_PATTERN
- **GOTCHA**: The import in the script must match the type annotation. Use `ScheduleConfig` from types (already imported as a type via the component import); for the handler param, can use `import('$lib/types/models').ScheduleConfig` or add it to the existing type import block.
- **VALIDATE**: `cd web/admin && bun run check && bun run build`

### Task 5: Admin i18n — en.json and ko.json
- **ACTION**: Update `web/admin/src/lib/i18n/locales/en.json` and `ko.json`
- **IMPLEMENT**: Add under the `"products"` key:
```json
"scheduleConfig": "Schedule Configuration",
"scheduleEnable": "Enable",
"scheduleType": "Schedule Type",
"scheduleMode": "Schedule mode",
"scheduleRequired": "Mandatory at checkout",
"scheduleFieldKey": "Field key",
"scheduleFieldLabel": "Label (ko)",
"scheduleFieldType": "Type",
"scheduleFieldRequired": "Required",
"scheduleAddField": "+ Add field"
```

Korean (`ko.json`):
```json
"scheduleConfig": "일정 설정",
"scheduleEnable": "활성화",
"scheduleType": "일정 유형",
"scheduleMode": "일정 모드",
"scheduleRequired": "주문 시 필수",
"scheduleFieldKey": "필드 키",
"scheduleFieldLabel": "레이블",
"scheduleFieldType": "유형",
"scheduleFieldRequired": "필수",
"scheduleAddField": "+ 필드 추가"
```
- **GOTCHA**: JSON — no trailing comma on last key in object. Add entries before the closing `}` of the `products` object.
- **VALIDATE**: `cd web/admin && bun run check`

### Task 6: Site types — add ScheduleConfig, extend Product and CartItem
- **ACTION**: Update `web/site/src/lib/types/models.ts`
- **IMPLEMENT**: Add after `ProductVariant` interface:
```ts
export interface ScheduleFieldDef {
  key: string
  label: string
  type: 'text' | 'datetime' | 'duration' | 'number'
  required: boolean
}

export interface ScheduleConfig {
  krp_type: string
  mode: 'slot' | 'product'
  required: boolean
  fields: ScheduleFieldDef[]
}
```

Add to `Product`:
```ts
  schedule_config?: ScheduleConfig | null
```

Add to `CartItem`:
```ts
  schedule_data?: Record<string, string> | null
```
- **MIRROR**: SVELTE5_COMPONENT
- **GOTCHA**: Site `Product` interface is at line 62. `CartItem` is at ~line 87.
- **VALIDATE**: `cd web/site && bun run check`

### Task 7: Site cart store — carry schedule_data
- **ACTION**: Update `web/site/src/lib/stores/cart.ts`
- **IMPLEMENT**: The `add` function signature — read the current `add` signature. `CartItem` now has `schedule_data?`, so `add` already accepts it via the `item: CartItem` param. No signature change needed. But `addVariant` and similar helpers may reconstruct the item without schedule_data — check and preserve it.

The `toggleCartItem` util constructs the CartItem for `cartStore.add`. That's where `schedule_data` gets passed. No change to the store itself is needed unless `add` strips unknown keys.

Verify by reading the current `add` body — if it spreads `item` directly, it already carries `schedule_data`. If it picks fields explicitly, add `schedule_data: item.schedule_data`.
- **GOTCHA**: Read `cart.ts` `add` method body fully before editing. The existing code uses spread (`...item`) in some places and explicit picks in others.
- **VALIDATE**: `cd web/site && bun run check`

### Task 8: Site cart utils — toggleCartItem accepts scheduleData
- **ACTION**: Update `web/site/src/lib/utils/cart.ts`
- **IMPLEMENT**: Add `scheduleData` optional parameter:
```ts
export function toggleCartItem(
  product: Product,
  cartItems: CartItem[],
  selectedVariant?: ProductVariant | null,
  quantity: number = 1,
  scheduleData?: Record<string, string> | null
): void {
```
When calling `cartStore.add`, include:
```ts
cartStore.add({
  ...existingItem,
  schedule_data: scheduleData ?? undefined,
})
```
- **MIRROR**: SITE_CART_ADD
- **GOTCHA**: Read the full current toggleCartItem body. The add call constructs a new item object; add `schedule_data: scheduleData ?? undefined` to that construction. When removing (inCart path), no change needed.
- **VALIDATE**: `cd web/site && bun run check`

### Task 9: Site ScheduleForm.svelte — customer schedule form component
- **ACTION**: Create `web/site/src/lib/components/ScheduleForm.svelte`
- **IMPLEMENT**:
```svelte
<script lang="ts">
  import { translate } from '$lib/i18n'
  import type { ScheduleConfig } from '$lib/types/models'

  let t = $derived($translate)

  interface Props {
    config: ScheduleConfig
    value: Record<string, string>
    onchange: (data: Record<string, string>) => void
  }

  let { config, value, onchange }: Props = $props()

  function handleInput(key: string, v: string) {
    onchange({ ...value, [key]: v })
  }

  function isValid(): boolean {
    return config.fields.every(
      (f) => !f.required || (value[f.key] ?? '').trim() !== ''
    )
  }

  export { isValid }
</script>

<div class="mt-4 space-y-3 rounded-lg border border-zinc-200 dark:border-zinc-700 p-4">
  <p class="font-semibold text-sm">{t('product.scheduleInfo')}</p>
  {#each config.fields as field}
    <div>
      <label class="block text-xs text-zinc-600 dark:text-zinc-400 mb-1">
        {field.label}{#if field.required}<span class="text-red-500 ml-1">*</span>{/if}
      </label>
      {#if field.type === 'datetime'}
        <input
          type="datetime-local"
          value={value[field.key] ?? ''}
          oninput={(e) => handleInput(field.key, (e.currentTarget as HTMLInputElement).value)}
          class="w-full rounded border border-zinc-300 dark:border-zinc-600 bg-transparent px-3 py-2 text-sm focus:outline-none focus:ring-1 focus:ring-black dark:focus:ring-white"
          required={field.required}
        />
      {:else if field.type === 'number'}
        <input
          type="number"
          min="0"
          value={value[field.key] ?? ''}
          oninput={(e) => handleInput(field.key, (e.currentTarget as HTMLInputElement).value)}
          class="w-full rounded border border-zinc-300 dark:border-zinc-600 bg-transparent px-3 py-2 text-sm focus:outline-none focus:ring-1 focus:ring-black dark:focus:ring-white"
          required={field.required}
        />
      {:else}
        <input
          type="text"
          value={value[field.key] ?? ''}
          oninput={(e) => handleInput(field.key, (e.currentTarget as HTMLInputElement).value)}
          class="w-full rounded border border-zinc-300 dark:border-zinc-600 bg-transparent px-3 py-2 text-sm focus:outline-none focus:ring-1 focus:ring-black dark:focus:ring-white"
          required={field.required}
        />
      {/if}
    </div>
  {/each}
</div>
```
- **MIRROR**: SVELTE5_COMPONENT
- **GOTCHA**: `export { isValid }` — in Svelte 5, exported functions from `<script>` become part of the component's bind interface. The parent will call `scheduleForm.isValid()` via a bind ref, OR the parent can use a `$derived` to check validity itself. Prefer the simpler approach: expose `valid` as a reactive prop instead.

  Simpler — replace `isValid` export with:
  ```ts
  let valid = $derived(
    config.fields.every((f) => !f.required || (value[f.key] ?? '').trim() !== '')
  )
  ```
  And in Props:
  ```ts
  interface Props {
    config: ScheduleConfig
    value: Record<string, string>
    onchange: (data: Record<string, string>) => void
    onvalidchange?: (valid: boolean) => void
  }
  ```
  Use `$effect` to call `onvalidchange(valid)` when it changes.

- **VALIDATE**: `cd web/site && bun run check`

### Task 10: Site product page — integrate ScheduleForm
- **ACTION**: Update `web/site/src/routes/products/[slug]/+page.svelte`
- **IMPLEMENT**:

Add import at top of `<script>`:
```ts
import ScheduleForm from '$lib/components/ScheduleForm.svelte'
```

Add state variables:
```ts
let scheduleData = $state<Record<string, string>>({})
let scheduleValid = $state(true)  // true when no config or all required fields filled

$effect(() => {
  const cfg = product?.schedule_config
  if (!cfg || !cfg.required) {
    scheduleValid = true
  }
})
```

Update `toggleCartItem` call (find the existing call in the template or script):
```ts
toggleCartItem(product!, $cartStore, selectedVariant, selectedQuantity,
  product!.schedule_config ? scheduleData : null)
```

Disable the add-to-cart button when schedule is required but not valid:
In the `ProductCartButton` or the `disabled` prop, add:
```ts
let cartButtonDisabled = $derived(!inCart && product?.schedule_config?.required === true && !scheduleValid)
```

In template, add ScheduleForm above the cart button section (find `ProductCartButton` usage):
```svelte
{#if product?.schedule_config && product.schedule_config.krp_type}
  <ScheduleForm
    config={product.schedule_config}
    value={scheduleData}
    onchange={(d) => { scheduleData = d }}
    onvalidchange={(v) => { scheduleValid = v }}
  />
{/if}
```
- **MIRROR**: SVELTE5_COMPONENT, SITE_CART_ADD
- **GOTCHA**: The product page is 325 lines. Find the exact lines where `toggleCartItem` is called and where `ProductCartButton` is rendered. Read the template section of the file (lines 150–325) before editing.
- **VALIDATE**: `cd web/site && bun run check`

### Task 11: Site checkout.ts — forward schedule_data
- **ACTION**: Update `web/site/src/lib/utils/checkout.ts`
- **IMPLEMENT**: Both `cart.map` occurrences (lines 47 and 112 approximately) need the same change:
```ts
products: cart.map((item) => ({
  id: item.id,
  variant_id: item.variant_id || undefined,
  quantity: item.quantity,
  ...(item.schedule_data ? { schedule_data: item.schedule_data } : {})
}))
```
- **MIRROR**: CHECKOUT_PRODUCTS_MAP
- **GOTCHA**: There are two places — one for the standard payment flow and one for the PortOne flow. Update both. `grep -n "products: cart.map" web/site/src/lib/utils/checkout.ts` to find exact lines.
- **VALIDATE**: `cd web/site && bun run check`

### Task 12: Site i18n — add schedule keys
- **ACTION**: Update `web/site/src/lib/i18n/locales/en.json` and `ko.json`
- **IMPLEMENT**: Add under `"product"` key:
```json
"scheduleInfo": "Schedule info",
"scheduleRequired": "* Required"
```
Korean:
```json
"scheduleInfo": "일정 정보",
"scheduleRequired": "* 필수"
```
- **VALIDATE**: `cd web/site && bun run check`

---

## Testing Strategy

### Unit Tests (bun test / vitest)

| Test | Input | Expected Output | Edge Case? |
|---|---|---|---|
| toggleCartItem with scheduleData | product with schedule_config, scheduleData filled | CartItem.schedule_data set | no |
| toggleCartItem without scheduleData | product without schedule_config | CartItem.schedule_data undefined | no |
| checkout products map | CartItem with schedule_data | POST body includes schedule_data | no |
| checkout products map | CartItem without schedule_data | POST body no schedule_data key | yes |

### Edge Cases Checklist
- [ ] Product with `schedule_config: null` — no schedule form shown, no schedule_data in cart
- [ ] Product with `schedule_config.required: false` — form shown but button not blocked
- [ ] Admin saves product with no schedule (enabled checkbox off) — sends `schedule_config: null`
- [ ] Cart item from before schedule feature (no schedule_data) — checkout still works (spread adds nothing)

---

## Validation Commands

### Admin type check
```bash
cd web/admin && bun run check
```
EXPECT: Zero type errors

### Admin build
```bash
cd web/admin && bun run build
```
EXPECT: Build succeeds

### Site type check
```bash
cd web/site && bun run check
```
EXPECT: Zero type errors

### Site build
```bash
cd web/site && bun run build
```
EXPECT: Build succeeds

### Full Go build (regression)
```bash
go build ./...
```
EXPECT: Zero errors

### Manual Validation (admin)
- [ ] Open admin → Products → Edit a product
- [ ] Scroll past quantity — schedule section visible
- [ ] Enable checkbox → section expands, pick Restaurant/음식점 (KRP_FOOD)
- [ ] Verify default Restaurant/음식점 fields NOT auto-populated (admin fills manually — no auto-seed in this phase)
- [ ] Add a field manually, save → GET product → schedule_config present in response

### Manual Validation (site)
- [ ] Open product page for a product with `schedule_config`
- [ ] Schedule form appears above "Add to Cart" button
- [ ] Required fields empty → button disabled (or submit blocked)
- [ ] Fill required fields → button enabled
- [ ] Add to cart → cart item in localStorage has `schedule_data`
- [ ] Proceed to checkout → POST body includes `schedule_data` for that item

---

## Acceptance Criteria
- [ ] Admin can enable/disable schedule config on a product
- [ ] Admin can pick KRP type, mode, required flag, and define fields
- [ ] Schedule config is saved and returned from the API
- [ ] Customer sees schedule form on product page when config is set
- [ ] Required fields block the cart button
- [ ] schedule_data stored in cart (localStorage)
- [ ] checkout POST includes schedule_data
- [ ] No regressions on products without schedule_config
- [ ] All type checks pass

## Risks

| Risk | Likelihood | Impact | Mitigation |
|---|---|---|---|
| `bun run check` fails on Svelte 5 component exports | Medium | Medium | Use `onvalidchange` callback pattern instead of `export { isValid }` |
| RemovableRow relative import path wrong | Medium | Low | Verify exact path from `lib/components/product/` to `routes/products/` before writing |
| Two checkout map locations diverge | Low | High | Grep both occurrences, update both |
| Old CartItem in localStorage missing schedule_data | Low | None | Undefined spreads to nothing; `?.` guards the lookup |

## Notes
- KRP type defaults are defined in `internal/models/schedule.go` (`DefaultScheduleFields`). An optional convenience in the ScheduleConfig component: when the KRP type select changes, offer to auto-populate the fields array from a client-side copy of the same defaults. This is a nice-to-have, not required.
- The site `Product` type does not include `category_system_id` or `custom_category_id` — these are admin-only. `schedule_config` is a public field (returned by the public product detail API), so adding it to the site type is correct.
- Phase 2 adds slot selection UI on the customer side; for now the customer-supplied datetime in `start_time` is free-form.
