import { get } from 'svelte/store'
import { settingsStore } from '$lib/stores/settings'

const FORMAT_OPTIONS: Record<string, { locale: string; options: Intl.DateTimeFormatOptions }> = {
  iso:      { locale: 'en-US', options: { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit',   minute: '2-digit', hour12: false } },
  us:       { locale: 'en-US', options: { year: 'numeric', month: '2-digit', day: '2-digit', hour: 'numeric',   minute: '2-digit', hour12: true  } },
  uk:       { locale: 'en-GB', options: { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit',   minute: '2-digit', hour12: false } },
  eu:       { locale: 'de-DE', options: { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit',   minute: '2-digit', hour12: false } },
  jp:       { locale: 'ja-JP', options: { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit',   minute: '2-digit', hour12: false } },
  kr:       { locale: 'ko-KR', options: { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit',   minute: '2-digit', hour12: false } },
  cn:       { locale: 'zh-CN', options: { year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit',   minute: '2-digit', hour12: false } },
  'full-us':{ locale: 'en-US', options: { year: 'numeric', month: 'long',    day: 'numeric', hour: 'numeric',   minute: '2-digit', hour12: true  } },
  'full-eu':{ locale: 'en-GB', options: { year: 'numeric', month: 'long',    day: 'numeric', hour: '2-digit',   minute: '2-digit', hour12: false } },
}

function assembleParts(date: Date, code: string, locale: string, options: Intl.DateTimeFormatOptions): string {
  const p = Object.fromEntries(new Intl.DateTimeFormat(locale, options).formatToParts(date).map(x => [x.type, x.value]))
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

export function formatScheduleDate(val: unknown, fieldType?: string): string {
  if (fieldType !== 'datetime') return String(val ?? '')
  if (!val) return ''
  const date = typeof val === 'number' ? new Date(val * 1000) : new Date(String(val))
  if (isNaN(date.getTime())) return String(val)
  return formatDate(Math.floor(date.getTime() / 1000))
}

export function formatDate(unixSeconds: number, formatCode?: string): string {
  if (!unixSeconds) return ''
  const code = formatCode || get(settingsStore)?.main?.date_time_format || 'eu'
  const fmt = FORMAT_OPTIONS[code] || FORMAT_OPTIONS['eu']
  try {
    return assembleParts(new Date(unixSeconds * 1000), code, fmt.locale, fmt.options)
  } catch {
    return new Date(unixSeconds * 1000).toISOString().slice(0, 16).replace('T', ' ')
  }
}
