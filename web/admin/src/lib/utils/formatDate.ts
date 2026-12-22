import { get } from 'svelte/store'
import { getDateFormat } from '$lib/config/dateFormats'
import { mainSettingsStore } from '$lib/stores/main'

function assembleParts(date: Date, code: string, locale: string, options: Intl.DateTimeFormatOptions): string {
  const p = Object.fromEntries(
    new Intl.DateTimeFormat(locale, options).formatToParts(date).map(x => [x.type, x.value])
  )
  const { year, month, day, hour, minute, dayPeriod } = p
  switch (code) {
    case 'iso':     return `${year}-${month}-${day} ${hour}:${minute}`
    case 'us':      return `${month}/${day}/${year} ${hour}:${minute} ${dayPeriod}`
    case 'uk':      return `${day}/${month}/${year} ${hour}:${minute}`
    case 'eu':      return `${day}.${month}.${year} ${hour}:${minute}`
    case 'jp':      return `${year}/${month}/${day} ${hour}:${minute}`
    case 'kr':      return `${year}.${month}.${day} ${hour}:${minute}`
    case 'cn':      return `${year}-${month}-${day} ${hour}:${minute}`
    case 'full-us': return `${month} ${day}, ${year} ${hour}:${minute} ${dayPeriod}`
    case 'full-eu': return `${day} ${month} ${year} ${hour}:${minute}`
    default:        return `${year}-${month}-${day} ${hour}:${minute}`
  }
}

export function formatDate(
  dateValue: string | number | null | undefined,
  formatCode?: string
): string {
  if (!dateValue) return ''
  try {
    const date = typeof dateValue === 'number' ? new Date(dateValue * 1000) : new Date(dateValue)
    const code = formatCode || get(mainSettingsStore).date_time_format || 'eu'
    const format = getDateFormat(code)
    if (!format) return assembleParts(date, 'iso', 'en-US', { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false })
    return assembleParts(date, code, format.locale || 'en-US', format.options)
  } catch {
    return String(dateValue)
  }
}
