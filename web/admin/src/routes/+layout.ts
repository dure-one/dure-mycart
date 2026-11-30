import { redirect } from '@sveltejs/kit'
import { browser } from '$app/environment'
import { resolve } from '$app/paths'
import { get } from 'svelte/store'
import { accessToken } from '$lib/stores/auth'
import type { LayoutLoad } from './$types'

// Cache keys and TTLs
const INSTALL_STATUS_KEY = 'mycart:install_status'
const INSTALL_STATUS_TTL = 5 * 60 * 1000 // 5 minutes
const VERSION_KEY = 'mycart:version'
const VERSION_TTL = 60 * 60 * 1000 // 1 hour

interface CachedData<T> {
  data: T
  timestamp: number
}

function getCached<T>(key: string, ttl: number): T | null {
  if (!browser) return null
  try {
    const cached = localStorage.getItem(key)
    if (!cached) return null

    const parsed: CachedData<T> = JSON.parse(cached)
    if (Date.now() - parsed.timestamp > ttl) {
      localStorage.removeItem(key)
      return null
    }
    return parsed.data
  } catch {
    return null
  }
}

function setCache<T>(key: string, data: T): void {
  if (!browser) return
  try {
    const cached: CachedData<T> = {
      data,
      timestamp: Date.now()
    }
    localStorage.setItem(key, JSON.stringify(cached))
  } catch {
    // Ignore storage errors
  }
}

function clearCache(key: string): void {
  if (!browser) return
  try {
    localStorage.removeItem(key)
  } catch {
    // Ignore
  }
}

export const load: LayoutLoad = async ({ url, fetch }) => {
  const pathname = url.pathname

  if (pathname.endsWith('/signin') || pathname.endsWith('/install')) {
    return {}
  }

  if (!browser) {
    return {}
  }

  // Check install status before auth (cached)
  try {
    let installStatus = getCached<any>(INSTALL_STATUS_KEY, INSTALL_STATUS_TTL)
    if (!installStatus) {
      const statusResponse = await fetch('/api/install/status', {
        method: 'GET',
        credentials: 'include'
      })
      if (statusResponse.ok) {
        installStatus = await statusResponse.json()
        setCache(INSTALL_STATUS_KEY, installStatus)
      }
    }
    if (installStatus && !installStatus?.result?.installed) {
      throw redirect(302, resolve("/install"))
    }
  } catch (error) {
    if (error && typeof error === 'object' && 'status' in error && (error as any).status === 302) {
      throw error
    }
  }

  // If the in-memory access token is still present (same-tab navigation),
  // skip the round-trip to the refresh endpoint.
  if (get(accessToken)) {
    return {}
  }

  // Page reload or first visit: attempt a silent token refresh. The browser
  // attaches the HttpOnly refresh cookie automatically (credentials: include).
  try {
    const res = await fetch('/api/sign/refresh', {
      method: 'POST',
      credentials: 'include'
    })
    if (res.ok) {
      const data = await res.json()
      if (data?.success && data?.result?.access_token) {
        accessToken.set(data.result.access_token)
        return {}
      }
    }
  } catch {}

  throw redirect(302, resolve("/signin"))
}
