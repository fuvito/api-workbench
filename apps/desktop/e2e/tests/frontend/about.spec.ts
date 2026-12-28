import { test, expect, gotoApp } from '../../fixtures/test.js'

test.describe('About', () => {
  test('every third-party link is shown whole, at 900 x 600', async ({ page }) => {
    await page.setViewportSize({ width: 900, height: 600 })
    await gotoApp(page)
    await page.getByRole('menuitem', { name: 'Help', exact: true }).click()
    await page.getByRole('menuitem', { name: /About/ }).click()
    await page.getByRole('button', { name: 'Legal', exact: true }).click()
    const links = page.locator('button[title^="https://"]')
    await expect(links).toHaveCount(12)
    expect(await links.evaluateAll(all => all.filter(b => b.scrollWidth > b.clientWidth + 1 || b.getBoundingClientRect().right > b.parentElement!.getBoundingClientRect().right + 1).length)).toBe(0)
  })
})
