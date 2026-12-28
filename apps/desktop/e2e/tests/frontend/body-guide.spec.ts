import { test, expect, gotoApp } from '../../fixtures/test.js'

test.describe('Request body against the spec', () => {
  test('shows by itself on the Body tab and leaves the editor usable, at 900 x 600', async ({ page }) => {
    await page.setViewportSize({ width: 900, height: 600 })
    await gotoApp(page)
    await page.evaluate(() => {
      (window as unknown as { __bridge: Record<string, unknown> }).__bridge.bodyGuide = {
        show: true, found: true, method: 'POST', path: '/orders/{shopId}', declares: true, shapes: false,
        fields: Array.from({ length: 14 }, (_, i) => ({ name: `customerReference${i}`, type: 'string', required: i < 2 })),
        unknown: ['nmae'], problems: ['quantity: value must be an integer'], unfilled: [],
      }
    })
    await page.getByRole('tab', { name: /^Body/ }).or(page.getByRole('button', { name: /^Body/ })).first().click()
    await page.locator('select').filter({ hasText: 'JSON' }).selectOption('json')
    const panel = page.getByRole('region', { name: 'From the spec' })
    await expect(panel).toContainText('quantity: value must be an integer')
    await expect(panel.getByText('quantity: value must be an integer')).toBeInViewport()
    const editor = page.getByPlaceholder('"key": "value"')
    expect((await editor.boundingBox())!.height).toBeGreaterThanOrEqual(60)
    if (process.env.SHOT) await page.screenshot({ path: process.env.SHOT })
    expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth + 1)).toBe(true)
  })
})
