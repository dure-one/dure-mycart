<script lang="ts">
  interface Props {
    value?: string
  }
  let { value = $bindable('') }: Props = $props()
</script>

<!-- Admin shows address stored by customer; postcode search runs on site only -->
<input
  class="w-full rounded border border-gray-200 bg-gray-50 px-2 py-1 text-xs text-gray-500 dark:border-gray-700 dark:bg-gray-900"
  value={value}
  readonly
  placeholder="address (set by customer)"
/>
