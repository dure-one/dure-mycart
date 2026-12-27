<script lang="ts">
  import type { CartItem, Product } from '$lib/types/models'
  import CartItemCard from '$lib/components/CartItemCard.svelte'

  import { getItemKey } from '$lib/utils/checkout'
  import { translate } from '$lib/i18n'
  import { apiGet } from '$lib/utils/api'

  let t = $derived($translate)

  interface Props {
    cart: CartItem[]
    highlightedItems: Set<string>
  }

  let { cart, highlightedItems }: Props = $props()

  // keyed by product id
  let liveProducts = $state<Record<string, Product>>({})

  $effect(() => {
    const slugs = [...new Set(cart.map((i) => i.slug))]
    const missing = slugs.filter((s) => !Object.values(liveProducts).some((p) => p.slug === s))
    for (const slug of missing) {
      apiGet<Product>(`/api/products/${slug}`).then((res) => {
        if (res.success && res.result) {
          liveProducts = { ...liveProducts, [res.result.id]: res.result }
        }
      })
    }
  })

  function isStale(item: CartItem): boolean {
    const live = liveProducts[item.id]
    // Use live product config if available, fall back to stored config
    const fields = live?.schedule_config?.fields ?? item.schedule_config?.fields
    if (!fields) return false
    const req = fields.filter((f: any) => f.required && !f.hide_from_customer && f.role !== 'product')
    if (!req.length) return false
    if (!item.schedule_data) return true
    return req.some((f: any) => !item.schedule_data![f.key])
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
        outdated={isStale(item)}
      />
    {/each}
  </div>
</div>
