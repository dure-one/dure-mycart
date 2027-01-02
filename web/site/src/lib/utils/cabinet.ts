/**
 * Asks the server whether this shop has a customer cabinet at all.
 *
 * Uses /api/settings (public, no auth) instead of /api/customer/me so that
 * unauthenticated visitors never trigger a 401 → refresh chain on signin and
 * signup pages. The account.enabled field is deliberately excluded from the
 * settings cache (see settingsStore.withoutCabinet), so this always reads the
 * live value from the DB.
 *
 * Only an explicit false turns the cabinet off. Any error keeps it on, because
 * a buyer whose connection dropped should not be told the shop has no cabinet.
 */
export async function cabinetAvailable(): Promise<boolean> {
  try {
    const res = await fetch('/api/settings')
    if (!res.ok) return true
    const data = await res.json()
    return data?.result?.account?.enabled !== false
  } catch {
    return true
  }
}
