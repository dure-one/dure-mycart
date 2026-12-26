<script lang="ts">
  import { FormInput, FormSelect } from '$lib/components'
  import RemovableRow from '../../../routes/products/RemovableRow.svelte'
  import type { ScheduleConfig, ScheduleFieldDef } from '$lib/types/models'
  import { translate } from '$lib/i18n'

  let t = $derived($translate)

  const SCHEDULE_TYPE_OPTIONS: Record<string, string> = {
    KRP_COURIER: 'Courier',
    KRP_DEVELOP: 'Developer',
    KRP_FOOD: 'Restaurant',
    KRP_FREIGHT: 'Freight',
    KRP_LODGING: 'Lodging',
    KRP_MOVING: 'Moving',
    KRP_TAXI: 'Taxi',
  }

  const FIELD_TYPE_OPTIONS: Record<string, string> = {
    text: 'text',
    datetime: 'datetime',
    duration: 'duration',
    number: 'number',
  }

  const ROLE_OPTIONS = [
    { value: '', label: 'standard' },
    { value: 'product', label: 'product' },
    { value: 'category', label: 'category' },
  ]

  // Mirror of Go DefaultScheduleFields
  const FIELD_PRESETS: Record<string, ScheduleFieldDef[]> = {
    KRP_COURIER: [
      { key: 'transport_type', label: '배송종류/운송차종류', type: 'text', required: true, role: 'product' },
      { key: 'origin', label: '출발지', type: 'text', required: true },
      { key: 'destination', label: '도착지', type: 'text', required: true },
      { key: 'prep_time', label: '준비시간', type: 'duration', required: false, hide_from_customer: true },
      { key: 'depart_time', label: '출발시간', type: 'datetime', required: true },
      { key: 'duration', label: '소요시간', type: 'duration', required: true },
    ],
    KRP_DEVELOP: [
      { key: 'dev_type', label: '개발종류', type: 'text', required: true, role: 'product' },
      { key: 'completion_date', label: '개발완료날짜', type: 'datetime', required: true },
      { key: 'budget', label: '예산', type: 'number', required: true },
    ],
    KRP_FOOD: [
      { key: 'seat', label: '현장예약자리', type: 'text', required: true, role: 'product' },
      { key: 'food', label: '음식', type: 'text', required: true, role: 'category' },
      { key: 'prep_time', label: '준비시간', type: 'duration', required: false, hide_from_customer: true },
      { key: 'start_time', label: '시작시간', type: 'datetime', required: true },
    ],
    KRP_FREIGHT: [
      { key: 'vehicle_type', label: '운송차종류', type: 'text', required: true, role: 'product' },
      { key: 'cargo_type', label: '화물종류', type: 'text', required: true, role: 'category' },
      { key: 'origin', label: '출발지', type: 'text', required: true },
      { key: 'destination', label: '도착지', type: 'text', required: true },
      { key: 'prep_time', label: '준비시간', type: 'duration', required: false, hide_from_customer: true },
      { key: 'depart_time', label: '출발시간', type: 'datetime', required: true },
      { key: 'duration', label: '소요시간', type: 'duration', required: true },
    ],
    KRP_LODGING: [
      { key: 'room_type', label: '방종류', type: 'text', required: true, role: 'product' },
      { key: 'room_number', label: '방번호', type: 'text', required: true, role: 'category' },
      { key: 'prep_time', label: '준비시간', type: 'duration', required: false, hide_from_customer: true },
      { key: 'start_time', label: '시작시간', type: 'datetime', required: true },
      { key: 'end_time', label: '종료시간', type: 'datetime', required: true },
    ],
    KRP_MOVING: [
      { key: 'vehicle_type', label: '운송차종류', type: 'text', required: true, role: 'product' },
      { key: 'move_type', label: '이사종류', type: 'text', required: true, role: 'category' },
      { key: 'origin', label: '출발지', type: 'text', required: true },
      { key: 'destination', label: '도착지', type: 'text', required: true },
      { key: 'start_time', label: '시작시간', type: 'datetime', required: true },
    ],
    KRP_TAXI: [
      { key: 'vehicle_type', label: '운송차종류', type: 'text', required: true, role: 'product' },
      { key: 'origin', label: '출발지', type: 'text', required: true },
      { key: 'destination', label: '도착지', type: 'text', required: true },
      { key: 'depart_time', label: '출발시간', type: 'datetime', required: true },
      { key: 'duration', label: '소요시간', type: 'duration', required: true },
    ],
  }

  interface Props {
    value: ScheduleConfig | null | undefined
    onchange: (cfg: ScheduleConfig | null) => void
  }

  let { value, onchange }: Props = $props()

  let enabled = $state(value != null && value.krp_type !== '')
  let cfg = $state<ScheduleConfig>(
    value ?? { krp_type: '', mode: 'product', required: false, fields: [] }
  )
  let useSlots = $state(cfg.mode === 'slot')

  // Emit whenever config state changes
  $effect(() => {
    const _track = cfg.krp_type + cfg.mode + String(cfg.required) + JSON.stringify(cfg.fields)
    void _track
    if (enabled) onchange(JSON.parse(JSON.stringify(cfg)))
  })

  function toggleEnabled() {
    enabled = !enabled
    if (!enabled) onchange(null)
  }

  function toggleSlotMode() {
    useSlots = !useSlots
    cfg.mode = useSlots ? 'slot' : 'product'
  }

  function handleTypeChange(newType: string) {
    cfg.krp_type = newType
    const preset = FIELD_PRESETS[newType]
    if (preset) {
      cfg.fields = preset.map((f) => ({ ...f }))
    }
  }

  function addField() {
    cfg.fields = [...cfg.fields, { key: '', label: '', type: 'text', required: false }]
  }

  function removeField(i: number) {
    cfg.fields = cfg.fields.filter((_, idx) => idx !== i)
  }
</script>

<hr />
<div class="flex items-center gap-3">
  <p class="font-semibold">{t('products.scheduleConfig')}</p>
  <label class="flex items-center gap-1 text-sm text-zinc-600 dark:text-zinc-400 cursor-pointer">
    <input type="checkbox" checked={enabled} onchange={toggleEnabled} />
    {t('products.scheduleEnable')}
  </label>
</div>

{#if enabled}
  <div class="space-y-3 mt-2">
    <div class="flex gap-3 flex-wrap items-end">
      <FormSelect
        id="schedule_krp_type"
        title={t('products.scheduleType')}
        options={SCHEDULE_TYPE_OPTIONS}
        bind:value={cfg.krp_type}
        onchange={(e) => handleTypeChange((e.currentTarget as HTMLSelectElement).value)}
        ico="cube"
      />
      <label class="flex items-center gap-2 text-sm mb-2 cursor-pointer">
        <input type="checkbox" bind:checked={cfg.required} />
        {t('products.scheduleRequired')}
      </label>
      <label class="flex items-center gap-2 text-sm mb-2 cursor-pointer">
        <input type="checkbox" checked={useSlots} onchange={toggleSlotMode} />
        {t('products.scheduleSlotMode')}
      </label>
    </div>

    {#if !useSlots}
    {#each cfg.fields as field, i (field)}
      <RemovableRow onremove={() => removeField(i)}>
        <div class="flex gap-2 flex-wrap grow">
          <FormInput id="sf-key-{i}" title={t('products.scheduleFieldKey')} bind:value={field.key} />
          <FormInput id="sf-label-{i}" title={t('products.scheduleFieldLabel')} bind:value={field.label} />
          <FormSelect
            id="sf-type-{i}"
            title={t('products.scheduleFieldType')}
            options={FIELD_TYPE_OPTIONS}
            bind:value={field.type}
          />
          <div>
            <label for="sf-role-{i}" class="block text-xs text-gray-500 mb-1">{t('products.scheduleFieldRole')}</label>
            <select id="sf-role-{i}" bind:value={field.role}
              class="rounded border border-gray-300 px-2 py-1.5 text-sm dark:border-gray-600 dark:bg-gray-800">
              {#each ROLE_OPTIONS as opt (opt.value)}
                <option value={opt.value}>{opt.label}</option>
              {/each}
            </select>
          </div>
          <label class="flex items-center gap-1 text-sm mt-6 cursor-pointer">
            <input type="checkbox" bind:checked={field.required} />
            {t('products.scheduleFieldRequired')}
          </label>
          <label class="flex items-center gap-1 text-sm mt-6 cursor-pointer">
            <input type="checkbox" bind:checked={field.hide_from_customer} />
            {t('products.scheduleFieldHideFromCustomer')}
          </label>
        </div>
      </RemovableRow>
    {/each}

    <div class="flex justify-end">
      <button
        type="button"
        class="shrink-0 rounded-lg bg-gray-200 p-2 text-sm font-medium text-gray-700"
        onclick={addField}
      >
        {t('products.scheduleAddField')}
      </button>
    </div>
    {/if}
  </div>
{/if}
