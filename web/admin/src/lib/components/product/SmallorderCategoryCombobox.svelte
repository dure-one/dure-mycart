<script lang="ts">
  import { Combobox } from 'bits-ui'
  import { apiGet } from '$lib/utils/api'
  import type { FlatCategory } from '$lib/types/models'

  interface Props {
    value?: string
    onchange?: (id: string) => void
  }
  let { value = $bindable(''), onchange }: Props = $props()

  type Item = { value: string; label: string; depth: number }
  let items = $state<Item[]>([])
  let inputValue = $state('')
  let loaded = $state(false)

  async function loadCategories() {
    if (loaded) return
    loaded = true
    const sysRes = await apiGet<{ systems: { id: string; name: string; is_shopify: boolean }[] }>(
      '/api/_/category-systems'
    )
    if (!sysRes.success || !sysRes.result?.systems) return
    const all: Item[] = []
    // Skip Shopify systems — their IDs don't match the <len(15)> route constraint
    for (const sys of sysRes.result.systems.filter((s) => !s.is_shopify)) {
      const catRes = await apiGet<{ categories: FlatCategory[] }>(
        `/api/_/category-systems/${sys.id}/categories/flat`
      )
      if (catRes.success && catRes.result?.categories) {
        for (const cat of catRes.result.categories) {
          all.push({
            value: cat.id,
            // indent with non-breaking spaces by depth
            label: '\u00a0'.repeat(cat.depth * 2) + cat.name,
            depth: cat.depth,
          })
        }
      }
    }
    items = all
  }

  // Emit onchange when selection changes
  $effect(() => {
    if (value) onchange?.(value)
  })

  const allItems = $derived(items.map((i) => ({ value: i.value, label: i.label })))
  const selectedLabel = $derived(items.find((i) => i.value === value)?.label?.trimStart() ?? '')
  const filtered = $derived(
    inputValue
      ? items.filter((i) => i.label.toLowerCase().includes(inputValue.toLowerCase()))
      : items
  )

  // Load eagerly when value is pre-set (e.g. editing a saved product)
  $effect(() => {
    if (value && !loaded) loadCategories()
  })

  // Keep inputValue in sync with the selected label
  $effect(() => {
    if (selectedLabel) inputValue = selectedLabel
  })
</script>

<Combobox.Root
  type="single"
  bind:value
  items={allItems}
  inputValue={inputValue}
  onOpenChange={(o) => {
    if (o) {
      loadCategories()
      inputValue = ''
    } else {
      inputValue = selectedLabel
    }
  }}
>
  <div class="relative">
    <Combobox.Input
      class="w-36 rounded border border-gray-300 px-1.5 py-1 text-xs dark:border-gray-600 dark:bg-gray-800"
      placeholder="category…"
      oninput={(e) => { inputValue = (e.target as HTMLInputElement).value }}
    />
    <Combobox.Content
      class="absolute z-50 mt-1 max-h-48 w-56 overflow-auto rounded border border-gray-200 bg-white shadow-lg dark:border-gray-700 dark:bg-gray-900"
    >
      {#if filtered.length === 0}
        <div class="px-2 py-1 text-xs text-gray-400">No categories</div>
      {/if}
      {#each filtered as item (item.value)}
        <Combobox.Item
          value={item.value}
          label={item.label}
          class="cursor-pointer px-2 py-1 text-xs hover:bg-gray-100 dark:hover:bg-gray-800 data-highlighted:bg-gray-100 dark:data-highlighted:bg-gray-800"
        >
          {item.label}
        </Combobox.Item>
      {/each}
    </Combobox.Content>
  </div>
</Combobox.Root>
