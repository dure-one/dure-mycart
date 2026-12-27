<script lang="ts">
  import { onMount } from 'svelte'
  import { DetailList, DrawerFooter, DrawerHeader, IconButton, PageState } from '$lib/components'
  import { formatDate } from '$lib/utils'
  import { mainSettingsStore } from '$lib/stores/main'
  import { formatCurrencyWithTruncation } from '$lib/utils/currency'
  import { loadData } from '$lib/utils/apiHelpers'
  import type { Product } from '$lib/types/models'
  import { translate, locale } from '$lib/i18n'
  import { paymentSettingsStore } from '$lib/stores/payment'
  import { sanitizeHTML } from '$lib/utils/sanitize'

  // Reactive translation function
  let t = $derived($translate)
  let currentLocale = $derived($locale)
  let paymentSettings = $derived($paymentSettingsStore)

  interface DrawerProduct {
    product: Product
    index: number
    currency?: string
  }

  interface Props {
    drawer: DrawerProduct
    updateActive?: ((index: number) => void) | undefined
    onclose?: () => void
  }

  let { drawer, updateActive, onclose }: Props = $props()

  let product = $state<Product | null>(null)
  let loading = $state(true)
  let lastProductId = $state<string | null>(drawer?.product?.id ?? null)

  async function loadProduct() {
    if (!drawer?.product?.id) return

    loading = true
    const result = await loadData<Product>(`/api/_/products/${drawer.product.id}`, t('products.failedToLoadProduct'))
    if (result) {
      product = result
      lastProductId = drawer.product.id
    }
    loading = false
  }

  onMount(async () => {
    await loadProduct()
  })

  // Reload product when drawer.product.id changes
  $effect(() => {
    if (drawer?.product?.id && drawer.product.id !== lastProductId) {
      loadProduct()
    }
  })

  function close() {
    onclose?.()
  }

  async function active() {
    if (updateActive && product) {
      await updateActive(drawer.index)
      // Update local product state reactively
      if (product) {
        product = { ...product, active: !product.active }
      }
    }
  }
</script>

<div>
  <DrawerHeader title={`${t('products.viewProduct')} ${product?.name || ''}`}>
    {#snippet actions()}
      {#if product}
        <IconButton ico={product.active ? 'eye' : 'eye-slash'} label={t('products.active')} onclick={active} />
      {/if}
    {/snippet}
  </DrawerHeader>

  {#if loading}
    <PageState kind="loading" />
  {:else if product}
    <div class="flow-root">
      <dl class="-my-3 mt-2 divide-y divide-gray-100 text-sm">
        <DetailList name={t('products.id')}>{product.id}</DetailList>
        <DetailList name={t('products.name')}>{product.name}</DetailList>
        <DetailList name={t('products.price')}>
          {#if !product.amount || parseFloat(String(product.amount)) === 0}
            <span class="font-bold text-green-600">{t('carts.free')}</span>
          {:else}
            {formatCurrencyWithTruncation(
              Number(product.amount),
              drawer.currency || 'USD',
              'admin',
              paymentSettings?.truncation,
              currentLocale,
              paymentSettings?.number_format,
              paymentSettings?.symbol_display?.admin
            )}
          {/if}
        </DetailList>
        <DetailList name={t('products.slug')}>{product.slug}</DetailList>
        <DetailList name={t('products.metadata')}>
          {#each product.metadata || [] as data (data.key)}
            <div>{data.key}: {data.value}</div>
          {/each}
        </DetailList>
        <DetailList name={t('products.attributes')}>
          {#each product.attributes || [] as item (item.handle)}
            <div>{item.title}: {item.value}</div>
          {/each}
        </DetailList>
        {#if product.custom_category_name_path || product.category_path}
          <DetailList name="Category">
            {product.custom_category_name_path || product.category_path}
          </DetailList>
        {/if}
        {#if product.schedule_config}
          <DetailList name={t('products.scheduleConfig')}>
            <div class="text-xs space-y-0.5">
              <div>{product.schedule_config.krp_type} · {product.schedule_config.mode}{product.schedule_config.required ? ' · required' : ''}</div>
              {#each product.schedule_config.fields as f (f.key)}
                <div class="pl-2 text-zinc-500">{f.key} ({f.type}{f.type === 'formula' && f.default_value ? `: ${f.default_value}` : ''}) — {f.label}{f.required ? ' *' : ''}</div>
              {/each}
            </div>
          </DetailList>
        {/if}
        <DetailList name={t('common.created')}>{formatDate(product.created, $mainSettingsStore.date_time_format)}</DetailList>
        {#if product.updated}
          <DetailList name={t('common.updated')}>{formatDate(product.updated, $mainSettingsStore.date_time_format)}</DetailList>
        {/if}
        {#if product.images}
          <DetailList name={t('products.images')} grid={true}>
            {#each product.images as item (item.id)}
              <div>
                <a href={item.url || `/uploads/${item.name}.${item.ext}`} target="_blank" aria-label={t('carts.viewFullSizeImage')}>
                  <img
                    style="width: 100%; max-width: 150px"
                    src={item.url || `/uploads/${item.name}_sm.${item.ext}`}
                    alt="{product.name} - {item.name}"
                    loading="lazy"
                  />
                </a>
              </div>
            {/each}
          </DetailList>
        {/if}
        <DetailList name={t('products.briefShortDescription')}>{product.brief}</DetailList>

        <div class="tiptap pt-3">{@html sanitizeHTML(product.description)}</div>
      </dl>
    </div>
  {:else}
    <PageState kind="error" message={t('products.failedToLoadProduct')} />
  {/if}

  <DrawerFooter onclose={close} />
</div>
