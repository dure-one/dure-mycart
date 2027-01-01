<script lang="ts">
  import { FormSelect } from '$lib/components'
  import SmallorderCategoryCombobox from './SmallorderCategoryCombobox.svelte'
  import type { ScheduleConfig, ScheduleFieldDef } from '$lib/types/models'
  import { translate } from '$lib/i18n'

  let t = $derived($translate)

  const KRP_I18N_KEYS: Record<string, string> = {
    KRP_COURIER: 'scheduleKRPCourier',
    KRP_DEVELOP: 'scheduleKRPDevelop',
    KRP_FOOD: 'scheduleKRPFood',
    KRP_FREIGHT: 'scheduleKRPFreight',
    KRP_LODGING: 'scheduleKRPLodging',
    KRP_MOVING: 'scheduleKRPMoving',
    KRP_PUBLISHING: 'scheduleKRPPublishing',
    KRP_TAXI: 'scheduleKRPTaxi',
  }

  let scheduleTypeOptions = $derived(
    Object.fromEntries(
      Object.entries(KRP_I18N_KEYS).map(([k, i18nKey]) => [k, t(`products.${i18nKey}`)])
    )
  )

  const ISO8601_RE = /^P(?:\d+Y)?(?:\d+M)?(?:\d+W)?(?:\d+D)?(?:T(?:\d+H)?(?:\d+M)?(?:\d+(?:\.\d+)?S)?)?$/

  function isDurationValid(v: string): boolean {
    if (!v) return true
    return ISO8601_RE.test(v) && v !== 'P' && v !== 'PT'
  }

  const COMBINED_ROLE_OPTIONS = [
    { value: 'text', label: 'text' },
    { value: 'datetime', label: 'datetime' },
    { value: 'duration', label: 'duration' },
    { value: 'number', label: 'number' },
    { value: 'formula', label: 'formula' },
    { value: 'product', label: 'product' },
    { value: 'smallorder', label: 'smallorder' },
    { value: 'address', label: 'address' },
  ]

  const ROLE_VALUES = new Set(['product', 'smallorder', 'address'])

  function getMergedValue(field: ScheduleFieldDef): string {
    return field.role ? field.role : (field.type || 'text')
  }

  function setFromMerged(field: ScheduleFieldDef, v: string) {
    if (ROLE_VALUES.has(v)) {
      field.role = v as ScheduleFieldDef['role']
      field.type = 'text'
    } else {
      field.role = '' as ScheduleFieldDef['role']
      field.type = v as ScheduleFieldDef['type']
    }
  }

  // Mirror of Go DefaultScheduleFields
  const FIELD_PRESETS: Record<string, ScheduleFieldDef[]> = {
    KRP_COURIER: [
      { key: 'transport_type', label: '배송종류/운송차종류', type: 'text', required: true, role: 'product' },
      { key: 'origin', label: '출발지', type: 'text', required: true, role: 'address' },
      { key: 'destination', label: '도착지', type: 'text', required: true, role: 'address' },
      { key: 'prep_time', label: '준비시간', type: 'duration', required: false, hide_from_customer: true },
      { key: 'depart_time', label: '출발시간', type: 'datetime', required: true },
    ],
    KRP_DEVELOP: [
      { key: 'dev_type', label: '개발종류', type: 'text', required: true, role: 'product' },
      { key: 'completion_date', label: '개발완료날짜', type: 'datetime', required: true },
      { key: 'budget', label: '예산', type: 'number', required: true },
    ],
    KRP_FOOD: [
      { key: 'seat', label: '현장예약자리', type: 'text', required: true, role: 'product' },
      { key: 'food', label: '음식', type: 'text', required: true, role: 'smallorder' },
      { key: 'prep_time', label: '준비시간', type: 'duration', required: false, hide_from_customer: true },
      { key: 'start_time', label: '시작시간', type: 'datetime', required: true },
    ],
    KRP_FREIGHT: [
      { key: 'vehicle_type', label: '운송차종류', type: 'text', required: true, role: 'product' },
      { key: 'cargo_type', label: '화물종류', type: 'text', required: true, role: 'smallorder' },
      { key: 'origin', label: '출발지', type: 'text', required: true, role: 'address' },
      { key: 'destination', label: '도착지', type: 'text', required: true, role: 'address' },
      { key: 'prep_time', label: '준비시간', type: 'duration', required: false, hide_from_customer: true },
      { key: 'depart_time', label: '출발시간', type: 'datetime', required: true },
    ],
    KRP_LODGING: [
      { key: 'room_type', label: '방종류', type: 'text', required: true, role: 'product' },
      { key: 'room_number', label: '방번호', type: 'text', required: true, role: 'smallorder' },
      { key: 'prep_time', label: '준비시간', type: 'duration', required: false, hide_from_customer: true },
      { key: 'start_time', label: '시작시간', type: 'datetime', required: true },
      { key: 'end_time', label: '종료시간', type: 'datetime', required: true },
    ],
    KRP_MOVING: [
      { key: 'vehicle_type', label: '운송차종류', type: 'text', required: true, role: 'product' },
      { key: 'move_type', label: '이사종류', type: 'text', required: true, role: 'smallorder' },
      { key: 'origin', label: '출발지', type: 'text', required: true, role: 'address' },
      { key: 'destination', label: '도착지', type: 'text', required: true, role: 'address' },
      { key: 'start_time', label: '시작시간', type: 'datetime', required: true },
    ],
    KRP_PUBLISHING: [],
    KRP_TAXI: [
      { key: 'vehicle_type', label: '운송차종류', type: 'text', required: true, role: 'product' },
      { key: 'origin', label: '출발지', type: 'text', required: true, role: 'address' },
      { key: 'destination', label: '도착지', type: 'text', required: true, role: 'address' },
      { key: 'depart_time', label: '출발시간', type: 'datetime', required: true },
      { key: 'duration', label: '소요시간', type: 'duration', required: true },
    ],
  }

  interface Props {
    value: ScheduleConfig | null | undefined
    onchange: (cfg: ScheduleConfig | null) => void
    lockedKrpType?: string
  }

  let { value, onchange, lockedKrpType = '' }: Props = $props()

  let enabled = $state(!!lockedKrpType || (value != null && value.krp_type !== ''))
  let cfg = $state<ScheduleConfig>(
    value ?? { krp_type: '', mode: 'product', required: false, fields: [] }
  )

  // Normalize legacy 'category' role → 'smallorder' on load
  if (cfg.fields.some((f) => f.role === 'category')) {
    cfg.fields = cfg.fields.map((f) => ({
      ...f,
      role: (f.role === 'category' ? 'smallorder' : f.role) as ScheduleFieldDef['role'],
    }))
  }

  // Emit whenever config state changes
  $effect(() => {
    const _track = cfg.krp_type + String(cfg.required) + JSON.stringify(cfg.fields)
    void _track
    if (enabled) onchange(JSON.parse(JSON.stringify(cfg)))
  })

  // When a KRP category is selected, force-enable and lock the schedule type.
  $effect(() => {
    if (lockedKrpType) {
      enabled = true
      if (cfg.krp_type !== lockedKrpType) {
        handleTypeChange(lockedKrpType)
      }
    }
  })

  function toggleEnabled() {
    if (lockedKrpType) return
    enabled = !enabled
    if (!enabled) onchange(null)
  }

  function handleTypeChange(newType: string) {
    cfg.krp_type = newType
    const preset = FIELD_PRESETS[newType]
    if (preset) {
      cfg.fields = preset.map((f) => ({ ...f }))
    }
  }

  function isPresetField(field: ScheduleFieldDef): boolean {
    const preset = FIELD_PRESETS[cfg.krp_type] ?? []
    return preset.some((p) => p.key === field.key)
  }

  function addField() {
    cfg.fields = [...cfg.fields, { key: '', label: '', type: 'text', required: false, role: 'smallorder' }]
  }

  function removeField(i: number) {
    cfg.fields = cfg.fields.filter((_, idx) => idx !== i)
  }
</script>

<hr />
<div class="flex items-center gap-3">
  <p class="font-semibold">{t('products.scheduleConfig')}</p>
  <label class="flex items-center gap-1 text-sm text-zinc-600 dark:text-zinc-400 cursor-pointer">
    <input type="checkbox" checked={enabled} onchange={toggleEnabled} disabled={!!lockedKrpType} />
    {t('products.scheduleEnable')}
  </label>
</div>

{#if enabled}
  <div class="space-y-2 mt-2">
    <div class="flex gap-3 flex-wrap items-end">
      <FormSelect
        id="schedule_krp_type"
        title={t('products.scheduleType')}
        options={scheduleTypeOptions}
        bind:value={cfg.krp_type}
        onchange={(e) => handleTypeChange((e.currentTarget as HTMLSelectElement).value)}
        ico="cube"
        disabled={!!lockedKrpType}
      />
    </div>

    {#each cfg.fields as field, i (field.key || i)}
      {@const preset = isPresetField(field)}
      <div class="flex gap-1.5 items-center flex-wrap rounded border {preset ? 'border-zinc-200 bg-zinc-50 dark:border-zinc-700 dark:bg-zinc-900' : 'border-gray-200 dark:border-gray-700'} px-2 py-1.5">
        {#if preset}
          <span class="text-zinc-400 shrink-0 text-xs select-none" title="preset field">🔒</span>
        {/if}
        <!-- key -->
        <input
          class="w-24 rounded border border-gray-300 px-1.5 py-1 text-xs dark:border-gray-600 dark:bg-gray-800 disabled:opacity-50 disabled:cursor-not-allowed"
          placeholder="key"
          value={field.key}
          disabled={preset}
          oninput={(e) => { if (!preset) field.key = (e.target as HTMLInputElement).value }}
        />
        <!-- label: editable even for preset fields -->
        <input
          class="w-28 rounded border border-gray-300 px-1.5 py-1 text-xs dark:border-gray-600 dark:bg-gray-800"
          placeholder="label"
          value={field.label}
          oninput={(e) => { field.label = (e.target as HTMLInputElement).value }}
        />
        <!-- type/role merged -->
        <select
          class="rounded border border-gray-300 px-1.5 py-1 text-xs dark:border-gray-600 dark:bg-gray-800 disabled:opacity-50 disabled:cursor-not-allowed"
          value={getMergedValue(field)}
          disabled={preset}
          onchange={(e) => { if (!preset) setFromMerged(field, (e.target as HTMLSelectElement).value) }}
        >
          {#each COMBINED_ROLE_OPTIONS as opt (opt.value)}
            <option value={opt.value}>{opt.label}</option>
          {/each}
        </select>
        <!-- required -->
        <label class="flex items-center gap-0.5 text-xs cursor-pointer">
          <input type="checkbox" checked={field.required} disabled={preset}
            onchange={(e) => { if (!preset) field.required = (e.target as HTMLInputElement).checked }} />
          req
        </label>
        <!-- hide: editable even for preset fields -->
        <label class="flex items-center gap-0.5 text-xs cursor-pointer">
          <input type="checkbox" checked={field.hide_from_customer ?? false}
            onchange={(e) => { field.hide_from_customer = (e.target as HTMLInputElement).checked }} />
          hide
        </label>
        <!-- default value -->
        <div class="flex flex-col gap-0.5">
          <input
            class="w-24 rounded border px-1.5 py-1 text-xs dark:bg-gray-800 {field.type === 'duration' && !isDurationValid(field.default_value ?? '') ? 'border-red-400' : 'border-gray-300 dark:border-gray-600'}"
            placeholder={field.type === 'formula' ? 'e.g. distance * price' : t('products.scheduleFieldDefaultValue')}
            value={field.default_value ?? ''}
            oninput={(e) => { field.default_value = (e.target as HTMLInputElement).value }}
          />
          {#if field.type === 'duration' && !isDurationValid(field.default_value ?? '')}
            <span class="text-xs text-red-500">ISO 8601 (e.g. PT30M)</span>
          {/if}
        </div>
        <!-- smallorder: category selector -->
        {#if field.role === 'smallorder'}
          <SmallorderCategoryCombobox
            value={field.source_category_id ?? ''}
            onchange={(id) => { field.source_category_id = id }}
          />
        {/if}
        <!-- trash — custom fields only -->
        {#if !preset}
          <button type="button" class="ml-auto text-red-400 hover:text-red-600 text-xs px-1 shrink-0" onclick={() => removeField(i)}>✕</button>
        {/if}
      </div>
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
  </div>
{/if}
