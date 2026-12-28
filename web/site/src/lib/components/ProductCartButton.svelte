<script lang="ts">
  import { translate } from '$lib/i18n'

  let t = $derived($translate)

  interface Props {
    disabled: boolean
    onToggle: () => void
  }

  let { disabled, onToggle }: Props = $props()
</script>

<button
  onclick={onToggle}
  {disabled}
  class="w-full cursor-pointer border-4 border-black bg-green-500 px-8 py-4 text-lg font-black tracking-wider uppercase text-white transition-all duration-200 hover:-translate-x-1 hover:-translate-y-1 hover:shadow-[12px_12px_0px_0px_rgba(0,0,0,1)] disabled:cursor-not-allowed disabled:opacity-50"
>
  <span class="flex items-center justify-center gap-3">
    <svg class="h-6 w-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
      <use href="/assets/img/sprite.svg#plus" />
    </svg>
    <span>{t('product.addToCart')}</span>
  </span>
</button>
