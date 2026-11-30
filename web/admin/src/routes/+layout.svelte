<script lang="ts">
  import { onMount } from 'svelte'
  import { browser } from '$app/environment'
  import '../assets/app.css'
  import { Toaster } from 'svelte-sonner'
  import Alert from '$lib/components/Alert.svelte'
  import SvgSprite from '$lib/components/SvgSprite.svelte'
  import LoginDialog from '$lib/components/LoginDialog.svelte'
  import { mainSettingsStore } from '$lib/stores/main'
  import { loadData } from '$lib/utils/apiHelpers'
  import type { MainSettings } from '$lib/types/models'

  let { children } = $props()

  let showLoginDialog = $state(false)

  onMount(async () => {
    // Only show login dialog on authenticated pages (not install or signin)
    if (browser) {
      const pathname = window.location.pathname
      showLoginDialog = !pathname.includes('/install') && !pathname.includes('/signin')
    }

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
