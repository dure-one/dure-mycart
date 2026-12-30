<script lang="ts">
  import { onMount } from 'svelte'
  import Main from '$lib/layouts/Main.svelte'
  import { FormButton, FormInput, FormToggle } from '$lib/components'
  import { loadSettings, saveSettings } from '$lib/utils/settingsHelpers'
  import { loadData } from '$lib/utils/apiHelpers'
  import { validators, validateFields } from '$lib/utils/validation'
  import { translate } from '$lib/i18n'
  import { Combobox } from 'bits-ui'
  import type { Product } from '$lib/types/models'

  // Reactive translation function
  let t = $derived($translate)

  interface SellerInfoSettings {
    enabled: boolean
    business_name: string
    representative: string
    customer_service: string
    business_reg_number: string
    business_address: string
    ecommerce_license: string
    email: string
    representative_product_1: string
    representative_product_2: string
    representative_product_3: string
  }

  interface ProductsResponse { products: Product[]; total: number; currency: string }

  let formData = $state<SellerInfoSettings>({
    enabled: false,
    business_name: '',
    representative: '',
    customer_service: '',
    business_reg_number: '',
    business_address: '',
    ecommerce_license: '',
    email: '',
    representative_product_1: '',
    representative_product_2: '',
    representative_product_3: ''
  })
  let formErrors = $state<Record<string, string>>({})
  let loading = $state(true)
  let allProducts = $state<Product[]>([])

  const selectedSlots = $derived([
    formData.representative_product_1,
    formData.representative_product_2,
    formData.representative_product_3,
  ])
  const productMap = $derived(new Map(allProducts.map(p => [p.id, p.name])))
  const availableProducts = $derived(allProducts.filter(p => !selectedSlots.includes(p.id)))

  function addProduct(id: string) {
    const slots = ['representative_product_1', 'representative_product_2', 'representative_product_3'] as const
    for (const slot of slots) {
      if (!formData[slot]) { formData[slot] = id; return }
    }
  }

  function moveUp(index: number) {
    if (index === 0) return
    const vals = [formData.representative_product_1, formData.representative_product_2, formData.representative_product_3]
    ;[vals[index - 1], vals[index]] = [vals[index], vals[index - 1]]
    formData.representative_product_1 = vals[0]
    formData.representative_product_2 = vals[1]
    formData.representative_product_3 = vals[2]
  }

  function moveDown(index: number) {
    const vals = [formData.representative_product_1, formData.representative_product_2, formData.representative_product_3]
    if (index >= vals.filter(Boolean).length - 1) return
    ;[vals[index], vals[index + 1]] = [vals[index + 1], vals[index]]
    formData.representative_product_1 = vals[0]
    formData.representative_product_2 = vals[1]
    formData.representative_product_3 = vals[2]
  }

  function removeProduct(index: number) {
    const vals = [formData.representative_product_1, formData.representative_product_2, formData.representative_product_3]
    vals.splice(index, 1)
    while (vals.length < 3) vals.push('')
    formData.representative_product_1 = vals[0]
    formData.representative_product_2 = vals[1]
    formData.representative_product_3 = vals[2]
  }

  onMount(async () => {
    const loaded = await loadSettings<SellerInfoSettings>('sellerinfo', formData)
    if (loaded) {
      formData = loaded
      const rp = (loaded as any).representative_products as Array<{ id: string }> | undefined
      if (rp) {
        formData.representative_product_1 = rp[0]?.id ?? ''
        formData.representative_product_2 = rp[1]?.id ?? ''
        formData.representative_product_3 = rp[2]?.id ?? ''
      }
    }
    const pr = await loadData<ProductsResponse>('/api/_/products?limit=200', 'Failed to load products')
    if (pr) allProducts = pr.products ?? []
    loading = false
  })

  async function handleSubmit(event: SubmitEvent) {
    event.preventDefault()
    formErrors = validateFields(formData, [
      { field: 'email', ...validators.email(t('settings.validEmailRequired')) },
      { field: 'business_name', ...validators.maxLength(100, t('settings.businessNameTooLong')) },
      { field: 'representative', ...validators.maxLength(50, t('settings.representativeTooLong')) },
      { field: 'customer_service', ...validators.maxLength(50, t('settings.customerServiceTooLong')) },
      { field: 'business_reg_number', ...validators.maxLength(50, t('settings.businessRegNumberTooLong')) },
      { field: 'business_address', ...validators.maxLength(200, t('settings.businessAddressTooLong')) },
      { field: 'ecommerce_license', ...validators.maxLength(50, t('settings.ecommerceLicenseTooLong')) }
    ])

    if (Object.keys(formErrors).length > 0) {
      return
    }

    await saveSettings('sellerinfo', formData)
  }
</script>

<Main>
  <h1 class="mb-5">{t('settings.sellerInfoSettings')}</h1>

  {#if loading}
    <div class="py-8 text-center">{t('common.loading')}</div>
  {:else}
    <form onsubmit={handleSubmit} class="max-w-2xl space-y-4">
      <FormToggle
        id="sellerinfo-enabled"
        label={t('settings.enableSellerInfo')}
        bind:value={formData.enabled}
      />

      <FormInput
        id="business_name"
        title={t('settings.businessName')}
        bind:value={formData.business_name}
        error={formErrors.business_name}
        ico="building-storefront"
      />

      <FormInput
        id="representative"
        title={t('settings.representative')}
        bind:value={formData.representative}
        error={formErrors.representative}
        ico="user"
      />

      <FormInput
        id="customer_service"
        title={t('settings.customerService')}
        bind:value={formData.customer_service}
        error={formErrors.customer_service}
        ico="phone"
      />

      <FormInput
        id="business_reg_number"
        title={t('settings.businessRegNumber')}
        bind:value={formData.business_reg_number}
        error={formErrors.business_reg_number}
        ico="identification"
      />

      <FormInput
        id="business_address"
        title={t('settings.businessAddress')}
        bind:value={formData.business_address}
        error={formErrors.business_address}
        ico="map-pin"
      />

      <FormInput
        id="ecommerce_license"
        title={t('settings.ecommerceLicense')}
        bind:value={formData.ecommerce_license}
        error={formErrors.ecommerce_license}
        ico="document-text"
      />

      <FormInput
        id="email"
        type="email"
        title={t('settings.email')}
        bind:value={formData.email}
        error={formErrors.email}
        ico="at-symbol"
      />

      <div class="space-y-2">
        <h3 class="text-sm font-medium text-gray-700">{t('settings.representativeProducts')}</h3>
        <p class="text-xs text-gray-500">{t('settings.representativeProductsHint')}</p>

        {#each selectedSlots.filter(Boolean) as productId, i (productId)}
          <div class="flex items-center gap-2 rounded border border-gray-200 bg-gray-50 px-3 py-2">
            <span class="flex-1 truncate text-sm">{productMap.get(productId) ?? productId}</span>
            <button
              type="button"
              onclick={() => moveUp(i)}
              disabled={i === 0}
              class="text-gray-400 hover:text-gray-600 disabled:opacity-30"
              aria-label="Move up"
            >↑</button>
            <button
              type="button"
              onclick={() => moveDown(i)}
              disabled={i >= selectedSlots.filter(Boolean).length - 1}
              class="text-gray-400 hover:text-gray-600 disabled:opacity-30"
              aria-label="Move down"
            >↓</button>
            <button
              type="button"
              onclick={() => removeProduct(i)}
              class="text-red-400 hover:text-red-600"
              aria-label="Remove"
            >×</button>
          </div>
        {/each}

        {#if selectedSlots.filter(Boolean).length < 3}
          <Combobox.Root
            type="single"
            items={availableProducts.map(p => ({ value: p.id, label: p.name }))}
            onValueChange={(id) => { if (id) addProduct(id) }}
          >
            <Combobox.Input
              class="w-full rounded border border-gray-300 px-3 py-2 text-sm focus:border-green-500 focus:outline-none"
              placeholder={t('settings.searchProductPlaceholder')}
            />
            <Combobox.Portal>
              <Combobox.Content
                class="z-[1000] max-h-64 w-[var(--bits-combobox-anchor-width)] min-w-[12rem] overflow-hidden rounded border border-gray-200 bg-white py-1 shadow-lg"
                sideOffset={4}
              >
                <Combobox.Viewport class="max-h-60 overflow-y-auto">
                  {#each availableProducts.slice(0, 50) as p (p.id)}
                    <Combobox.Item
                      value={p.id}
                      label={p.name}
                      class="flex cursor-pointer items-center px-3 py-1.5 text-sm text-gray-700 outline-none data-highlighted:bg-green-50 data-highlighted:text-green-900"
                    >{p.name}</Combobox.Item>
                  {:else}
                    <div class="px-3 py-2 text-xs italic text-gray-400">{t('common.noResults')}</div>
                  {/each}
                </Combobox.Viewport>
              </Combobox.Content>
            </Combobox.Portal>
          </Combobox.Root>
        {/if}
      </div>

      <div class="pt-4">
        <FormButton type="submit" name={t('common.save')} variant="primary" />
      </div>
    </form>
  {/if}
</Main>
