<script lang="ts">
  import { untrack } from 'svelte'
  import type { ScheduleConfig } from '$lib/types/models'
  import PostcodeInput from './PostcodeInput.svelte'
  import SmallorderDialog from './SmallorderDialog.svelte'
  import type { SmallorderItem } from './SmallorderDialog.svelte'
  import { translate } from '$lib/i18n'
  import { formatScheduleDate } from '$lib/utils/formatDate'
  import { evalFormula } from '$lib/utils/cart'

  let t = $derived($translate)

  const KRP_TYPE_LABELS: Record<string, string> = {
    KRP_COURIER: '늘찬배달업',
    KRP_DEVELOP: '소프트웨어개발',
    KRP_FOOD: '요식업',
    KRP_FREIGHT: '화물업',
    KRP_LODGING: '숙박업',
    KRP_MOVING: '이사업',
    KRP_TAXI: '택시업',
  }

  interface Props {
    config: ScheduleConfig
    productSlug?: string
    productLabel?: string
    basePrice?: number
    onchange: (data: Record<string, unknown>) => void
  }

  let { config, productLabel, basePrice, onchange }: Props = $props()

  function recomputeFormulas(d: Record<string, unknown>): Record<string, unknown> {
    const result = { ...d }
    for (const f of config.fields) {
      if (f.type === 'formula' && f.default_value) {
        const vars: Record<string, number> = { price: basePrice ?? 0 }
        for (const nf of config.fields) {
          if (nf.type === 'number') vars[nf.key] = Number(result[nf.key] ?? 0)
        }
        const computed = evalFormula(f.default_value, vars)
        console.log('[ScheduleForm] formula recompute', { field: f.key, expr: f.default_value, vars, result: computed, basePrice })
        result[f.key] = computed
      }
    }
    return result
  }

  let data = $state<Record<string, unknown>>({})
  let openSmallorderField = $state('')

  // Visible (customer-facing) fields only
  const visibleFields = $derived((config.fields ?? []).filter((f) => !f.hide_from_customer))

  // Seed field defaults using default_value from config
  $effect(() => {
    const seed: Record<string, unknown> = {}
    for (const f of visibleFields) {
      if (!(f.key in data)) seed[f.key] = f.type === 'formula' ? 0 : (f.default_value ?? '')
    }
    if (Object.keys(seed).length > 0) {
      const seeded = recomputeFormulas({ ...data, ...seed })
      console.log('[ScheduleForm] SEED', { basePrice, seed, seeded })
      data = seeded
      onchange(data)
    }
  })

  // Auto-fill product-role fields from product name + variant selection
  $effect(() => {
    if (!productLabel) return
    const productFields = (config.fields ?? []).filter((f) => f.role === 'product')
    if (!productFields.length) return
    const updates: Record<string, unknown> = {}
    for (const f of productFields) updates[f.key] = productLabel
    untrack(() => {
      data = { ...data, ...updates }
      onchange(data)
    })
  })

  function update(key: string, value: unknown) {
    const updated = recomputeFormulas({ ...data, [key]: value })
    console.log('[ScheduleForm] UPDATE', { key, value, basePrice, result: updated })
    data = updated
    onchange(data)
  }

  function handleSmallorderConfirm(key: string, items: SmallorderItem[]) {
    update(key, items)
    openSmallorderField = ''
  }
</script>

<div class="mt-4 border-4 border-black p-4">
  <p class="mb-3 text-sm font-black uppercase tracking-wider">
    {#if config.krp_type && KRP_TYPE_LABELS[config.krp_type]}{KRP_TYPE_LABELS[config.krp_type]} · {/if}{t('product.scheduleTitle')}
  </p>

  {#each visibleFields as field (field.key)}
    <div class="mb-3">
      <label class="mb-1 block text-sm font-black uppercase tracking-wider" for="sf-{field.key}">
        {field.label}{#if field.required && field.role !== 'product'}<span class="ml-1 text-red-500">*</span>{/if}
      </label>
      {#if field.role === 'product'}
        <input
          id="sf-{field.key}"
          type="text"
          class="w-full border-4 border-black bg-gray-100 px-3 py-2 text-sm text-gray-500"
          value={String(data[field.key] ?? '')}
          readonly
        />
      {:else if field.role === 'address'}
        <PostcodeInput
          value={String(data[field.key] ?? (field.default_value ?? ''))}
          onselect={(addr) => update(field.key, addr)}
        />
      {:else if field.role === 'smallorder'}
        {@const sel = data[field.key]}
        <button
          id="sf-{field.key}"
          type="button"
          class="w-full border-4 border-black bg-white px-3 py-2 text-left text-sm font-black"
          onclick={() => { openSmallorderField = field.key }}
        >
          {#if Array.isArray(sel) && sel.length > 0}
            {@const subtotal = (sel as SmallorderItem[]).reduce((s, x) => s + x.unit_price * x.quantity, 0)}
            {(sel as SmallorderItem[]).map((x) => `${x.product_name} × ${x.quantity}`).join(', ')}
            {#if subtotal > 0}
              <span class="ml-2 opacity-70">(+{subtotal.toLocaleString()})</span>
            {/if}
          {:else if sel && typeof sel === 'object' && 'product_name' in sel}
            {(sel as SmallorderItem).product_name} × {(sel as SmallorderItem).quantity}
          {:else}
            {t('product.smallorderSelect')}
          {/if}
        </button>
        <SmallorderDialog
          open={openSmallorderField === field.key}
          sourceCategoryId={field.source_category_id ?? ''}
          onconfirm={(item) => handleSmallorderConfirm(field.key, item)}
          onclose={() => { openSmallorderField = '' }}
        />
      {:else if field.type === 'datetime'}
        <input
          id="sf-{field.key}"
          type="datetime-local"
          class="w-full border-4 border-black bg-white px-3 py-2 text-sm"
          value={String(data[field.key] ?? '')}
          oninput={(e) => update(field.key, (e.target as HTMLInputElement).value)}
          required={field.required}
        />
        {#if data[field.key]}
          <p class="mt-1 text-xs text-gray-500">{formatScheduleDate(data[field.key], 'datetime')}</p>
        {/if}
      {:else if field.type === 'number'}
        <input
          id="sf-{field.key}"
          type="number"
          class="w-full border-4 border-black bg-white px-3 py-2 text-sm"
          value={String(data[field.key] ?? '')}
          oninput={(e) => update(field.key, (e.target as HTMLInputElement).value)}
          required={field.required}
        />
      {:else if field.type === 'formula'}
        <div class="w-full border-4 border-black bg-gray-50 px-3 py-2 text-sm font-black tabular-nums">
          {typeof data[field.key] === 'number' && (data[field.key] as number) !== 0
            ? (data[field.key] as number).toLocaleString(undefined, { maximumFractionDigits: 4 })
            : '—'}
        </div>
      {:else}
        <input
          id="sf-{field.key}"
          type="text"
          class="w-full border-4 border-black bg-white px-3 py-2 text-sm"
          value={String(data[field.key] ?? '')}
          oninput={(e) => update(field.key, (e.target as HTMLInputElement).value)}
          required={field.required}
          placeholder={field.type === 'duration' ? t('product.scheduleDurationPlaceholder') : ''}
        />
      {/if}
    </div>
  {/each}

  <!-- DEBUG: remove after diagnosis -->
  <details class="mt-3 border-2 border-dashed border-orange-400 p-2 text-xs">
    <summary class="cursor-pointer font-black text-orange-600">DEBUG: schedule state</summary>
    <div class="mt-1 space-y-1 font-mono text-orange-800 break-all">
      <div>basePrice: <strong>{basePrice ?? 'undefined'}</strong></div>
      {#each config.fields.filter(f => f.type === 'formula') as f (f.key)}
        <div>formula[{f.key}] expr="{f.default_value}" → value=<strong>{data[f.key] ?? 'undefined'}</strong></div>
      {/each}
      <div>data: {JSON.stringify(data)}</div>
    </div>
  </details>
</div>
