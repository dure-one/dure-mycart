import { Page } from 'patchright'

import { ADMIN_EMAIL, ADMIN_PASSWORD, sessionRefreshToken } from './api'

/**
 * Hands the suite's admin session to a page, so the admin panel opens without
 * the sign-in form.
 *
 * Injects the refresh cookie so the layout guard's silent refresh succeeds and
 * stores the access token in the Svelte store. Sign-in is rate-limited together
 * with installation and payment; the session is established once and reused.
 */
export async function useAdminSession(page: Page, baseURL: string): Promise<void> {
  const refreshToken = await sessionRefreshToken(baseURL)
  const { hostname } = new URL(baseURL)
  await page.context().addCookies([{
    name: 'token',
    value: refreshToken,
    domain: hostname,
    path: '/api/sign/refresh',
    httpOnly: true,
    secure: false,
  }])
}

/**
 * Signs the admin panel in when the browser landed on the sign-in page.
 *
 * Used where the sign-in form is the thing under test, or where the server
 * belongs to the test rather than to the suite: the admin SPA redirects to
 * `/_/signin` whenever the session cookie is missing.
 */
export async function signInIfNeeded(page: Page, email = ADMIN_EMAIL, password = ADMIN_PASSWORD): Promise<void> {
  if (!page.url().includes('/_/signin')) {
    return
  }

  await page.locator('input[name="email"], input[type="email"]').fill(email)
  await page.locator('input[name="password"], input[type="password"]').fill(password)
  await page.locator('button[type="submit"]').click()
  await page.waitForURL('/_/**', { timeout: 10000 })
}
