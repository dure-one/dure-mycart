<script lang="ts">
  import type { CartItem } from '$lib/types/models'
  import CartItemCard from '$lib/components/CartItemCard.svelte'
  import { cartStore } from '$lib/stores/cart'
  import { getItemKey } from '$lib/utils/checkout'
  import { translate } from '$lib/i18n'

  // Reactive translation function
  let t = $derived($translate)

  interface Props {
    cart: CartItem[]
    highlightedItems: Set<string>
  }

  let { cart, highlightedItems }: Props = $props()

  function isScheduleStale(item: CartItem): boolean {
    if (!item.schedule_config?.fields) return false
    const req = item.schedule_config.fields.filter(
      (f) => f.required && !f.hide_from_customer && f.role !== 'product'
    )
    if (!req.length) return false
    if (!item.schedule_data) return true
    return req.some((f) => !item.schedule_data![f.key])
  }
</script>

<!-- Cart Items -->
<div class="mb-8">
  <h2 class="mb-6 text-3xl font-black tracking-tighter text-black uppercase">
    {t('cart.itemsCount', { count: cart.length })}
  </h2>
  <div class="space-y-4">
    {#each cart as item (`${item.id}-${item.variant_id || 'no-variant'}`)}
      <CartItemCard
        {item}
        highlighted={highlightedItems.has(getItemKey(item))}
        needsDeletion={item.needsDeletion || false}
      />
      {#if isScheduleStale(item)}
        <div class="border-4 border-red-600 bg-red-50 px-4 py-3">
          <p class="text-sm font-black uppercase tracking-wider text-red-700">
            {t('cart.itemOutdated')}
          </p>
          <button
            type="button"
            class="mt-2 border-4 border-red-600 bg-red-600 px-4 py-1 text-sm font-black uppercase tracking-wider text-white hover:bg-red-700"
            onclick={() => item.variant_id ? cartStore.removeVariant(item.id, item.variant_id) : cartStore.remove(item.id)}
          >
            {t('cart.removeAndReselect')}
          </button>
        </div>
      {/if}
    {/each}
  </div>
</div>
