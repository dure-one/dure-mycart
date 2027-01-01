<script lang="ts">
  import { translate } from '$lib/i18n'

  interface Props {
    systemId: string
    categoryId: string
    categoryPath: string
  }

  let { systemId, categoryId = $bindable(), categoryPath = $bindable() }: Props = $props()

  let t = $derived($translate)

  const CDN = 'https://cdn.jsdelivr.net/gh/dure-one/dure.one@main/web/public/data/KR_product.json'

  const SYSTEM_TO_GROUP: Record<string, string> = {
    krp_courier_001: 'KRP_COURIER',
    krp_develop_001: 'KRP_DEVELOP',
    krp_food_sys001: 'KRP_FOOD',
    krp_freight_001: 'KRP_FREIGHT',
    krp_lodging_001: 'KRP_LODGING',
    krp_moving_0001: 'KRP_MOVING',
    krp_publish_001: 'KRP_PUBLISHING',
    krp_taxi_sys001: 'KRP_TAXI',
  }

  interface KRPItem {
    subcat_id: string
    category: string
    full_path: string
    prdcat_id: string
  }

  let allItems = $state.raw<KRPItem[]>([])
  let loading = $state(false)
  let loadError = $state(false)
  let loaded = false

  async function loadItems(): Promise<void> {
    if (loaded) return
    loading = true
    loadError = false
    try {
      const text = await fetch(CDN).then((r) => r.text())
      allItems = text
        .split('\n')
        .filter((l) => l.trim())
        .map((l) => JSON.parse(l) as KRPItem)
      loaded = true
    } catch {
      loadError = true
    } finally {
      loading = false
    }
  }

  $effect(() => {
    void loadItems()
  })

  const group = $derived(SYSTEM_TO_GROUP[systemId] ?? '')
  const items = $derived.by(() => {
    const seen = new Map<string, KRPItem>()
    for (const item of allItems) {
      if (item.prdcat_id === group && !seen.has(item.subcat_id)) {
        seen.set(item.subcat_id, item)
      }
    }
    return Array.from(seen.values())
  })

  function select(item: KRPItem) {
    categoryId = item.subcat_id
    categoryPath = item.full_path
  }

  function clear() {
    categoryId = ''
    categoryPath = ''
  }
</script>

<div class="space-y-2">
  {#if categoryPath}
    <div class="flex items-center justify-between">
      <span class="text-xs text-green-700 font-medium">{categoryPath}</span>
      <button type="button" onclick={clear} class="text-xs text-gray-400 hover:text-red-500">
        × {t('products.categoryClear')}
      </button>
    </div>
  {/if}

  {#if loading}
    <p class="text-xs text-gray-400">…</p>
  {:else if loadError}
    <p class="text-xs text-red-500">{t('products.categoryLoadError')}</p>
  {:else if items.length > 0}
    <div class="flex flex-wrap gap-1.5">
      {#each items as item (item.subcat_id)}
        <button
          type="button"
          onclick={() => select(item)}
          class="rounded border px-2 py-0.5 text-xs text-gray-600 hover:border-green-600 hover:text-green-700"
          class:border-green-600={item.subcat_id === categoryId}
          class:text-green-700={item.subcat_id === categoryId}
          class:border-gray-200={item.subcat_id !== categoryId}
        >
          {item.category}
        </button>
      {/each}
    </div>
  {/if}
</div>
