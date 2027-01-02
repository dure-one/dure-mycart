<script lang="ts">
  import { onMount } from 'svelte'
  import Main from '$lib/layouts/Main.svelte'
  import { FormButton, FormInput, FormSelect, FormToggle, PageHeader, PageState, Section } from '$lib/components'
  import { loadSettings, saveSettings } from '$lib/utils/settingsHelpers'
  import { apiGet, apiPost, apiUpdate, apiDelete } from '$lib/utils/api'
  import { translate } from '$lib/i18n'

  // Reactive translation function
  let t = $derived($translate)

  interface AccountSettings {
    enabled: boolean
    expire_hours: number
  }

  // Stored in hours, edited in days: "how long does a buyer stay signed in" is
  // a question an operator answers in days, and the setting is only ever read
  // back by the session issuer.
  const HOURS_PER_DAY = 24
  const DEFAULT_DAYS = 30
  const MAX_DAYS = 365

  let formData = $state<AccountSettings>({ enabled: false, expire_hours: DEFAULT_DAYS * HOURS_PER_DAY })
  let sessionDays = $state(String(DEFAULT_DAYS))
  let formErrors = $state<Record<string, string>>({})
  let loading = $state(true)

  // OAuth providers
  interface OAuthProvider {
    id: string
    name: string
    key: string
    secret: string
    extra?: Record<string, string>
    enabled: boolean
  }

  const OAUTH_PROVIDER_NAMES = [
    'amazon','apple','auth0','azuread','battlenet','bitbucket','box',
    'cloudfoundry','dailymotion','deezer','digitalocean','discord','dropbox',
    'eveonline','facebook','fitbit','gitea','github','gitlab','google','gplus',
    'heroku','influxcloud','instagram','intercom','kakao','lastfm','line',
    'linkedin','mailru','meetup','microsoftonline','naver','nextcloud','onedrive',
    'openidConnect','paypal','salesforce','shopify','slack','soundcloud','spotify',
    'steam','strava','stripe','tumblr','twitch','twitter','typetalk','uber',
    'vk','wepay','xero','yahoo','yammer','yandex'
  ]

  let oauthProviders = $state<OAuthProvider[]>([])
  let newProvider = $state<Omit<OAuthProvider, 'id'>>({
    name: OAUTH_PROVIDER_NAMES[0],
    key: '',
    secret: '',
    enabled: true
  })
  let showAddForm = $state(false)

  onMount(async () => {
    formData = await loadSettings<AccountSettings>('account', formData)
    const days = Math.round((formData.expire_hours || DEFAULT_DAYS * HOURS_PER_DAY) / HOURS_PER_DAY)
    sessionDays = String(Math.min(Math.max(days, 1), MAX_DAYS))

    const r = await apiGet<OAuthProvider[]>('/api/_/settings/oauth')
    if (r.success) oauthProviders = r.result ?? []

    loading = false
  })

  async function handleSubmit() {
    const days = Number(sessionDays)
    formErrors = {}

    if (!Number.isInteger(days) || days < 1 || days > MAX_DAYS) {
      formErrors.sessionDays = t('settings.sessionLifetimeInvalid')
      return
    }

    await saveSettings('account', {
      enabled: formData.enabled,
      expire_hours: days * HOURS_PER_DAY
    })
  }

  async function addOAuthProvider() {
    if (!newProvider.key || !newProvider.secret) return
    const r = await apiPost<OAuthProvider>('/api/_/settings/oauth', newProvider)
    if (r.success && r.result) {
      oauthProviders = [...oauthProviders, r.result]
      newProvider = { name: OAUTH_PROVIDER_NAMES[0], key: '', secret: '', enabled: true }
      showAddForm = false
    }
  }

  async function toggleOAuthProvider(p: OAuthProvider) {
    const updated = { ...p, enabled: !p.enabled }
    const r = await apiUpdate(`/api/_/settings/oauth/${p.id}`, updated)
    if (r.success) {
      oauthProviders = oauthProviders.map(x => x.id === p.id ? updated : x)
    }
  }

  async function deleteOAuthProvider(id: string) {
    const r = await apiDelete(`/api/_/settings/oauth/${id}`)
    if (r.success) {
      oauthProviders = oauthProviders.filter(p => p.id !== id)
    }
  }
</script>

<Main>
  <PageHeader title={t('settings.customerSettings')} />

  {#if loading}
    <PageState kind="loading" />
  {:else}
    <Section title={t('settings.customerCabinet')}>
      <form onsubmit={(e) => { e.preventDefault(); handleSubmit() }} class="max-w-2xl space-y-6">
        <div class="flex items-center justify-between gap-4">
          <div>
            <h3>{t('settings.customerCabinetEnabled')}</h3>
            <p class="text-sm text-gray-500">{t('settings.customerCabinetEnabledDesc')}</p>
          </div>
          <FormToggle id="customer-cabinet" bind:value={formData.enabled} />
        </div>

        <div>
          <FormInput
            id="session_days"
            type="number"
            min="1"
            max={MAX_DAYS}
            title={t('settings.sessionLifetime')}
            ico="user"
            bind:value={sessionDays}
            error={formErrors.sessionDays}
          />
          <p class="mt-2 text-sm text-gray-500">{t('settings.sessionLifetimeDesc')}</p>
        </div>

        <div class="pt-4">
          <FormButton type="submit" name={t('common.save')} variant="primary" />
        </div>
      </form>
    </Section>

    <Section title={t('settings.oauthProviders')}>
      <div class="max-w-2xl space-y-3">
        {#each oauthProviders as provider (provider.id)}
          <div class="flex items-center justify-between gap-4 rounded border p-3">
            <span class="font-semibold capitalize">{provider.name}</span>
            <div class="flex items-center gap-2">
              <FormToggle
                id="oauth-{provider.id}"
                value={provider.enabled}
                onchange={() => toggleOAuthProvider(provider)}
              />
              <FormButton
                variant="danger"
                name={t('common.delete')}
                onclick={() => deleteOAuthProvider(provider.id)}
              />
            </div>
          </div>
        {/each}

        {#if showAddForm}
          <form onsubmit={(e) => { e.preventDefault(); addOAuthProvider() }} class="space-y-3 rounded border p-4">
            <FormSelect
              id="oauth-name"
              title={t('settings.oauthProvider')}
              bind:value={newProvider.name}
              options={OAUTH_PROVIDER_NAMES}
            />
            <FormInput id="oauth-key" title={t('settings.oauthClientId')} bind:value={newProvider.key} />
            <FormInput id="oauth-secret" title={t('settings.oauthClientSecret')} bind:value={newProvider.secret} />
            <div class="flex gap-2">
              <FormButton type="submit" name={t('common.add')} />
              <FormButton variant="secondary" name={t('common.cancel')} onclick={() => { showAddForm = false }} />
            </div>
          </form>
        {:else}
          <FormButton name={t('settings.oauthAddProvider')} onclick={() => { showAddForm = true }} />
        {/if}
      </div>
    </Section>
  {/if}
</Main>
