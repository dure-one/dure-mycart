<script lang="ts">
  import { onMount } from 'svelte'
  import { page } from '$app/stores'
  import '../assets/app.css'
  import { Toaster } from 'svelte-sonner'
  import Alert from '$lib/components/Alert.svelte'
  import SvgSprite from '$lib/components/SvgSprite.svelte'
  import LoginDialog from '$lib/components/LoginDialog.svelte'
  import { mainSettingsStore } from '$lib/stores/main'
  import { loadData } from '$lib/utils/apiHelpers'
  import type { MainSettings } from '$lib/types/models'

  let { children } = $props()

  const showLoginDialog = $derived(!$page.url.pathname.endsWith('/install') && !$page.url.pathname.endsWith('/signin'))

  onMount(async () => {
    const settings = await loadData<MainSettings>('/api/_/settings/main', '')
    if (settings) {
      mainSettingsStore.set(settings)
    }
  })
</script>

<SvgSprite />
<Toaster position="bottom-right" />
<Alert />
{#if showLoginDialog}
  <LoginDialog />
{/if}
{@render children?.()}
