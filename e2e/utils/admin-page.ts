import { Page } from 'patchright'

import { ADMIN_EMAIL, ADMIN_PASSWORD, sessionToken } from './api'

/**
 * Hands the suite's admin session to a page, so the admin panel opens without
 * the sign-in form.
 *
 * Mocks window.fetch for the layout guard's silent-refresh call so it receives
 * the real access token without consuming the single-use refresh token from the
 * backend. The access token comes from the session global-setup established;
 * sign-in is rate-limited and the session is shared across all browser tests.
 */
export async function useAdminSession(page: Page, baseURL: string): Promise<void> {
  const token = await sessionToken(baseURL)
  await page.addInitScript((accessToken) => {
    const orig = window.fetch.bind(window)
    window.fetch = function(input, init) {
      const url = input instanceof Request ? input.url : String(input)
      if (url.endsWith('/api/sign/refresh') && init?.method === 'POST') {
        return Promise.resolve(new Response(
          JSON.stringify({ success: true, result: { access_token: accessToken } }),
          { status: 200, headers: { 'Content-Type': 'application/json' } }
        ))
      }
      return orig(input, init)
    }
  }, token)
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
