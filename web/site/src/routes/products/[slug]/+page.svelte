<script lang="ts">
  import { page } from '$app/state'
  import { apiGet } from '$lib/utils/api'
  import type { Product, CartItem } from '$lib/types/models'
  import { cartStore } from '$lib/stores/cart'
  import { formatCurrencyWithTruncation } from '$lib/utils/currency'
  import { settingsStore } from '$lib/stores/settings'
  import { addToCart, computeScheduleExtraAmount } from '$lib/utils/cart'
  import { chargesStock } from '$lib/utils/digital'
  import { updateSEOTags } from '$lib/utils/seo'
  import { isBrowser } from '$lib/utils/browser'
  import NotFoundPage from '$lib/components/NotFoundPage.svelte'
  import VariantSelector from '$lib/components/VariantSelector.svelte'
  import QuantityInput from '$lib/components/QuantityInput.svelte'
  import ProductGallery from '$lib/components/ProductGallery.svelte'
  import ProductCartButton from '$lib/components/ProductCartButton.svelte'
  import CartItemCard from '$lib/components/CartItemCard.svelte'
  import ScheduleForm from '$lib/components/ScheduleForm.svelte'
  import { translate, locale } from '$lib/i18n'
  import { sanitizeHTML } from '$lib/utils/sanitize'
  import type { ProductVariant } from '$lib/types/models'

  // Reactive translation function
  let t = $derived($translate)
  let currentLocale = $derived($locale)

  let product = $state<Product | null>(null)
  let load = $state(false)
  let notFound = $state(false)
  let loading = $state(true)
  let selectedVariant = $state<ProductVariant | null>(null)
  let scheduleData = $state<Record<string, unknown> | undefined>(undefined)
  let selectedQuantity = $state(1)
  let scheduleFormKey = $state(0)

  interface DirectionEstimate {
    distance_m: number
    duration_s: number
    taxi_fare?: number
    provider: string
  }
  let directionEstimate = $state<DirectionEstimate | null>(null)
  let directionLoading = $state(false)
  let directionError = $state<string | null>(null)

  let directionDebounceTimer: ReturnType<typeof setTimeout> | undefined

  function formatDurationS(s: number): string {
    if (s < 60) return `${s}s`
    const m = Math.round(s / 60)
    if (m < 60) return `${m}min`
    const h = Math.floor(m / 60)
    const rem = m % 60
    return rem ? `${h}h ${rem}min` : `${h}h`
  }

  function hasAddressFields(cfg: typeof product.schedule_config): boolean {
    if (!cfg?.fields) return false
    return cfg.fields.some((f) => f.role === 'address' && (f.key === 'origin' || f.key === 'destination'))
  }

  async function fetchDirection(origin: string, destination: string) {
    directionLoading = true
    directionError = null
    try {
      const res = await apiGet<DirectionEstimate>(`/api/direction?origin=${encodeURIComponent(origin)}&destination=${encodeURIComponent(destination)}`)
      if (res.success && res.result) {
        directionEstimate = res.result
      } else {
        directionEstimate = null
        directionError = res.message === 'No routing configured' ? null : 'Route estimation unavailable'
      }
    } catch {
      directionEstimate = null
      directionError = 'Route estimation unavailable'
    } finally {
      directionLoading = false
    }
  }

  $effect(() => {
    if (!product?.schedule_config || !hasAddressFields(product.schedule_config)) return
    const origin = scheduleData?.['origin'] as string | undefined
    const destination = scheduleData?.['destination'] as string | undefined
    if (!origin || !destination) {
      directionEstimate = null
      directionError = null
      return
    }
    clearTimeout(directionDebounceTimer)
    directionDebounceTimer = setTimeout(() => fetchDirection(origin, destination), 500)
  })

  const breadcrumbLinks = $derived.by(() => {
    if (!product?.category_path) return []
    const parts = product.category_path.split(' > ')
    return parts.map((name: string, i: number) => {
      const prefix = parts.slice(0, i + 1).join(' > ')
      return { name, href: `/?category_path=${encodeURIComponent(prefix)}` }
    })
  })

  const customBreadcrumbLinks = $derived.by(() => {
    if (!product?.custom_category_name_path || !product?.custom_category_path) return []
    const names = product.custom_category_name_path.split(' > ')
    const ids = product.custom_category_path.split(' > ')
    return names.map((name: string, i: number) => ({
      name,
      href: `/?custom_cat_id=${encodeURIComponent(ids[i] ?? '')}`,
    }))
  })
  // Guards against a stale response from a previous slug overwriting the
  // currently displayed product.
  let latestSlugRequest = ''

  let currency = $derived($settingsStore?.main.currency || '')
  let truncationSettings = $derived($settingsStore?.payment?.truncation)
  let numberFormat = $derived($settingsStore?.payment?.number_format)
  let symbolMode = $derived($settingsStore?.payment?.symbol_display?.storefront)
  let cart = $derived($cartStore)
  let accountEnabled = $derived($settingsStore?.account?.enabled === true)



  let productCartItems = $derived.by(() => {
    const p = product
    return p ? cart.filter((item) => item.id === p.id) : []
  })

  let canAddToCart = $derived.by(() => {
    if (!product) return false
    if (product.has_variants) {
      if (!selectedVariant) return false
      // The count on a download is not stock, so a zero there is not a sold-out
      // variant — the panel's form offers that zero by default. Refusing it
      // would put the shop's whole catalogue behind a choice nobody can make.
      if (chargesStock(product) && selectedVariant.quantity <= 0) return false
    }
    // Check required schedule fields
    if (product.schedule_config && (product.schedule_config.mode === 'slot' || product.schedule_config.fields?.length)) {
      const requiredFields = (product.schedule_config.fields ?? []).filter(
        (f) => f.required && !f.hide_from_customer && f.role !== 'product' && f.type !== 'formula'
      )
      if (requiredFields.some((f) => !scheduleData?.[f.key])) return false
    }
    return true
  })

  let currentPrice = $derived(selectedVariant ? (product?.amount ?? 0) + selectedVariant.price_surcharge : (product?.amount ?? 0))
  let scheduleExtraAmount = $derived(
    computeScheduleExtraAmount(
      scheduleData,
      product?.schedule_config,
      currentPrice,
      directionEstimate ? { distance: directionEstimate.distance_m / 1000 } : undefined
    )
  )

  let productLabel = $derived.by(() => {
    if (!product) return undefined
    if (!selectedVariant) return product.name
    const variantPart = Object.values(selectedVariant.option_values).join('/')
    return variantPart ? `${product.name} - ${variantPart}` : product.name
  })

  function isCartItemStale(item: CartItem, p: Product): boolean {
    if (item.variant_id && p.has_variants && p.variants) {
      if (!p.variants.some((v) => v.id === item.variant_id)) return true
    }
    if (p.schedule_config?.fields) {
      const req = p.schedule_config.fields.filter(
        (f) => f.required && !f.hide_from_customer && f.role !== 'product'
      )
      if (req.some((f) => !item.schedule_data?.[f.key])) return true
    }
    return false
  }

  $effect(() => {
    const slug = page.params.slug
    if (slug) {
      // Reset state when slug changes
      product = null
      load = false
      notFound = false
      selectedVariant = null
      loading = true
      latestSlugRequest = slug
      loadProduct(slug)
    }
  })

  async function loadProduct(slug: string) {
    const res = await apiGet<Product>(`/api/products/${slug}`)

    // A newer navigation happened while this request was in flight.
    if (latestSlugRequest !== slug) return

    loading = false

    if (res.success && res.result) {
      product = res.result
      load = true

      if (isBrowser() && product.seo) {
        updateSEOTags(product.seo)
      }
    } else {
      // Product not found
      notFound = true
    }
  }

  function handleVariantChange(variant: ProductVariant | null) {
    selectedVariant = variant
  }

  function handleQuantityIncrement() {
    selectedQuantity++
  }

  function handleQuantityDecrement() {
    selectedQuantity = Math.max(1, selectedQuantity - 1)
  }

  function handleQuantityChange(newQty: number) {
    selectedQuantity = newQty
  }

  function handleAddToCart() {
    if (!product) return
    if (product.has_variants && !selectedVariant) return
    addToCart(product, selectedVariant, selectedQuantity, scheduleData, directionEstimate ? { distance: directionEstimate.distance_m / 1000 } : undefined)
    selectedQuantity = 1
    selectedVariant = null
    scheduleFormKey++
  }
</script>

{#if loading}
  <div class="flex min-h-screen items-center justify-center bg-white">
    <div class="inline-block border-4 border-black bg-yellow-300 px-8 py-6">
      <p class="text-xl font-black tracking-wider text-black uppercase">{t('common.loading')}</p>
    </div>
  </div>
{:else if notFound}
  <NotFoundPage />
{:else if load && product}
  <section class="min-h-screen bg-white px-4 py-12 sm:px-6 lg:px-8">
    <div class="mx-auto max-w-screen-xl">
      {#if breadcrumbLinks.length > 0}
        <nav aria-label="category breadcrumb" class="mb-4 flex flex-wrap items-center gap-1 text-xs">
          {#each breadcrumbLinks as crumb, i (i)}
            {#if i > 0}
              <span class="font-black text-gray-400">/</span>
            {/if}
            <a
              href={crumb.href}
              class="bg-gray-100 px-2 py-0.5 font-black uppercase tracking-wider text-black hover:underline"
            >
              {crumb.name}
            </a>
          {/each}
        </nav>
      {/if}
      {#if customBreadcrumbLinks.length > 0}
        <nav aria-label="custom category breadcrumb" class="mb-4 flex flex-wrap items-center gap-1 text-xs">
          {#each customBreadcrumbLinks as crumb, i (i)}
            {#if i > 0}
              <span class="font-black text-gray-400">/</span>
            {/if}
            <a
              href={crumb.href}
              class="bg-gray-100 px-2 py-0.5 font-black uppercase tracking-wider text-black hover:underline"
            >
              {crumb.name}
            </a>
          {/each}
        </nav>
      {/if}
      <h1 class="mb-4 text-4xl font-black tracking-tighter text-black uppercase sm:text-5xl">
        {product.name}
      </h1>
      <div class="grid grid-cols-1 gap-8 lg:grid-cols-2 lg:gap-12">
        <ProductGallery images={product.images} name={product.name} />

        <!-- Product Info -->
        <div class="space-y-6">
          <div class="brutal-card p-8">
            {#if product.attributes && product.attributes.length > 0}
              <div class="mb-6 flex flex-wrap gap-2">
                {#each product.attributes as attr (attr.handle)}
                  {#if attr.value}
                    <span class="bg-blue-300 px-4 py-2 text-sm font-black tracking-wider text-black uppercase">
                      {attr.title || attr.handle}: {attr.value}
                    </span>
                  {:else}
                    <span class="bg-blue-300 px-4 py-2 text-sm font-black tracking-wider text-black uppercase">
                      {attr.title || attr.handle}
                    </span>
                  {/if}
                {/each}
              </div>
            {/if}

            {#if product.brief}
              <div class="mb-6">
                <p class="text-lg leading-relaxed text-black">
                  {product.brief}
                </p>
              </div>
            {/if}

            {#if !product.has_variants}
              <div class="mb-6 flex items-baseline gap-3">
                <span class="text-5xl font-black tracking-tight text-black">
                  {product.amount === 0
                    ? t('product.free')
                    : formatCurrencyWithTruncation(
                        product.amount,
                        currency || 'USD',
                        'storefront',
                        truncationSettings,
                        currentLocale,
                        numberFormat,
                        symbolMode
                      )}
                </span>
              </div>
            {/if}

            {#if product.has_variants && product.options && product.variants}
              <div class="mb-6">
                {#key scheduleFormKey}
                  <VariantSelector
                    options={product.options}
                    variants={product.variants}
                    basePrice={product.amount}
                    {currency}
                    onVariantChange={handleVariantChange}
                  />
                {/key}
              </div>
            {/if}

            {#if chargesStock(product) && !product.schedule_config?.fields?.length}
              <div class="mb-6">
                <label class="mb-2 block text-sm font-black uppercase tracking-wider text-black">
                  {t('product.quantity')}
                </label>
                <div class="flex justify-center">
                  <QuantityInput
                    quantity={selectedQuantity}
                    onIncrement={handleQuantityIncrement}
                    onDecrement={handleQuantityDecrement}
                    onChange={handleQuantityChange}
                  />
                </div>
              </div>
            {:else}
            {/if}

            {#if product.schedule_config && (product.schedule_config.mode === 'slot' || product.schedule_config.fields?.length)}
              {#key scheduleFormKey}
                <ScheduleForm
                  config={product.schedule_config}
                  productSlug={product.slug}
                  productLabel={productLabel}
                  basePrice={currentPrice}
                  currency={currency}
                  onchange={(d) => { scheduleData = d }}
                />
              {/key}
            {/if}

            {#if directionLoading}
              <div class="mb-2 text-xs text-gray-400">Estimating route…</div>
            {:else if directionError}
              <div class="mb-2 text-xs text-red-500">{directionError}</div>
            {:else if directionEstimate}
              <div class="mb-4 rounded border border-zinc-200 bg-zinc-50 px-4 py-3 text-sm dark:border-zinc-700 dark:bg-zinc-900">
                <p class="font-semibold text-zinc-700 dark:text-zinc-300">Route estimate</p>
                <p class="text-zinc-600 dark:text-zinc-400">Duration: {formatDurationS(directionEstimate.duration_s)}</p>
                <p class="text-zinc-600 dark:text-zinc-400">Distance: {(directionEstimate.distance_m / 1000).toFixed(1)} km</p>
                {#if directionEstimate.taxi_fare}
                  <p class="text-zinc-600 dark:text-zinc-400">Est. fare: {directionEstimate.taxi_fare.toLocaleString()} KRW</p>
                {/if}
                {#if scheduleExtraAmount > 0}
                  <p class="mt-1 font-semibold text-zinc-800 dark:text-zinc-100">
                    Subtotal: {formatCurrencyWithTruncation(scheduleExtraAmount, currency || 'USD', 'storefront', truncationSettings, currentLocale, numberFormat, symbolMode)}
                  </p>
                {/if}
              </div>
            {/if}

            {#if scheduleExtraAmount > 0 && !directionEstimate}
              <div class="mb-4 border-4 border-black bg-yellow-100 px-4 py-3">
                <div class="flex items-baseline justify-between">
                  <span class="text-sm font-black uppercase tracking-wider">{t('product.smallorderSubtotal')}</span>
                  <span class="text-xl font-black">
                    {formatCurrencyWithTruncation(scheduleExtraAmount, currency || 'USD', 'storefront', truncationSettings, currentLocale, numberFormat, symbolMode)}
                  </span>
                </div>
              </div>
            {/if}

            <ProductCartButton disabled={!canAddToCart} onToggle={handleAddToCart} />
          </div>
        </div>
      </div>

      {#if productCartItems.length > 0}
        <div class="mt-12">
          <h2 class="mb-6 text-3xl font-black tracking-tighter uppercase text-black">
            {t('cart.inYourCart')}
          </h2>
          <div class="space-y-4">
            {#each productCartItems as item (item.variant_id || 'base')}
              <CartItemCard {item} outdated={isCartItemStale(item, product)} />
            {/each}
          </div>
        </div>
      {/if}

      {#if product.description}
        <div class="mt-12">
          <h2 class="mb-6 text-3xl font-black tracking-tighter text-black uppercase">{t('product.description')}</h2>
          <div class="prod_desc text-lg leading-relaxed text-black">
            {@html sanitizeHTML(product.description)}
          </div>
        </div>
      {/if}
    </div>
  </section>
{/if}
