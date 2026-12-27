<script lang="ts">
  import { Calendar, DayGrid, TimeGrid, List, ResourceTimeGrid, ResourceTimeline, Interaction } from '@event-calendar/core'
  import '@event-calendar/core/index.css'
  import type { ScheduleEvent } from '$lib/types/models'
  import { loadData } from '$lib/utils/apiHelpers'
  import { translate } from '$lib/i18n'

  interface Props {
    onevent?: (cartId: string) => void
  }
  let { onevent }: Props = $props()
  let t = $derived($translate)

  function statusColor(status: string): string {
    if (status === 'paid') return '#10b981'
    if (status === 'failed' || status === 'expired') return '#ef4444'
    return '#3b82f6'
  }

  function fmt(d: Date): string { return d.toISOString().slice(0, 10) }

  let loading = $state(false)
  let windowWidth = $state(typeof window !== 'undefined' ? window.innerWidth : 1200)
  $effect(() => {
    const handler = () => { windowWidth = window.innerWidth }
    window.addEventListener('resize', handler)
    return () => window.removeEventListener('resize', handler)
  })
  let narrow = $derived(windowWidth < 700)

  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  let options: any = $state({
    view: narrow ? 'timeGridDay' : 'timeGridWeek',
    height: '640px',
    headerToolbar: narrow
      ? { start: 'title', center: '', end: 'prev,next timeGridDay,listWeek,dayGridMonth' }
      : { start: 'prev,next today', center: 'title', end: 'dayGridMonth,timeGridWeek,timeGridDay,listWeek resourceTimeGridWeek,resourceTimelineWeek' },
    views: { resourceTimeGridWeek: { columnWidth: '110px' } },
    nowIndicator: true,
    editable: false,
    selectable: false,
    dayMaxEvents: true,
    slotMinTime: '06:00',
    slotMaxTime: '22:00',
    scrollTime: '08:00',
    resources: [] as { id: string; title: string }[],
    events: [] as any[],
    datesSet: async (info: { start: Date; end: Date }) => {
      loading = true
      try {
        const result = await loadData<{ events: ScheduleEvent[] }>(
          `/api/_/carts/schedule?start=${fmt(info.start)}&end=${fmt(info.end)}`,
          t('carts.failedToLoad')
        )
        const evs = result?.events ?? []
        const seen = new Set<string>()
        const resources: { id: string; title: string }[] = []
        for (const ev of evs) {
          const names = ev.product_names ?? []
          if (ev.product_id && !seen.has(ev.product_id)) {
            seen.add(ev.product_id)
            resources.push({ id: ev.product_id, title: names[0] ?? ev.product_id })
          }
        }
        options.resources = resources
        options.events = evs.map(ev => {
          const names = ev.product_names ?? []
          return {
            id: ev.cart_id,
            resourceId: ev.product_id,
            start: ev.event_time,
            end: ev.event_end ?? ev.event_time,
            title: ev.email.split('@')[0] + (names[0] ? ` · ${names[0]}` : ''),
            color: statusColor(ev.payment_status),
            extendedProps: { cart_id: ev.cart_id },
          }
        })
      } finally {
        loading = false
      }
    },
    eventClick: (info: { event: { extendedProps: { cart_id: string } } }) => {
      onevent?.(info.event.extendedProps.cart_id)
    },
  })

  $effect(() => {
    options.headerToolbar = narrow
      ? { start: 'title', center: '', end: 'prev,next timeGridDay,listWeek,dayGridMonth' }
      : { start: 'prev,next today', center: 'title', end: 'dayGridMonth,timeGridWeek,timeGridDay,listWeek resourceTimeGridWeek,resourceTimelineWeek' }
  })

  $effect(() => {
    options.buttonText = (text: Record<string, string>) => ({
      ...text,
      listWeek: t('carts.calendarList'),
      resourceTimeGridWeek: t('carts.calendarResources'),
      resourceTimelineWeek: t('carts.calendarTimeline'),
    })
  })
</script>

{#if loading}
  <div class="flex items-center justify-center py-8 text-gray-500">{t('carts.calendarLoading')}</div>
{/if}

<Calendar plugins={[DayGrid, TimeGrid, List, ResourceTimeGrid, ResourceTimeline, Interaction]} {options} />
