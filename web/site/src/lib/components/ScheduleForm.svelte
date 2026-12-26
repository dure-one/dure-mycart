<script lang="ts">
  import type { ScheduleConfig, ProductSlot } from '$lib/types/models'
  import { apiGet } from '$lib/utils/api'
  import { translate } from '$lib/i18n'

  let t = $derived($translate)

  interface Props {
    config: ScheduleConfig
    productSlug?: string
    onchange: (data: Record<string, unknown>) => void
  }

  let { config, productSlug, onchange }: Props = $props()

  let data = $state<Record<string, unknown>>({})
  let availableSlots = $state<ProductSlot[]>([])
  let selectedSlotId = $state('')
  let slotsLoading = $state(false)

  // Visible (customer-facing) fields only
  const visibleFields = $derived((config.fields ?? []).filter((f) => !f.hide_from_customer))

  // Fetch slots when mode is slot and we have a slug
  $effect(() => {
    if (config.mode === 'slot' && productSlug) {
      slotsLoading = true
      apiGet<{ slots: ProductSlot[] }>(`/api/products/${productSlug}/slots`).then((res) => {
        if (res.success && res.result?.slots) {
          availableSlots = res.result.slots
        }
        slotsLoading = false
      }).catch(() => {
        slotsLoading = false
      })
    }
  })

  // Seed field defaults for field-based mode
  $effect(() => {
    if (config.mode === 'slot') return
    const seed: Record<string, unknown> = {}
    for (const f of visibleFields) {
      if (!(f.key in data)) seed[f.key] = ''
    }
    if (Object.keys(seed).length > 0) {
      data = { ...data, ...seed }
    }
  })

  function update(key: string, value: unknown) {
    data = { ...data, [key]: value }
    onchange(data)
  }

  function handleSlotChange(slotId: string) {
    selectedSlotId = slotId
    onchange({ slot_id: slotId })
  }
</script>

<div class="mt-4 rounded-lg border border-gray-200 p-4 dark:border-gray-700">
  <p class="mb-3 font-semibold text-sm">{t('product.scheduleTitle')}</p>

  {#if config.mode === 'slot'}
    {#if slotsLoading}
      <p class="text-sm text-gray-500">{t('product.slotLoading')}</p>
    {:else if availableSlots.length === 0}
      <p class="text-sm text-gray-500">{t('product.slotNoAvailable')}</p>
    {:else}
      <label class="mb-1 block text-sm text-gray-600 dark:text-gray-400" for="slot-select">
        {t('product.slotSelect')}
      </label>
      <select
        id="slot-select"
        class="w-full rounded border border-gray-300 px-3 py-2 text-sm dark:border-gray-600 dark:bg-gray-800"
        value={selectedSlotId}
        onchange={(e) => handleSlotChange((e.target as HTMLSelectElement).value)}
      >
        <option value="">— {t('product.slotSelect')} —</option>
        {#each availableSlots as slot (slot.id)}
          <option value={slot.id}>{slot.start_time} – {slot.end_time} ({t('product.slotCapacity')}: {slot.capacity})</option>
        {/each}
      </select>
    {/if}
  {:else}
    {#each visibleFields as field (field.key)}
      <div class="mb-3">
        <label class="mb-1 block text-sm text-gray-600 dark:text-gray-400" for="sf-{field.key}">
          {field.label}{#if field.required && field.role !== 'product'}<span class="ml-1 text-red-500">*</span>{/if}
        </label>
        {#if field.role === 'product'}
          <!-- Pre-filled from product; readonly info display -->
          <input
            id="sf-{field.key}"
            type="text"
            class="w-full rounded border border-gray-200 bg-gray-100 px-3 py-2 text-sm text-gray-500 dark:border-gray-700 dark:bg-gray-900"
            value={String(data[field.key] ?? '')}
            readonly
          />
        {:else if field.type === 'datetime'}
          <input
            id="sf-{field.key}"
            type="datetime-local"
            class="w-full rounded border border-gray-300 px-3 py-2 text-sm dark:border-gray-600 dark:bg-gray-800"
            value={String(data[field.key] ?? '')}
            oninput={(e) => update(field.key, (e.target as HTMLInputElement).value)}
            required={field.required}
          />
        {:else if field.type === 'number'}
          <input
            id="sf-{field.key}"
            type="number"
            class="w-full rounded border border-gray-300 px-3 py-2 text-sm dark:border-gray-600 dark:bg-gray-800"
            value={String(data[field.key] ?? '')}
            oninput={(e) => update(field.key, (e.target as HTMLInputElement).value)}
            required={field.required}
          />
        {:else}
          <input
            id="sf-{field.key}"
            type="text"
            class="w-full rounded border border-gray-300 px-3 py-2 text-sm dark:border-gray-600 dark:bg-gray-800"
            value={String(data[field.key] ?? '')}
            oninput={(e) => update(field.key, (e.target as HTMLInputElement).value)}
            required={field.required}
            placeholder={field.type === 'duration' ? t('product.scheduleDurationPlaceholder') : ''}
          />
        {/if}
      </div>
    {/each}
  {/if}
</div>
