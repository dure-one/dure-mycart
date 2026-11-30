import { test, expect } from '../fixtures/test.fixture'

test.describe('LoginDialog route exclusions', () => {
  test('LoginDialog hidden on install page', async ({ page }) => {
    await page.goto('/_/install')
    await page.waitForLoadState('domcontentloaded')

    // Dialog should not exist in DOM on install page
    const dialog = page.getByRole('dialog', { name: /session expired/i })
    await expect(dialog).not.toBeVisible()
  })

  test('LoginDialog hidden on signin page', async ({ page }) => {
    await page.goto('/_/signin')
    await page.waitForLoadState('domcontentloaded')

    // Dialog should not exist in DOM on signin page
    const dialog = page.getByRole('dialog', { name: /session expired/i })
    await expect(dialog).not.toBeVisible()
  })
})
