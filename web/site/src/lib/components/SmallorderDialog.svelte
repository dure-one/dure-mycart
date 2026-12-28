<script lang="ts">
  import { Dialog as DialogPrimitive, Command } from 'bits-ui'
  import { apiGet } from '$lib/utils/api'
  import type { Product } from '$lib/types/models'
  import { translate } from '$lib/i18n'

  let t = $derived($translate)

  export interface SmallorderItem {
    product_id: string
    product_name: string
    unit_price: number
    quantity: number
  }

  interface Props {
    open: boolean
    sourceCategoryId: string
    onconfirm: (items: SmallorderItem[]) => void
    onclose: () => void
  }
  let { open, sourceCategoryId, onconfirm, onclose }: Props = $props()

  let products = $state<Product[]>([])
  let searchQuery = $state('')
  let cartItems = $state<SmallorderItem[]>([])
  let loading = $state(false)

  $effect(() => {
    if (open && sourceCategoryId) {
      loading = true
      apiGet<{ products: Product[] }>(`/api/products?custom_cat_id=${sourceCategoryId}`).then((res) => {
        if (res.success && res.result?.products) {
          products = res.result.products
        }
        loading = false
      }).catch(() => { loading = false })
    }
    if (!open) {
      cartItems = []
      searchQuery = ''
    }
  })

  const filteredProducts = $derived(
    searchQuery
      ? products.filter((p) => p.name.toLowerCase().includes(searchQuery.toLowerCase()))
      : products
  )

  const total = $derived(cartItems.reduce((sum, i) => sum + i.unit_price * i.quantity, 0))

  function addProduct(p: Product) {
    const existing = cartItems.find((i) => i.product_id === p.id)
    if (existing) {
      cartItems = cartItems.map((i) => i.product_id === p.id ? { ...i, quantity: i.quantity + 1 } : i)
    } else {
      cartItems = [...cartItems, { product_id: p.id, product_name: p.name, unit_price: p.amount, quantity: 1 }]
    }
  }

  function setQty(productId: string, qty: number) {
    if (qty <= 0) {
      cartItems = cartItems.filter((i) => i.product_id !== productId)
    } else {
      cartItems = cartItems.map((i) => i.product_id === productId ? { ...i, quantity: qty } : i)
    }
  }

  function removeItem(productId: string) {
    cartItems = cartItems.filter((i) => i.product_id !== productId)
  }

  function confirm() {
    if (cartItems.length === 0) return
    onconfirm(cartItems)
  }
</script>

<DialogPrimitive.Root
  open={open}
  onOpenChange={(o) => { if (!o) onclose() }}
>
  <DialogPrimitive.Portal>
    <DialogPrimitive.Overlay class="fixed inset-0 z-[1000] bg-black/50" />
    <DialogPrimitive.Content
      class="fixed left-1/2 top-1/2 z-[1001] -translate-x-1/2 -translate-y-1/2 w-[90vw] max-w-3xl border-4 border-black bg-white flex overflow-hidden max-h-[80vh]"
    >
      <!-- Left: product list with search -->
      <div class="flex w-1/2 flex-col border-r-4 border-black">
        <div class="border-b-4 border-black p-3">
          <DialogPrimitive.Title class="mb-2 text-sm font-black uppercase tracking-wider">
            {t('product.smallorderDialogTitle')}
          </DialogPrimitive.Title>
          <Command.Root>
            <Command.Input
              class="w-full border-4 border-black bg-white px-2 py-1.5 text-sm"
              placeholder={t('product.smallorderSearch')}
              bind:value={searchQuery}
            />
          </Command.Root>
        </div>
        <div class="flex-1 overflow-y-auto">
          {#if loading}
            <p class="p-4 text-sm text-gray-400">{t('product.smallorderLoading')}</p>
          {:else if filteredProducts.length === 0}
            <p class="p-4 text-sm text-gray-400">{t('product.smallorderNoProducts')}</p>
          {:else}
            {#each filteredProducts as p (p.id)}
              <button
                type="button"
                class="flex w-full items-center justify-between border-b border-black px-3 py-2 text-left text-sm font-black uppercase hover:bg-yellow-300 transition-colors {cartItems.some((i) => i.product_id === p.id) ? 'bg-yellow-100' : 'bg-white'}"
                onclick={() => addProduct(p)}
              >
                <span>{p.name}</span>
                <span class="font-mono text-xs">₩{p.amount.toLocaleString()}</span>
              </button>
            {/each}
          {/if}
        </div>
      </div>

      <!-- Right: smallorder cart -->
      <div class="flex w-1/2 flex-col">
        <div class="border-b-4 border-black p-3">
          <p class="text-sm font-black uppercase tracking-wider">{t('product.smallorderCartTitle')}</p>
        </div>
        <div class="flex-1 overflow-y-auto">
          {#if cartItems.length === 0}
            <div class="flex h-full items-center justify-center p-4 text-sm text-gray-400">
              {t('product.smallorderSelectHint')}
            </div>
          {:else}
            {#each cartItems as item (item.product_id)}
              <div class="flex items-center gap-2 border-b border-black px-3 py-2">
                <div class="flex-1 min-w-0">
                  <p class="text-xs font-black uppercase truncate">{item.product_name}</p>
                  <p class="text-xs text-gray-500">₩{item.unit_price.toLocaleString()} / {t('product.smallorderUnit')}</p>
                </div>
                <div class="flex items-center gap-1 shrink-0">
                  <button
                    type="button"
                    class="border-2 border-black px-1.5 py-0.5 text-xs font-black disabled:opacity-40"
                    disabled={item.quantity <= 1}
                    onclick={() => setQty(item.product_id, item.quantity - 1)}
                  >−</button>
                  <input
                    type="number"
                    min="1"
                    value={item.quantity}
                    oninput={(e) => setQty(item.product_id, parseInt((e.target as HTMLInputElement).value) || 1)}
                    class="w-10 border-2 border-black px-1 py-0.5 text-center text-xs"
                  />
                  <button
                    type="button"
                    class="border-2 border-black px-1.5 py-0.5 text-xs font-black"
                    onclick={() => setQty(item.product_id, item.quantity + 1)}
                  >+</button>
                </div>
                <div class="text-right shrink-0 w-20">
                  <p class="text-xs font-black">₩{(item.unit_price * item.quantity).toLocaleString()}</p>
                </div>
                <button
                  type="button"
                  class="shrink-0 text-red-500 font-black text-xs hover:text-red-700"
                  onclick={() => removeItem(item.product_id)}
                >✕</button>
              </div>
            {/each}
          {/if}
        </div>
        <div class="border-t-4 border-black p-3">
          <div class="mb-3 flex items-center justify-between">
            <p class="text-sm font-black uppercase">{t('product.smallorderTotal')}</p>
            <p class="text-lg font-black">₩{total.toLocaleString()}</p>
          </div>
          <button
            type="button"
            class="w-full border-4 border-black bg-black py-2 text-sm font-black uppercase text-white disabled:opacity-40 hover:bg-yellow-300 hover:text-black transition-colors"
            disabled={cartItems.length === 0}
            onclick={confirm}
          >
            {t('product.smallorderConfirm')}
          </button>
          <button
            type="button"
            class="mt-2 w-full border-4 border-black bg-white py-2 text-sm font-black uppercase hover:bg-gray-100 transition-colors"
            onclick={onclose}
          >
            {t('common.cancel')}
          </button>
        </div>
      </div>
    </DialogPrimitive.Content>
  </DialogPrimitive.Portal>
</DialogPrimitive.Root>
