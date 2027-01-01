import { test, expect, gotoApp, openTool } from '../../fixtures/test.js'

test.describe('Conformance page', () => {
  test('runs a read-only check and shows the totals and the violation', async ({ page }) => {
    await gotoApp(page)
    await page.getByRole('button', { name: 'Conformance' }).click()
    await expect(page.getByRole('heading', { name: 'Check an API against its spec' })).toBeVisible()
    await expect(page.getByRole('tab', { name: /Conformance/ })).toBeVisible()

    const run = page.getByRole('button', { name: 'Run conformance check' })
    await expect(run).toBeDisabled()

    await page.locator('#conf-spec').selectOption('/workspace/specs/shop.yaml')
    await expect(page.getByLabel(/^Base URL/)).toHaveValue('http://localhost:8120')
    await expect(page.getByTestId('conform-send-note')).toContainText('Will send 3 read requests. 2 write operations are skipped.')

    await run.click()
    const summary = page.getByRole('region', { name: 'Summary' })
    for (const label of ['Checked', 'Not checked', 'Passing', 'Failing']) await expect(summary).toContainText(label)
    await expect(summary).toContainText('read requests only')

    await expect(page.getByTestId('conform-headline')).toHaveText('1 of 5 operations break the spec')
    // One line per failure, visible at once; its details open beside the list.
    const line = page.getByRole('region', { name: 'Problems' }).getByRole('button', { name: /^GET \/items\/\{\{id\}\}: / })
    await expect(line).toContainText('"price" is text, the spec says number')
    await line.click()
    const problem = page.getByRole('article', { name: 'GET /items/{{id}} fails' })
    await expect(problem).toContainText('"price" is text, the spec says number')
    await expect(problem).toContainText('Send a number from the server')
    // The user can find it: where in the response, and where in the spec.
    await expect(problem.getByTestId('finding-where')).toHaveText('response body, field price')
    await expect(problem.getByTestId('finding-spec')).toHaveText('GET /items/{id} → response 200 → body schema')
    await expect(page.getByRole('region', { name: 'Passing operations' })).toContainText('/items')
    await expect(page.getByRole('region', { name: 'Not run' })).toContainText('write request, not sent')

    const runs = await page.evaluate(() => (window as unknown as { __bridge: { conformRuns: Array<{ allowWrites: boolean }> } }).__bridge.conformRuns)
    expect(runs).toHaveLength(1)
    expect(runs[0].allowWrites).toBe(false)
  })

  test('leads from the chosen spec to its report on the Spec Report page', async ({ page }) => {
    await gotoApp(page)
    await page.getByRole('button', { name: 'Conformance' }).click()
    await page.locator('#conf-spec').selectOption('/workspace/specs/shop.yaml')
    await page.getByRole('button', { name: 'Spec report', exact: true }).click()
    const report = page.getByTestId('spec-report-page')
    await expect(report.getByTestId('spec-report-verdict')).toHaveText('The spec loads: 0 errors, 1 warning')
    await expect(page.getByRole('button', { name: 'Spec Report', exact: true })).toHaveAttribute('aria-current', 'page')
    await report.getByText('Operation without an operationId').click()
    await expect(report).toContainText('line 7')
    await expect(report.getByRole('button', { name: 'Download Markdown' })).toBeVisible()
  })

  test('reports on a spec given by address, from the left bar', async ({ page }) => {
    await gotoApp(page)
    await openTool(page, 'Spec Report')
    const report = page.getByTestId('spec-report-page')
    await report.getByRole('radio', { name: 'Web address' }).click()
    await report.getByLabel('Web address of the spec').fill('https://specs.test/api.json')
    await report.getByRole('button', { name: 'Show report' }).click()
    await expect(report.getByTestId('spec-report-verdict')).toHaveText('The spec loads: 0 errors, 1 warning')
  })

  test('Agent Interoperability is its own page, apart from the two purposes', async ({ page }) => {
    await gotoApp(page)
    const rail = page.getByRole('navigation', { name: 'Activity' })
    const names = await rail.getByRole('button').evaluateAll(b => b.map(x => x.getAttribute('aria-label')))
    expect(names).toEqual(['Workspace', 'Requests', 'Scenarios', 'Conformance', 'Coverage', 'Spec Report', 'Agent Interoperability'])
    await openTool(page, 'Agent Interoperability')
    await page.getByTestId('sidebar-interop').getByRole('button', { name: /Agent readiness/ }).click()
    const report = page.getByTestId('agent-readiness-page')
    await expect(report.getByRole('heading', { level: 1, name: /^Agent readiness/ })).toBeVisible()
    await expect(page.getByRole('button', { name: 'Agent Interoperability', exact: true })).toHaveAttribute('aria-current', 'page')
    await report.getByLabel('Spec in this workspace').selectOption('/workspace/specs/shop.yaml')
    // choosing a spec reads nothing: the button does
    await expect(report.getByTestId('agent-readiness-verdict')).toHaveCount(0)
    await report.getByRole('button', { name: 'Check readiness' }).click()
    await expect(report.getByTestId('agent-readiness-verdict')).toHaveText('Needs work: 0 failures, 1 warning, 1 note')
    await expect(report).toContainText('Safety classes: 3 read-only, 2 changes data')
    await expect(report).toContainText('2 operations a person should confirm before an agent may call them')
    await report.getByText('Operation without a summary').click()
    await expect(report).toContainText('line 7')
    await expect(report.getByRole('button', { name: 'Download HTML' })).toBeVisible()
  })

  test('sending writes is an explicit choice and says how many', async ({ page }) => {
    await gotoApp(page)
    await page.getByRole('button', { name: 'Conformance' }).click()
    await page.locator('#conf-spec').selectOption('/workspace/specs/shop.yaml')

    await page.getByLabel(/Also send write requests/).check()
    await expect(page.getByTestId('conform-send-note')).toContainText('Will send 3 read and 2 write requests')

    await page.getByRole('button', { name: 'Run conformance check' }).click()
    await expect(page.getByRole('region', { name: 'Summary' })).toContainText('reads and writes')
    await expect(page.getByRole('region', { name: 'Not run' })).toHaveCount(0)
  })

  test('a base URL that is not on this computer needs confirmation', async ({ page }) => {
    await gotoApp(page)
    await page.getByRole('button', { name: 'Conformance' }).click()
    await page.locator('#conf-spec').selectOption('/workspace/specs/shop.yaml')
    await page.getByLabel(/^Base URL/).fill('https://api.example.com')

    const run = page.getByRole('button', { name: 'Run conformance check' })
    await expect(run).toBeDisabled()
    await page.getByRole('checkbox', { name: /not on your computer/ }).check()
    await expect(run).toBeEnabled()
    await run.click()
    await expect(page.getByRole('region', { name: 'Summary' })).toContainText('https://api.example.com')
  })

  test('negative probes are listed with the ones the server accepted', async ({ page }) => {
    await gotoApp(page)
    await page.getByRole('button', { name: 'Conformance' }).click()
    await page.locator('#conf-spec').selectOption('/workspace/specs/shop.yaml')
    await page.getByText('Options', { exact: true }).click()
    await page.getByLabel(/Also run negative probes/).check()
    await page.getByRole('button', { name: 'Run conformance check' }).click()
    await expect(page.getByRole('region', { name: 'Negative probes' })).toContainText('1 accepted by the server')
  })

  test('an operation whose example id the server does not have is not checked, not failed', async ({ page }) => {
    await page.addInitScript(() => { Object.assign((window as unknown as { __bridge: Record<string, unknown> }).__bridge, { conformNeedsId: true, conformExampleNotFound: true }) })
    await gotoApp(page)
    await page.getByRole('button', { name: 'Conformance' }).click()
    await page.locator('#conf-spec').selectOption('/workspace/specs/shop.yaml')
    await page.getByRole('button', { name: 'Run conformance check' }).click()
    await expect(page.getByTestId('conform-headline')).toHaveText('1 of 5 operations could not be checked')
    const line = page.getByRole('region', { name: 'Problems' }).getByRole('button', { name: /^GET \/items/ })
    await expect(line).toContainText('Not checked')
    await line.click()
    await expect(page.getByRole('article', { name: 'GET /items/{{id}} fails' })).toContainText('NOT CHECKED')
    await expect(page.getByRole('region', { name: 'Missing values' })).toHaveCount(0)
  })

  test('an operation with no value for a placeholder is not sent, and the user is told what to set', async ({ page }) => {
    await page.addInitScript(() => { (window as unknown as { __bridge: Record<string, unknown> }).__bridge['conformNeedsId'] = true })
    await gotoApp(page)
    await page.getByRole('button', { name: 'Conformance' }).click()
    await page.locator('#conf-spec').selectOption('/workspace/specs/shop.yaml')
    await page.getByRole('button', { name: 'Run conformance check' }).click()

    await expect(page.getByTestId('conform-headline')).toHaveText('1 of 5 operations could not be checked')
    const line = page.getByRole('region', { name: 'Problems' }).getByRole('button', { name: /^GET \/items\/\{\{id\}\}: / })
    await expect(line).toContainText('Not sent')
    await line.click()
    await expect(page.getByRole('article', { name: 'GET /items/{{id}} fails' })).toContainText('NOT SENT')
    await expect(page.getByRole('region', { name: 'Passing operations' })).not.toContainText('/items/{{id}}')
    await expect(page.getByRole('region', { name: 'Missing values' })).toContainText('no value for {{id}}')

    // One click puts the name in the overrides; typing a value and running again sends it.
    await page.getByRole('button', { name: 'Add these to Variable overrides' }).click()
    await expect(page.getByLabel('Variable overrides')).toHaveValue('id=')
    await page.getByLabel('Variable overrides').fill('id=1')
    await page.getByRole('button', { name: 'Run again' }).click()
    await expect(page.getByRole('region', { name: 'Missing values' })).toHaveCount(0)
    await expect(page.getByTestId('conform-headline')).toHaveText('1 of 5 operations break the spec')
  })

  test('Help > What We Check shows the catalog of checks', async ({ page }) => {
    await gotoApp(page)
    await page.getByRole('menuitem', { name: 'Help' }).click()
    await page.getByRole('menuitem', { name: 'What We Check…' }).click()

    await expect(page.getByRole('button', { name: 'What We Check' })).toBeVisible()

    // the table first: search it and open a row
    const search = page.getByRole('searchbox', { name: 'Search the checks' })
    await search.fill('uuid')
    await expect(page.getByRole('button', { name: 'CS-RESP-001' })).toHaveCount(0)
    await page.getByRole('button', { name: 'CS-GAP-001' }).click()
    await expect(page.getByText('email and uuid are not validated.')).toBeVisible()

    await page.getByRole('button', { name: 'Full document' }).click()
    await expect(page.getByRole('heading', { name: 'What Clear Signal checks' })).toBeVisible()
    const row = page.getByRole('row', { name: /CS-RESP-001/ })
    await expect(row).toContainText('Undeclared response status')
    await expect(row).toContainText('caught')
    await expect(page.getByRole('row', { name: /CS-GAP-001/ })).toContainText('not caught')

    // Back to the guide and forward again keeps working.
    await page.getByRole('button', { name: 'User Guide' }).click()
    await expect(page.getByText('A guide.')).toBeVisible()
    await page.getByRole('button', { name: 'What We Check' }).click()
    await expect(page.getByRole('row', { name: /CS-RESP-001/ })).toBeVisible()
    await page.getByRole('button', { name: 'Search', exact: true }).click()
    await expect(search).toBeVisible()
  })

  test('Get CLI command carries the page choices, read-only included', async ({ page }) => {
    await gotoApp(page)
    await page.getByRole('button', { name: 'Conformance' }).click()
    await page.locator('#conf-spec').selectOption('/workspace/specs/shop.yaml')
    await page.getByText('Options', { exact: true }).click()
    await page.getByLabel('Tags').fill('items, orders')
    await page.getByLabel(/Also run negative probes/).check()
    await page.getByRole('button', { name: 'Get CLI command' }).click()

    await expect(page.getByRole('heading', { name: 'Build a clrsig command' })).toBeVisible()
    const command = page.getByTestId('cli-command')
    await expect(command).toContainText('clrsig conform specs/shop.yaml')
    await expect(command).toContainText('--base-url http://localhost:8120')
    await expect(command).toContainText('--env environments/local.yaml')
    await expect(command).toContainText('--tags items,orders')
    await expect(command).toContainText('--negative')
    await expect(command).toContainText('--read-only')
  })

  test('Help > Dev Servers > Start Conformance Server is one step, like the Demo Server', async ({ page }) => {
    await gotoApp(page)
    await page.getByRole('menuitem', { name: 'Help' }).click()
    await page.getByRole('menuitem', { name: 'Dev Servers' }).hover()
    await expect(page.getByRole('menuitem', { name: 'Open Conformance Workspace' })).toHaveCount(0)
    await page.getByRole('menuitem', { name: 'Start Conformance Server' }).click()

    // The Conformance page opens and the server shows in the status bar.
    await expect(page.getByRole('heading', { name: 'Check an API against its spec' })).toBeVisible()
    await expect(page.getByText('Conformance :8120')).toBeVisible()

    await page.getByRole('menuitem', { name: 'Help' }).click()
    await page.getByRole('menuitem', { name: 'Dev Servers' }).hover()
    await expect(page.getByRole('menuitem', { name: 'Stop Conformance Server' })).toBeVisible()
  })

  test('Help > Dev Servers > the Contract Validation Server starts, shows in the status bar and stops', async ({ page }) => {
    await gotoApp(page)
    const devServers = async () => {
      await page.getByRole('menuitem', { name: 'Help' }).click()
      await page.getByRole('menuitem', { name: 'Dev Servers' }).hover()
    }
    await devServers()
    await page.getByRole('menuitem', { name: 'Start Contract Validation Server' }).click()
    await expect(page.getByText('Contract :8140')).toBeVisible()

    // only one dev server workspace at a time
    await devServers()
    await expect(page.getByRole('menuitem', { name: 'Start Conformance Server' })).toBeDisabled()
    await page.getByRole('menuitem', { name: 'Stop Contract Validation Server' }).click()
    await expect(page.getByText('Contract :8140')).toHaveCount(0)
  })

  test('with writes ticked the command has no --read-only', async ({ page }) => {
    await gotoApp(page)
    await page.getByRole('button', { name: 'Conformance' }).click()
    await page.locator('#conf-spec').selectOption('/workspace/specs/shop.yaml')
    await page.getByLabel(/Also send write requests/).check()
    await page.getByRole('button', { name: 'Get CLI command' }).click()
    const command = page.getByTestId('cli-command')
    await expect(command).toContainText('clrsig conform specs/shop.yaml')
    await expect(command).not.toContainText('--read-only')
  })
})
