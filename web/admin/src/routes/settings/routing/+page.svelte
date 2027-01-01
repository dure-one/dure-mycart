<script lang="ts">
  import { onMount } from 'svelte'
  import Main from '$lib/layouts/Main.svelte'
  import { FormButton, FormInput, FormSelect, PageHeader, PageState } from '$lib/components'
  import { loadSettings, saveSettings } from '$lib/utils/settingsHelpers'
  import { translate } from '$lib/i18n'

  let t = $derived($translate)

  type RoutingProvider = 'naver' | 'kakao' | 'google' | ''

  interface RoutingSettings {
    default_provider: RoutingProvider
    fallback_order: RoutingProvider[]
    naver_client_id: string
    naver_client_secret: string
    kakao_rest_api_key: string
    google_api_key: string
  }

  let formData = $state<RoutingSettings>({
    default_provider: '',
    fallback_order: [],
    naver_client_id: '',
    naver_client_secret: '',
    kakao_rest_api_key: '',
    google_api_key: '',
  })
  let loading = $state(true)

  let providerOptions = $derived({
    '': t('settings.routingProviderNone'),
    naver: t('settings.routingProviderNaver'),
    kakao: t('settings.routingProviderKakao'),
    google: t('settings.routingProviderGoogle'),
  })

  onMount(async () => {
    formData = await loadSettings<RoutingSettings>('routing', formData)
    if (!formData.fallback_order) formData.fallback_order = []
    loading = false
  })

  async function handleSubmit() {
    await saveSettings('routing', formData)
  }
</script>

<Main>
  <PageHeader title={t('settings.routingSettings')} />

  {#if loading}
    <PageState kind="loading" />
  {:else}
    <form onsubmit={(e) => { e.preventDefault(); handleSubmit() }} class="max-w-2xl space-y-4">
      <FormSelect
        id="default_provider"
        title={t('settings.routingProvider')}
        options={providerOptions}
        bind:value={formData.default_provider}
        ico="map"
      />

      <FormInput
        id="naver_client_id"
        title={t('settings.routingNaverClientID')}
        bind:value={formData.naver_client_id}
        ico="key"
        placeholder="NCP client ID"
      />
      <FormInput
        id="naver_client_secret"
        title={t('settings.routingNaverClientSecret')}
        bind:value={formData.naver_client_secret}
        ico="key"
        placeholder="NCP client secret"
      />
      <FormInput
        id="kakao_rest_api_key"
        title={t('settings.routingKakaoKey')}
        bind:value={formData.kakao_rest_api_key}
        ico="key"
        placeholder="Kakao REST API key"
      />
      <FormInput
        id="google_api_key"
        title={t('settings.routingGoogleKey')}
        bind:value={formData.google_api_key}
        ico="key"
        placeholder="Google Maps API key"
      />

      <div class="pt-4">
        <FormButton type="submit" name={t('common.save')} variant="primary" />
      </div>
    </form>
  {/if}
</Main>
