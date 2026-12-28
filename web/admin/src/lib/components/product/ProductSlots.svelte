<script lang="ts">
  import { apiGet, apiPost, apiDelete } from '$lib/utils/api'
  import { showMessage } from '$lib/utils'
  import type { ProductSlot } from '$lib/types/models'
  import { translate } from '$lib/i18n'

  let t = $derived($translate)

  interface Props {
    productId: string
  }

  let { productId }: Props = $props()

  let slots = $state<ProductSlot[]>([])
  let newSlot = $state({ start_time: '', end_time: '', capacity: 1 })
  let adding = $state(false)

  $effect(() => {
    void productId
    loadSlots()
  })

  async function loadSlots() {
    const res = await apiGet<{ slots: ProductSlot[] }>(`/api/_/products/${productId}/slots`)
    if (res.success && res.result?.slots) {
      slots = res.result.slots
    }
  }

  async function handleAdd() {
    if (!newSlot.start_time || !newSlot.end_time) return
    const res = await apiPost(`/api/_/products/${productId}/slots`, {
      start_time: newSlot.start_time,
      end_time: newSlot.end_time,
      capacity: Number(newSlot.capacity) || 1,
    })
    if (res.success) {
      showMessage(t('products.slotAdded'), 'connextSuccess')
      newSlot = { start_time: '', end_time: '', capacity: 1 }
      adding = false
      await loadSlots()
    } else {
      showMessage(res.message || t('products.slotFailedToAdd'), 'connextError')
    }
  }

  async function handleDelete(slotId: string) {
    const res = await apiDelete(`/api/_/products/${productId}/slots/${slotId}`)
    if (res.success) {
      showMessage(t('products.slotDeleted'), 'connextSuccess')
      slots = slots.filter((s) => s.id !== slotId)
    } else {
      showMessage(res.message || t('products.slotFailedToDelete'), 'connextError')
    }
  }
</script>

<hr />
<div class="flex items-center justify-between">
  <p class="font-semibold">{t('products.slots')}</p>
  <button
    type="button"
    class="rounded-lg bg-gray-200 px-3 py-1 text-sm font-medium text-gray-700"
    onclick={() => { adding = !adding }}
  >
    {t('products.slotAdd')}
  </button>
</div>

{#if adding}
  <div class="mt-2 flex flex-wrap gap-2 items-end rounded-lg border border-gray-200 p-3">
    <div class="flex flex-col gap-1 text-sm">
      <label for="slot-start">{t('products.slotStartTime')}</label>
      <input id="slot-start" type="datetime-local" bind:value={newSlot.start_time}
        class="rounded border border-gray-300 px-2 py-1 text-sm dark:border-gray-600 dark:bg-gray-800" />
    </div>
    <div class="flex flex-col gap-1 text-sm">
      <label for="slot-end">{t('products.slotEndTime')}</label>
      <input id="slot-end" type="datetime-local" bind:value={newSlot.end_time}
        class="rounded border border-gray-300 px-2 py-1 text-sm dark:border-gray-600 dark:bg-gray-800" />
    </div>
    <div class="flex flex-col gap-1 text-sm">
      <label for="slot-cap">{t('products.slotCapacity')}</label>
      <input id="slot-cap" type="number" min="1" bind:value={newSlot.capacity}
        class="w-20 rounded border border-gray-300 px-2 py-1 text-sm dark:border-gray-600 dark:bg-gray-800" />
    </div>
    <button
      type="button"
      class="mb-0.5 rounded-lg bg-blue-600 px-3 py-1.5 text-sm font-medium text-white"
      onclick={handleAdd}
    >
      {t('products.slotAdd')}
    </button>
  </div>
{/if}

{#if slots.length > 0}
  <div class="mt-2 divide-y divide-gray-100 rounded-lg border border-gray-200">
    {#each slots as slot (slot.id)}
      <div class="flex items-center justify-between gap-2 px-3 py-2 text-sm">
        <span>{slot.start_time}</span>
        <span class="text-gray-400">→</span>
        <span>{slot.end_time}</span>
        <span class="text-gray-500">({t('products.slotCapacity')}: {slot.capacity})</span>
        <button
          type="button"
          class="ml-auto text-red-500 hover:text-red-700"
          onclick={() => handleDelete(slot.id!)}
        >✕</button>
      </div>
    {/each}
  </div>
{/if}
