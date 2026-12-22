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

export function formatDate(unixSeconds: number, formatCode?: string): string {
  if (!unixSeconds) return ''
  const code = formatCode || get(settingsStore)?.main?.date_time_format || 'eu'
  const fmt = FORMAT_OPTIONS[code] || FORMAT_OPTIONS['eu']
  try {
    return new Date(unixSeconds * 1000).toLocaleString(fmt.locale, fmt.options)
  } catch {
    return new Date(unixSeconds * 1000).toISOString().slice(0, 16).replace('T', ' ')
  }
}
