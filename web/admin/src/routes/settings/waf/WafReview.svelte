<script lang="ts">
  import { onMount } from 'svelte'
  import { Editor, FormToggle, PageState } from '$lib/components'
  import { apiGet, formatDate } from '$lib/utils'
  import { translate } from '$lib/i18n'

  interface Props {
    reloadKey?: number
  }
  let { reloadKey = 0 }: Props = $props()

  let t = $derived($translate)

  interface WafStatus {
    active: boolean
    error?: string
    loaded_at: number
    crs_version: string
    crs_lts_version: string
    disabled_by_env: boolean
    allow_entries: number
    block_entries: number
  }

  interface WafSettings {
    enabled: boolean
    mode: string
    crs: string
    paranoia: number
    refresh_hours: number
  }

  interface IPSource {
    id: string
    url: string
    entries: number
    last_ok: number
    last_error?: string
  }

  interface IPLists {
    allow: IPSource[]
    block: IPSource[]
  }

  interface ReviewData {
    status: WafStatus
    settings: WafSettings
    main_conf: string
    ip_lists: IPLists
    allow_list_content: string
    block_list_content: string
    coraza_conf: string
    crs_setup: string
    custom_conf: string
    crs_files: string[]
    crs_setup_file: string
    crs_github_base: string
  }

  let data = $state<ReviewData | null>(null)
  let loading = $state(true)
  let hideCorazaComments = $state(true)
  let hideCrsSetupComments = $state(true)
  let hideCustomComments = $state(true)

  function filterComments(text: string): string {
    return text
      .split('\n')
      .filter(line => !line.trimStart().startsWith('#'))
      .join('\n')
      .replace(/\n{3,}/g, '\n\n')
      .trim()
  }

  let corazaConfContent = $derived(
    data ? (hideCorazaComments ? filterComments(data.coraza_conf) : data.coraza_conf) : ''
  )
  let crsSetupContent = $derived(
    data ? (hideCrsSetupComments ? filterComments(data.crs_setup) : data.crs_setup) : ''
  )
  let customConfContent = $derived(
    data ? (hideCustomComments ? filterComments(data.custom_conf) : data.custom_conf) : ''
  )

  async function load() {
    loading = true
    const res = await apiGet<ReviewData>('/api/_/settings/waf/review')
    data = res.success ? (res.result ?? null) : null
    loading = false
  }

  function toCodeBlock(text: string): string {
    const escaped = text.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
    return `<pre><code>${escaped}</code></pre>`
  }

  let mainConfHtml = $derived(data ? toCodeBlock(data.main_conf) : '')

  onMount(load)

  $effect(() => {
    if (reloadKey > 0) load()
  })
</script>

{#if loading}
  <PageState kind="loading" />
{:else if !data}
  <PageState kind="error" message={t('common.failedToLoadData')} />
{:else}
  <div class="max-w-2xl space-y-4">
    <hr />

    <!-- Active configuration -->
    <section>
      <div class="mb-3 flex items-center gap-4">
        <h2 class="font-semibold">{t('waf.reviewMainConf')}</h2>
        <button
          type="button"
          class="text-sm text-gray-500 underline hover:text-gray-700"
          onclick={load}
        >{t('waf.reviewReload')}</button>
      </div>
      <Editor readonly modelValue={mainConfHtml} />
    </section>

    <hr />

    <!-- IP list sources -->
    <section>
      <h2 class="mb-3 font-semibold">
        {t('waf.reviewIPSources')}
        <span class="ml-2 font-mono text-xs font-normal text-gray-400">lists/allow.txt · lists/block.txt</span>
      </h2>
      {#if data.ip_lists.allow.length > 0 || data.ip_lists.block.length > 0}
        <div class="space-y-3 text-sm">
          {#if data.ip_lists.allow.length > 0}
            <div>
              <p class="mb-1 font-medium text-gray-600">{t('waf.allowListLabel')} ({data.status.allow_entries} {t('waf.entriesLabel')})</p>
              <div class="ml-4 space-y-1 text-xs text-gray-500">
                {#each data.ip_lists.allow as src (src.id)}
                  <p>
                    <a href={src.url} target="_blank" rel="noopener noreferrer" class="text-green-600 hover:underline break-all">{src.url}</a>
                    — {src.entries} entries{src.last_error ? ` ⚠ ${src.last_error}` : ''}
                  </p>
                {/each}
              </div>
            </div>
          {/if}
          {#if data.ip_lists.block.length > 0}
            <div>
              <p class="mb-1 font-medium text-gray-600">{t('waf.blockListLabel')} ({data.status.block_entries} {t('waf.entriesLabel')})</p>
              <div class="ml-4 space-y-1 text-xs text-gray-500">
                {#each data.ip_lists.block as src (src.id)}
                  <p>
                    <a href={src.url} target="_blank" rel="noopener noreferrer" class="text-green-600 hover:underline break-all">{src.url}</a>
                    — {src.entries} entries{src.last_error ? ` ⚠ ${src.last_error}` : ''}
                  </p>
                {/each}
              </div>
            </div>
          {/if}
        </div>
      {:else}
        <p class="text-sm text-gray-400">{t('waf.reviewNoEntries')}</p>
      {/if}
    </section>

    <hr />

    <!-- Coraza base config -->
    <section>
      <div class="mb-3 flex items-center justify-between gap-4">
        <h2 class="font-semibold">
          {t('waf.reviewCorazaConf')}
          <span class="ml-2 font-mono text-xs font-normal text-gray-400">@coraza.conf-recommended</span>
        </h2>
        <FormToggle id="coraza-comments" bind:value={hideCorazaComments} label={t('waf.hideComments')} />
      </div>
      <Editor readonly modelValue={toCodeBlock(corazaConfContent)} />
    </section>

    <hr />

    <!-- CRS setup -->
    <section>
      <div class="mb-3 flex items-center justify-between gap-4">
        <h2 class="font-semibold">
          {t('waf.reviewCRSSetup')}
          {#if data.crs_setup_file}
            <span class="ml-2 font-mono text-xs font-normal text-gray-400">{data.crs_setup_file}</span>
          {/if}
        </h2>
        <FormToggle id="crs-setup-comments" bind:value={hideCrsSetupComments} label={t('waf.hideComments')} />
      </div>
      <Editor readonly modelValue={toCodeBlock(crsSetupContent)} />
    </section>

    <hr />

    <!-- Custom rules -->
    <section>
      <div class="mb-3 flex items-center justify-between gap-4">
        <h2 class="font-semibold">
          {t('waf.reviewCustomConf')}
          <span class="ml-2 font-mono text-xs font-normal text-gray-400">custom.conf</span>
        </h2>
        <FormToggle id="custom-comments" bind:value={hideCustomComments} label={t('waf.hideComments')} />
      </div>
      <Editor readonly modelValue={toCodeBlock(customConfContent)} />
    </section>

    <hr />

    <!-- CRS rule files -->
    <section>
      <h2 class="mb-3 font-semibold">
        {t('waf.reviewCRSFiles')}
        <span class="ml-2 font-mono text-xs font-normal text-gray-400">@owasp_crs/*.conf</span>
      </h2>
      {#if data.crs_files && data.crs_files.length > 0}
        <ul class="list-inside list-disc space-y-1 text-sm text-gray-600">
          {#each data.crs_files as file (file)}
            <li class="flex items-center gap-2">
              <span>{file}</span>
              {#if data.crs_github_base}
                <a
                  href="{data.crs_github_base}/{file}"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="text-xs text-green-600 hover:underline"
                >GitHub ↗</a>
              {/if}
            </li>
          {/each}
        </ul>
      {:else}
        <p class="text-sm text-gray-400">{t('waf.reviewNoEntries')}</p>
      {/if}
    </section>
  </div>
{/if}
