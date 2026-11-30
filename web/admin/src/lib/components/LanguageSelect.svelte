<script lang="ts">
	import { Select } from 'bits-ui'
	import SvgIcon from './SvgIcon.svelte'
	import { locale, availableLocales, translate, type Locale } from '$lib/i18n'

	interface Props {
		className?: string
	}

	let { className = '' }: Props = $props()

	let t = $derived($translate)
	let currentLocale = $derived($locale)
	let locales = $derived($availableLocales)

	function handleChange(newValue: string | undefined) {
		if (newValue) {
			locale.set(newValue as Locale)
		}
	}
</script>

<Select.Root
	type="single"
	value={currentLocale}
	items={locales.map(l => ({ value: l.code, label: l.name }))}
	onValueChange={handleChange}
>
	<Select.Trigger
		class="relative inline-flex cursor-pointer items-center gap-1.5 rounded px-3 py-2 text-gray-500 transition-colors hover:bg-gray-200 hover:text-gray-700 {className}"
		aria-label={t('settings.language')}
	>
		<SvgIcon name="glob-alt" stroke="currentColor" className="h-5 w-5 shrink-0" />
		<Select.Value class="text-sm" placeholder={locales.find(l => l.code === currentLocale)?.name || currentLocale} />
		<svg
			class="h-4 w-4 ml-auto"
			viewBox="0 0 24 24"
			fill="none"
			stroke="currentColor"
			stroke-width="1.5"
			stroke-linecap="round"
			aria-hidden="true"
		>
			<path d="M6 9l6 6 6-6" />
		</svg>
	</Select.Trigger>

	<Select.Content
		class="z-50 min-w-[8rem] overflow-hidden rounded-md border border-gray-200 bg-white p-1 shadow-lg dark:border-gray-700 dark:bg-gray-800"
	>
		{#each locales as loc (loc.code)}
			<Select.Item
				value={loc.code}
				label={loc.name}
				class="relative flex cursor-pointer select-none items-center rounded-sm px-3 py-2 text-sm outline-none transition-colors hover:bg-gray-100 focus:bg-gray-100 dark:hover:bg-gray-700 dark:focus:bg-gray-700 data-[disabled]:pointer-events-none data-[disabled]:opacity-50"
			>
				{loc.name}
			</Select.Item>
		{/each}
	</Select.Content>
</Select.Root>
