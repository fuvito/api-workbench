import { test, expect, gotoApp, openTool } from '../../fixtures/test.js'
import type { Page } from '@playwright/test'
import { showAgentReadiness } from '../../fixtures/agentReadiness.js'

// A spec of 50,000 lines and the part of it one failure is about, served by the mock bridge.
async function withSpec(page: Page, theme: 'dark' | 'light') {
  await page.addInitScript(theme => {
    const w = window as unknown as Record<string, Record<string, Record<string, Record<string, unknown>>>>
    const b = (window as unknown as Record<string, Record<string, unknown>>)['__bridge']
    ;(b['settings'] as Record<string, unknown>)['theme'] = theme
    const svc = w['go']['main']['ConformanceService']
    const whole = Array.from({ length: 50_000 }, (_, i) => `      description: line ${i + 1} of a long spec`)
    whole[39_999] = '    delete:'
    svc['ViewSpec'] = () => Promise.resolve({
      name: 'shop.yaml', title: '', lines: whole, first: 1, markFrom: 0, markTo: 0, note: '', reformatted: false, refs: [],
      operations: [{ method: 'GET', path: '/items', line: 12 }, { method: 'DELETE', path: '/items/{id}', line: 40_000 }],
    })
    svc['ViewRunSpec'] = () => Promise.resolve({
      name: 'shop.yaml', title: 'GET /items/{id} → 200', first: 120, markFrom: 122, markTo: 126, note: '', reformatted: false, operations: [],
      lines: ['    get:', '      responses:', "        '200':", '          content:', '            application/json:', '              schema:', "                $ref: '#/components/schemas/Item'"],
      refs: [{ line: 126, ref: '#/components/schemas/Item', target: 300 }],
      sections: [{ title: 'Response 200 (application/json)', open: true, fields: [
        { name: 'id', type: 'integer', required: true },
        { name: 'name', type: 'string', required: true, marked: true },
      ] }],
    })
  }, theme)
}

for (const [width, placement] of [[1280, 'beside'], [900, 'over']] as const) {
  for (const theme of ['dark', 'light'] as const) {
    test(`a failure opens its lines of the spec, ${placement} the page at ${width} px, ${theme}`, async ({ page }) => {
      await page.setViewportSize({ width, height: 700 })
      await withSpec(page, theme)
      await gotoApp(page)
      await page.getByRole('button', { name: 'Conformance' }).click()
      await page.locator('#conf-spec').selectOption('/workspace/specs/shop.yaml')
      await page.getByRole('button', { name: 'Run conformance check' }).click()
      await page.getByRole('region', { name: 'Problems' }).getByRole('button', { name: /^GET/ }).click()
      await page.getByRole('button', { name: /^View in spec/ }).click()

      const panel = page.getByTestId('spec-panel')
      await expect(panel).toHaveAttribute('data-placement', placement)
      // the source comes first; the fields, with the one concerned marked, are one tab away
      await expect(panel.getByRole('tab', { name: 'Source' })).toHaveAttribute('aria-selected', 'true')
      await panel.getByRole('tab', { name: 'Structured' }).click()
      await expect(panel.locator('[data-marked]')).toContainText('name')
      await expect(panel.locator('[data-marked]')).toBeInViewport()
      await page.screenshot({ path: `test-results/spec-structured-${width}-${theme}.png` })
      await panel.getByRole('tab', { name: 'Source' }).click()
      await expect(panel.locator('[data-line="122"]')).toHaveAttribute('data-marked', 'true')
      await expect(panel.locator('[data-line="122"]')).toBeInViewport()
      // the method, a field name and a status code each have a colour of their own; a value has none
      const colour = (line: number, text: string) => panel.locator(`[data-line="${line}"]`).getByText(text, { exact: true }).evaluate(el => getComputedStyle(el).color)
      const colours = [await colour(120, 'get'), await colour(121, 'responses'), await colour(122, "'200'")]
      const plain = await panel.getByRole('region', { name: 'Spec source' }).evaluate(el => getComputedStyle(el).color)
      expect(new Set([...colours, plain]).size).toBe(4)
      await page.screenshot({ path: `test-results/spec-source-${width}-${theme}.png` })
      await expect(panel).toBeInViewport({ ratio: 1 })
      await page.keyboard.press('Escape')
      await expect(panel).toBeHidden()
    })
  }
}

test('View spec shows a whole long spec and jumps to an operation', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 700 })
  await withSpec(page, 'dark')
  await gotoApp(page)
  await openTool(page, 'Spec Report')
  const report = page.getByTestId('spec-report-page')
  const viewSpec = report.getByRole('button', { name: 'View spec' })
  await expect(viewSpec).toBeDisabled()
  await report.getByLabel('Spec in this workspace').selectOption('/workspace/specs/shop.yaml')
  await viewSpec.click()

  const panel = page.getByTestId('spec-panel')
  const find = panel.getByRole('textbox', { name: 'Find an operation' })
  await find.click()
  // Esc closes the list first, and only then the panel
  await page.keyboard.press('Escape')
  await expect(panel.getByRole('list', { name: 'Operations' })).toBeHidden()
  await expect(panel).toBeVisible()
  await find.click()
  await panel.getByRole('button', { name: /items\/\{id\}/ }).click()
  await expect(panel.locator('[data-line="40000"]')).toBeInViewport()
  await expect(panel.locator('[data-line="40000"]')).toHaveText(/delete:/)
  // the end is reached by scrolling, with only a screenful of lines in the page
  await panel.getByRole('region', { name: 'Spec source' }).evaluate(el => { el.scrollTop = el.scrollHeight })
  await expect(panel.locator('[data-line="50000"]')).toBeInViewport()
  expect(await panel.locator('[data-line]').count()).toBeLessThan(120)
})

test('Ctrl+F searches a whole long spec: count, next, previous and options', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 700 })
  await withSpec(page, 'dark')
  await gotoApp(page)
  await openTool(page, 'Spec Report')
  const report = page.getByTestId('spec-report-page')
  await report.getByLabel('Spec in this workspace').selectOption('/workspace/specs/shop.yaml')
  await report.getByRole('button', { name: 'View spec' }).click()
  const panel = page.getByTestId('spec-panel')
  await expect(panel.locator('[data-line="1"]')).toBeVisible()

  await page.keyboard.press('Control+f')
  const box = panel.getByRole('textbox', { name: 'Search text' })
  await expect(box).toBeFocused()
  await box.fill('line 4999')
  const count = panel.getByTestId('spec-search-count')
  // line 4999 and lines 49990 to 49999
  await expect(count).toHaveText('1/11')
  await expect(panel.locator('[data-line="4999"] mark[data-current]')).toBeInViewport()
  await box.press('Enter')
  await expect(count).toHaveText('2/11')
  await expect(panel.locator('[data-line="49990"] mark[data-current]')).toBeInViewport()
  await box.press('Shift+Enter')
  await box.press('Shift+Enter')
  await expect(count).toHaveText('11/11')
  await expect(panel.locator('[data-line="49999"] mark[data-current]')).toBeInViewport()
  await page.screenshot({ path: 'test-results/spec-search.png' })

  await box.press('Alt+w')
  await expect(panel.getByRole('button', { name: 'Words' })).toHaveAttribute('aria-pressed', 'true')
  await expect(count).toHaveText('1/1')
  await box.press('Alt+x')
  await box.fill('delete|DELETE')
  await box.press('Alt+c')
  await expect(count).toHaveText('1/1')
  await box.fill('nothing like this')
  await expect(count).toHaveText('no results')

  // Esc closes the search first, and only then the panel
  await box.press('Escape')
  await expect(box).toBeHidden()
  await expect(panel).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(panel).toBeHidden()
})

// a report whose finding names a place, so it has a link to it
async function showLocatedReport(page: Page) {
  await page.evaluate(() => {
    const svc = (window as unknown as { go: { main: { ConformanceService: Record<string, unknown> } } }).go.main.ConformanceService
    svc['SpecReport'] = () => Promise.resolve({ source: 'shop.yaml', loads: true, errors: 0, warnings: 1, possible: 0, groups: [{ check: 'CS-SPEC-001', title: 'Operation without an operationId', severity: 'warning', why: '', fix: '', callers: 'Keep calls in one place.', total: 1, items: [{ what: 'GET /items has no operationId.', fix: 'Add one.', line: 9, operation: 'GET /items' }] }] })
  })
  await openTool(page, 'Spec Report')
  const report = page.getByTestId('spec-report-page')
  await report.getByRole('radio', { name: 'Web address' }).click()
  await report.getByLabel('Web address of the spec').fill('https://api.example.com/openapi.yaml')
  await report.getByRole('button', { name: 'Show report' }).click()
  await report.getByText('Operation without an operationId').click()
}

// A finding about how the spec is written shows the lines, not only the tree of its fields.
for (const [name, show, method] of [['Agent Readiness', showAgentReadiness, 'ViewAgentSpec'], ['Spec Report', showLocatedReport, 'ViewReportSpec']] as const) {
  test(`${name}: View in spec opens on the spec's own lines`, async ({ page }) => {
    await page.setViewportSize({ width: 1280, height: 700 })
    await gotoApp(page)
    await page.evaluate(method => {
      const svc = (window as unknown as { go: { main: { ConformanceService: Record<string, unknown> } } }).go.main.ConformanceService
      svc[method] = () => Promise.resolve({
        name: 'shop.yaml', title: 'GET /items', first: 9, markFrom: 0, markTo: 0, note: '', reformatted: false, refs: [], operations: [],
        lines: ['    get:', '      operationId: listItems'],
        sections: [{ title: 'Response 200', fields: [{ name: 'id', type: 'integer' }] }],
      })
    }, method)
    await show(page)
    await page.getByRole('button', { name: /^View in spec/ }).first().click()

    const panel = page.getByTestId('spec-panel')
    await expect(panel.getByRole('region', { name: 'Spec source' })).toContainText('operationId: listItems')
    await panel.getByRole('tab', { name: 'Structured' }).click()
    await expect(panel.getByRole('region', { name: 'Spec fields' })).toContainText('id')
  })
}

test('How to fix and the spec take turns in one panel', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 700 })
  await gotoApp(page)
  await page.evaluate(() => {
    const svc = (window as unknown as { go: { main: { ConformanceService: Record<string, unknown> } } }).go.main.ConformanceService
    svc['ViewReportSpec'] = () => Promise.resolve({ name: 'shop.yaml', title: 'GET /items', first: 9, markFrom: 9, markTo: 9, note: '', reformatted: false, refs: [], operations: [], lines: ['    get:'] })
  })
  await showLocatedReport(page)
  await page.getByRole('button', { name: /^How to fix:/ }).click()

  const panel = page.getByTestId('spec-panel')
  await expect(panel.getByRole('region', { name: 'How to fix it' })).toContainText('Add one.')
  await expect(panel.getByRole('region', { name: 'If you only call this API' })).toContainText('Keep calls in one place.')
  await expect(panel.getByRole('button', { name: 'Copy for the provider' })).toBeInViewport()
  await expect(panel.getByRole('region', { name: 'Spec source' })).toHaveCount(0)
  await page.screenshot({ path: 'test-results/how-to-fix.png' })
  await panel.getByRole('button', { name: 'View in spec' }).click()
  await expect(panel.getByRole('region', { name: 'Spec source' })).toContainText('get:')
  await expect(panel.getByRole('region', { name: 'How to fix it' })).toHaveCount(0)
  await panel.getByRole('button', { name: 'How to fix' }).click()
  await expect(panel.getByRole('region', { name: 'What was found' })).toContainText('has no operationId')
  await page.keyboard.press('Escape')
  await expect(panel).toBeHidden()
})

test('the source folds by block, and Outline leaves the paths and methods', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 700 })
  await gotoApp(page)
  await page.evaluate(() => {
    const svc = (window as unknown as { go: { main: { ConformanceService: Record<string, unknown> } } }).go.main.ConformanceService
    const lines = ['openapi: 3.0.3', 'info:', '  title: Shop', '  version: "1"', 'paths:']
    const operations: { method: string; path: string; line: number }[] = []
    for (const name of ['items', 'orders', 'customers']) {
      lines.push(`  /${name}:`)
      for (const method of ['get', 'post']) {
        operations.push({ method: method.toUpperCase(), path: `/${name}`, line: lines.length + 1 })
        lines.push(`    ${method}:`, `      summary: ${method} ${name}`, '      responses:', "        '200':", '          description: OK')
      }
    }
    lines.push('components:', '  schemas:', '    Item:', '      type: object')
    svc['ViewSpec'] = () => Promise.resolve({ name: 'shop.yaml', title: '', lines, first: 1, markFrom: 0, markTo: 0, note: '', reformatted: false, refs: [], operations })
  })
  await openTool(page, 'Spec Report')
  const report = page.getByTestId('spec-report-page')
  await report.getByLabel('Spec in this workspace').selectOption('/workspace/specs/shop.yaml')
  await report.getByRole('button', { name: 'View spec' }).click()

  const source = page.getByTestId('spec-panel').getByRole('region', { name: 'Spec source' })
  await page.screenshot({ path: 'test-results/spec-fold-open.png' })
  await source.getByRole('button', { name: 'Fold line 2', exact: true }).click()
  await expect(source).not.toContainText('title: Shop')
  await source.getByRole('button', { name: 'Unfold line 2', exact: true }).click()
  await expect(source).toContainText('title: Shop')

  await page.getByRole('button', { name: 'Outline' }).click()
  await expect(source).toContainText('/orders:')
  await expect(source).not.toContainText('summary:')
  await expect(source).not.toContainText('type: object')
  await page.screenshot({ path: 'test-results/spec-fold-outline.png' })

  // a search opens the block that holds the match
  await page.keyboard.press('Control+f')
  await page.getByTestId('spec-panel').getByRole('search').getByRole('textbox').fill('post orders')
  await expect(source).toContainText('summary: post orders')
  await expect(source).not.toContainText('summary: get items')
  await page.getByRole('button', { name: 'Unfold all' }).click()
  await expect(source).toContainText('summary: get items')
})
