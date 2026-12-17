import nprogress from 'nprogress'
import { get } from 'svelte/store'
import { accessToken, tokenExpired } from '$lib/stores/auth'
import type { ApiResponse, RequestOptions } from '$lib/types/api'
import { extractErrorMessage } from './errorExtractor'

const { start, done } = nprogress

export async function apiGet<T = any>(url: string): Promise<ApiResponse<T>> {
  return handleRequest<T>(url, {
    credentials: 'include',
    method: 'GET'
  })
}

export async function apiPost<T = any>(url: string, body?: any): Promise<ApiResponse<T>> {
  const options = createOptions('POST', body)
  return handleRequest<T>(url, options)
}

export async function apiUpdate<T = any>(url: string, body?: any): Promise<ApiResponse<T>> {
  const options = createOptions('PATCH', body)
  return handleRequest<T>(url, options)
}

export async function apiPut<T = any>(url: string, body?: any): Promise<ApiResponse<T>> {
  const options = createOptions('PUT', body)
  return handleRequest<T>(url, options)
}

export async function apiDelete<T = any>(url: string): Promise<ApiResponse<T>> {
  return handleRequest<T>(url, {
    credentials: 'include',
    method: 'DELETE'
  })
}

async function handleRequest<T = any>(url: string, options: RequestOptions, isRetry = false): Promise<ApiResponse<T>> {
  try {
    start()
    const token = get(accessToken)
    if (token) {
      options.headers = { ...(options.headers as Record<string, string>), Authorization: `Bearer ${token}` }
    }

    const response = await fetch(url, options)

    if (response.status === 401) {
      if (!isRetry) {
        const refreshed = await attemptRefresh()
        if (refreshed) {
          done()
          return handleRequest<T>(url, { ...options, headers: {} }, true)
        }
      }
      // Refresh failed or retry also 401 - show login dialog
      accessToken.set(null)
      if (typeof window !== 'undefined') {
        const pathname = window.location.pathname
        const isExcludedRoute = pathname.includes('/install') || pathname.includes('/signin')
        if (!isExcludedRoute) {
          tokenExpired.set(true)
        }
      }
      done()
      return { success: false, message: 'Session expired - please sign in again' } as ApiResponse<T>
    }

    if (response.status === 204) {
      return { success: true } as ApiResponse<T>
    }

    const text = await response.text()
    const data = text ? JSON.parse(text) : {}

    if (!response.ok) {
      const errorMessage = extractErrorMessage(data)
      return {
        success: false,
        message: errorMessage,
        result: data.result || data
      } as ApiResponse<T>
    }

    return data as ApiResponse<T>
  } catch (error) {
    if (error instanceof SyntaxError) {
      return {
        success: false,
        message: 'Invalid response format',
        result: error.message
      } as ApiResponse<T>
    }
    return {
      success: false,
      message: 'Network error',
      result: (error as Error).message
    } as ApiResponse<T>
  } finally {
    done()
  }
}

let refreshPromise: Promise<boolean> | null = null

async function attemptRefresh(): Promise<boolean> {
  if (refreshPromise) return refreshPromise
  refreshPromise = doRefresh().finally(() => { refreshPromise = null })
  return refreshPromise
}

async function doRefresh(): Promise<boolean> {
  try {
    const res = await fetch('/api/sign/refresh', {
      method: 'POST',
      credentials: 'include'
    })
    if (!res.ok) return false
    const data = await res.json()
    if (data?.success && data?.result?.access_token) {
      accessToken.set(data.result.access_token)
      return true
    }
  } catch {}
  return false
}

function createOptions(method: 'POST' | 'PATCH' | 'PUT', body?: any): RequestOptions {
  const options: RequestOptions = {
    credentials: 'include',
    method
  }

  if (body) {
    if (body instanceof FormData) {
      options.body = body
    } else if (typeof body === 'object' && Object.keys(body).length > 0) {
      options.body = JSON.stringify(body)
      options.headers = {
        'Content-Type': 'application/json'
      }
    } else {
      options.body = body
    }
  }

  return options
}
