import { test, expect, gotoApp } from '../../fixtures/test.js'
import type { Page } from '@playwright/test'

// The test double switches the tips off. Here the choice is removed before the first load only, so
// that a reload shows what the app itself saved.
async function asNewUser(page: Page, first = false) {
  await page.addInitScript(first => {
    if (sessionStorage.getItem('tips-test-started')) return
    sessionStorage.setItem('tips-test-started', 'yes')
    // the test double would switch a missing choice off again on reload
    if (first) localStorage.setItem('ui.tipsAtStart', 'true')
    else localStorage.removeItem('ui.tipsAtStart')
    if (!first) localStorage.setItem('ui.workspaceOpened', 'true')
  }, first)
}

test.describe('Tips', () => {
  test('do not cover the very first workspace', async ({ page }) => {
    await asNewUser(page, true)
    await gotoApp(page)
    const dialog = page.getByRole('dialog', { name: 'Tips' })
    await expect.poll(() => page.evaluate(() => localStorage.getItem('ui.workspaceOpened'))).toBe('true')
    await expect(dialog).toHaveCount(0)
    await page.reload()
    await expect(dialog).toBeVisible()
  })

  test('open at start with the two purposes, until switched off, and come back from Help', async ({ page }) => {
    await asNewUser(page)
    await gotoApp(page)
    const dialog = page.getByRole('dialog', { name: 'Tips' })
    await expect(dialog.getByRole('heading', { name: 'Two things Clear Signal checks' })).toBeVisible()

    await dialog.getByRole('checkbox', { name: /show tips when a workspace opens/ }).check()
    await page.keyboard.press('Escape')
    await expect(dialog).toHaveCount(0)
    await page.reload()
    await page.getByPlaceholder('https://api.example.com/endpoint').waitFor()
    await expect(dialog).toHaveCount(0)

    await page.getByRole('menuitem', { name: 'Help' }).click()
    await page.getByRole('menuitem', { name: 'Tips…' }).click()
    await expect(dialog.getByRole('checkbox', { name: /show tips when a workspace opens/ })).toBeChecked()
  })

  for (const theme of ['dark', 'light'] as const) {
    test(`every tip loads its picture and keeps its controls in view at 900 x 600 (${theme})`, async ({ page }) => {
      await page.setViewportSize({ width: 900, height: 600 })
      await asNewUser(page)
      await page.addInitScript(t => {
        const b = (window as unknown as Record<string, Record<string, unknown>>)['__bridge']
        ;(b['settings'] as Record<string, unknown>)['theme'] = t
      }, theme)
      await gotoApp(page)
      const dialog = page.getByRole('dialog', { name: 'Tips' })
      const total = Number((await dialog.getByText(/^\d+ of \d+$/).textContent())!.split(' of ')[1])
      let pictures = 0
      for (let i = 1; i <= total; i++) {
        await expect(dialog.getByText(`${i} of ${total}`)).toBeVisible()
        for (const name of ['Previous', 'Next', 'Close']) {
          await expect(dialog.getByRole('button', { name, exact: true })).toBeInViewport({ ratio: 1 })
        }
        await expect(dialog.getByRole('checkbox')).toBeInViewport({ ratio: 1 })
        const picture = dialog.locator('img')
        if (await picture.count()) {
          // a missing file would remove the picture, so what is there must have loaded
          await expect.poll(() => picture.evaluate((img: HTMLImageElement) => img.complete && img.naturalWidth > 0)).toBe(true)
          expect(await picture.getAttribute('src')).toContain(`-${theme}.png`)
          pictures++
        }
        if (i < total) await dialog.getByRole('button', { name: 'Next', exact: true }).click()
      }
      expect(pictures).toBe(9)
    })
  }
})
