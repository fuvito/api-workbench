import { test, expect, gotoApp, openTool } from '../../fixtures/test.js'

test('Agent Interoperability checks a gRPC agent and calls a method only when asked', async ({ page }) => {
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  await page.getByTestId('sidebar-interop').getByRole('button', { name: /^gRPC/ }).click()
  const area = page.getByTestId('grpc-check')
  const side = page.getByTestId('sidebar-interop')
  await expect(side.getByRole('button', { name: /gRPC/ })).toHaveAttribute('aria-pressed', 'true')

  await area.getByLabel('Address').fill('localhost:50051')
  await area.getByRole('button', { name: 'Check', exact: true }).click()
  const result = area.getByTestId('grpc-result')
  await expect(area.getByTestId('grpc-verdict')).toBeInViewport()
  await expect(result).toContainText('Answers as gRPC')
  await expect(result).not.toContainText('EchoReply of 7 bytes')

  await result.getByRole('button', { name: 'Use sandbox.echo.v1.EchoAgent/Echo' }).click()
  await expect(area.getByRole('textbox', { name: 'Method' })).toBeInViewport()
  await area.getByRole('button', { name: 'Call method' }).click()
  await expect(area.getByTestId('grpc-result')).toContainText('EchoReply of 7 bytes')

  await side.getByRole('button', { name: /Agent readiness/ }).click()
  await expect(page.getByTestId('agent-readiness-page')).toBeVisible()
  await side.getByRole('button', { name: /gRPC/ }).click()
  await expect(area.getByLabel('Address')).toHaveValue('localhost:50051')
})

test('the help on the gRPC page fills in a public test server', async ({ page }) => {
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  await page.getByTestId('sidebar-interop').getByRole('button', { name: /^gRPC/ }).click()
  const area = page.getByTestId('grpc-check')
  await area.getByRole('button', { name: 'Try it on a test server' }).click()
  await area.getByRole('button', { name: 'Fill in a call that works' }).click()
  await expect(area.getByLabel('Address')).toHaveValue('grpcb.in:443')
  await expect(area.getByRole('button', { name: 'Call method' })).toBeEnabled()
})

test('the MCP screen lists tools and calls one only when asked', async ({ page }) => {
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  await page.getByTestId('sidebar-interop').getByRole('button', { name: /MCP/ }).click()
  const area = page.getByTestId('mcp-check')

  await page.context().grantPermissions(['clipboard-read', 'clipboard-write'])
  await area.getByRole('button', { name: 'Try it on a test server' }).click()
  await area.getByLabel('Server', { exact: true }).selectOption({ label: 'Proceptio demo (older MCP)' })
  await area.getByText('clrsig mcp check https://proceptio.com/api/demo/mcp', { exact: true }).click()
  await expect(area.getByText('Copied')).toBeVisible()
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe('clrsig mcp check https://proceptio.com/api/demo/mcp')
  await expect(area.getByLabel('Address')).toHaveValue('https://proceptio.com/api/demo/mcp')
  await area.getByLabel('Server', { exact: true }).selectOption({ label: 'mockmcp demo (newest MCP)' })
  await expect(area.getByLabel('Address')).toHaveValue('https://app.mockmcp.com/servers/fpFnWsRviXla/mcp')
  await area.getByRole('button', { name: 'Fill in a call that works' }).click()
  await area.getByRole('button', { name: 'Check', exact: true }).click()
  await expect(area.getByTestId('mcp-verdict')).toBeInViewport()
  await expect(area.getByTestId('mcp-result')).not.toContainText('part(s) of content')

  await area.getByRole('button', { name: 'Use findOrder' }).click()
  await area.getByRole('button', { name: 'Call tool' }).click()
  await expect(area.getByTestId('mcp-result')).toContainText('part(s) of content')
})

test('the overview runs every check and opens a protocol with the address filled in', async ({ page }) => {
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  const area = page.getByTestId('overview-check')
  await area.getByRole('button', { name: 'Try it on a test agent' }).click()
  await area.getByRole('button', { name: 'Fill in this agent' }).click()
  await expect(area.getByLabel('Address')).toHaveValue('https://app.mockmcp.com/servers/fpFnWsRviXla/mcp')
  await area.getByLabel('Address').fill('https://x.test/mcp')
  await area.getByRole('button', { name: 'Run all checks' }).click()
  await expect(area.getByTestId('overview-verdict')).toBeInViewport()
  await expect(area.getByTestId('overview-result')).toContainText('CS-MCP-015')
  await area.getByRole('button', { name: 'Open MCP' }).click()
  await expect(page.getByTestId('mcp-check').getByLabel('Address')).toHaveValue('https://x.test/mcp')
})

test('an agent that cannot be spoken to is not shown as fine', async ({ page }) => {
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  const area = page.getByTestId('overview-check')
  await area.getByLabel('Address').fill('https://card-only.test')
  await area.getByRole('button', { name: 'Run all checks' }).click()
  await expect(area.getByTestId('overview-verdict')).toContainText('Could not check')
  await expect(area.getByRole('row', { name: /^Speaks the protocol/ })).toContainText('Could not check')
})

test('the A2A screen sends a message only when asked and says the versions', async ({ page }) => {
  await gotoApp(page)
  await page.getByRole('navigation', { name: 'Activity' }).getByRole('button', { name: 'Agent Interoperability' }).click()
  await page.getByTestId('sidebar-interop').getByRole('button', { name: /A2A/ }).click()
  const area = page.getByTestId('a2a-check')
  await area.getByRole('button', { name: 'Try it on a test agent' }).click()
  await area.getByRole('button', { name: 'Fill in this agent' }).click()
  await expect(area.getByLabel('Address')).toHaveValue('http://127.0.0.1:50080')
  await area.getByRole('button', { name: 'Check', exact: true }).click()
  await expect(area.getByTestId('a2a-result')).toContainText('Versions it speaks: 1.0')
  await expect(area.getByTestId('a2a-result')).toContainText('Find order')
  await expect(area.getByTestId('a2a-result')).not.toContainText('You said')
  await area.getByRole('button', { name: 'Send message' }).click()
  await expect(area.getByTestId('a2a-result')).toContainText('You said: hello')
})

test('a saved agent fills Overview, and after a run its state can be recorded', async ({ page }) => {
  await gotoApp(page)
  await page.getByRole('navigation', { name: 'Activity' }).getByRole('button', { name: 'Agent Interoperability' }).click()
  const area = page.getByTestId('overview-check')
  await area.getByRole('combobox', { name: /Saved agent/ }).selectOption({ label: 'Orders agent' })
  await expect(area.getByLabel('Address', { exact: true })).toHaveValue('https://agent.example.com/mcp')
  await expect(area.getByLabel('Environment variable 1')).toHaveValue('ORDERS_TOKEN')
})

test('Discovery & Capability shows what the last run found, and sends you to Overview before that', async ({ page }) => {
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  const side = page.getByTestId('sidebar-interop')
  await side.getByRole('button', { name: /Discovery & Capability/ }).click()
  await page.getByRole('button', { name: 'Go to Overview' }).click()
  const area = page.getByTestId('overview-check')
  await area.getByLabel('Address').fill('https://x.test/mcp')
  await area.getByRole('button', { name: 'Run all checks' }).click()
  await expect(area.getByTestId('overview-verdict')).toBeVisible()
  await side.getByRole('button', { name: /Discovery & Capability/ }).click()
  await expect(page.getByRole('table', { name: 'Capabilities' }).getByRole('row', { name: /Prompts MCP No Yes, though not declared/ })).toBeVisible()
  await page.getByRole('button', { name: 'Run again' }).click()
  await expect(page.getByRole('button', { name: 'Run again' })).toBeEnabled()
  await page.getByRole('button', { name: 'Clear' }).click()
  await expect(page.getByRole('button', { name: 'Go to Overview' })).toBeVisible()
})

// jumping to the result must scroll the result's box only: the tab around it has no scroll bar to get back with
test('after a run in a short window, only the result scrolls', async ({ page }) => {
  await page.setViewportSize({ width: 1200, height: 600 })
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  const area = page.getByTestId('overview-check')
  await area.getByLabel('Address').fill('https://x.test/mcp')
  await area.getByRole('button', { name: 'Run all checks' }).click()
  await expect(area.getByTestId('overview-verdict')).toBeInViewport()
  const shifted = await page.getByTestId('interoperability-page').evaluate(e => [e.scrollTop, e.parentElement!.scrollTop])
  expect(shifted).toEqual([0, 0])
})

test('the REST and WebSocket screens check an address, and a message goes only when asked', async ({ page }) => {
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  const side = page.getByTestId('sidebar-interop')
  await side.getByRole('button', { name: /^REST/ }).click()
  const rest = page.getByTestId('rest-check')
  await rest.getByLabel('Address').fill('http://x.test/api')
  await rest.getByRole('button', { name: 'Check', exact: true }).click()
  await expect(rest.getByTestId('rest-result')).toContainText('GET answered 200')

  await side.getByRole('button', { name: /^WebSocket/ }).click()
  const ws = page.getByTestId('ws-check')
  await ws.getByLabel('Address').fill('ws://x.test/socket')
  await ws.getByRole('textbox', { name: 'Message' }).fill('hello')
  await ws.getByRole('button', { name: 'Check', exact: true }).click()
  await expect(ws.getByTestId('ws-result')).not.toContainText('a reply of')
  await ws.getByRole('button', { name: 'Send message' }).click()
  await expect(ws.getByTestId('ws-result')).toContainText('a reply of 5 bytes')
})

test('Schema & Data shows what the tools take, after a run', async ({ page }) => {
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  const side = page.getByTestId('sidebar-interop')
  const area = page.getByTestId('overview-check')
  await area.getByLabel('Address').fill('https://x.test/mcp')
  await area.getByRole('button', { name: 'Run all checks' }).click()
  await expect(area.getByTestId('overview-verdict')).toBeVisible()
  await side.getByRole('button', { name: /Schema & Data/ }).click()
  const data = page.getByRole('region', { name: 'MCP data' })
  await data.getByText('takes 1 field(s)').click()
  await expect(data.getByRole('row', { name: /createdAt string/ })).toBeVisible()
})

test('Identity & Security shows who got in, after a run', async ({ page }) => {
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  const side = page.getByTestId('sidebar-interop')
  const area = page.getByTestId('overview-check')
  await area.getByLabel('Address').fill('https://x.test/mcp')
  await area.getByRole('button', { name: 'Run all checks' }).click()
  await expect(area.getByTestId('overview-verdict')).toBeVisible()
  await side.getByRole('button', { name: /Identity & Security/ }).click()
  await expect(page.getByRole('region', { name: 'MCP identity' })).toBeVisible()
})

test('Lifecycle & Resilience says what to run, then shows what was found', async ({ page }) => {
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  const side = page.getByTestId('sidebar-interop')
  await side.getByRole('button', { name: /Lifecycle & Resilience/ }).click()
  await expect(page.getByText('how it handles sessions, tasks and broken messages')).toBeVisible()
  await side.getByRole('button', { name: /Overview/ }).click()
  const area = page.getByTestId('overview-check')
  await area.getByLabel('Address').fill('https://x.test/mcp')
  await area.getByRole('button', { name: 'Run all checks' }).click()
  await expect(area.getByTestId('overview-verdict')).toBeVisible()
  await side.getByRole('button', { name: /Lifecycle & Resilience/ }).click()
  await expect(page.getByRole('region', { name: 'MCP lifecycle' })).toBeVisible()
})

test('Invocation & Execution runs the calls of a saved agent', async ({ page }) => {
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  await page.getByTestId('sidebar-interop').getByRole('button', { name: /Invocation & Execution/ }).click()
  await page.getByRole('combobox', { name: 'Agent', exact: true }).selectOption({ label: 'Orders agent' })
  await page.getByLabel(/^Send it again/).check()
  await expect(page.getByLabel('Field that must stay the same (optional)')).toBeVisible()
  await page.getByRole('button', { name: 'Run calls' }).click()
  await expect(page.getByText('find: answered, as expected')).toBeVisible()
})

test('Open takes the variables of a saved agent to the protocol screen', async ({ page }) => {
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  const area = page.getByTestId('overview-check')
  await area.getByRole('combobox', { name: /Saved agent/ }).selectOption({ label: 'Orders agent' })
  await expect(area.getByLabel('Environment variable 1')).toHaveValue('ORDERS_TOKEN')
  await area.getByRole('button', { name: 'Run all checks' }).click()
  await area.getByRole('button', { name: 'Open MCP' }).click()
  await expect(page.getByTestId('mcp-check').getByLabel('Environment variable 1')).toHaveValue('ORDERS_TOKEN')
})

test('Invocation & Execution asks before it drops unsaved calls', async ({ page }) => {
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  await page.getByTestId('sidebar-interop').getByRole('button', { name: /Invocation & Execution/ }).click()
  const agent = page.getByRole('combobox', { name: 'Agent', exact: true })
  await agent.selectOption({ label: 'Orders agent' })
  await page.getByLabel('Input (JSON)').fill('{"id":"2"}')
  await agent.selectOption({ label: 'Billing agent' })
  await page.getByRole('button', { name: 'Stay' }).click()
  await expect(page.getByLabel('Input (JSON)')).toHaveValue('{"id":"2"}')
  await agent.selectOption({ label: 'Billing agent' })
  await page.getByRole('button', { name: 'Discard and switch' }).click()
  await expect(page.getByRole('alertdialog')).toBeHidden()
  await expect(page.getByLabel('Input (JSON)')).toHaveValue('{"id":"1"}')
})

test('a call whose check could not be made reads Not checked', async ({ page }) => {
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  await page.getByTestId('sidebar-interop').getByRole('button', { name: /Invocation & Execution/ }).click()
  await page.getByRole('combobox', { name: 'Agent', exact: true }).selectOption({ label: 'Orders agent' })
  await page.getByLabel(/^Send it again/).check()
  await page.getByLabel('Field that must stay the same (optional)').fill('order_id')
  await page.getByRole('button', { name: 'Run calls' }).click()
  await expect(page.getByRole('region', { name: 'Call 1' })).toContainText('Not checked')
  await expect(page.getByRole('region', { name: 'Call 1' })).not.toContainText('Passed')
})

test('Run again repeats a gRPC check and shows the new run on its screen', async ({ page }) => {
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  // each check answers with its own number, so an old result on screen would show
  await page.evaluate(() => {
    const app = (window as unknown as { go: { main: { GrpcService: { CheckGrpc: (input: unknown) => Promise<{ report: { verdictText: string } }> } } } }).go.main.GrpcService
    const answer = app.CheckGrpc
    let run = 0
    app.CheckGrpc = async input => {
      const out = await answer(input)
      out.report.verdictText = `answer number ${++run}`
      return out
    }
  })
  const side = page.getByTestId('sidebar-interop')
  await side.getByRole('button', { name: /^gRPC/ }).click()
  const area = page.getByTestId('grpc-check')
  await area.getByLabel('Address').fill('localhost:50051')
  await area.getByRole('button', { name: 'Check', exact: true }).click()
  await expect(area.getByTestId('grpc-result')).toContainText(/answer number 1/i)

  await side.getByRole('button', { name: /Identity & Security/ }).click()
  await page.getByRole('button', { name: 'Run again' }).click()
  await expect(page.getByRole('button', { name: 'Run again' })).toBeEnabled()

  await side.getByRole('button', { name: /^gRPC/ }).click()
  await expect(area.getByTestId('grpc-result')).toContainText(/answer number 2/i)
})

test('every screen is in the side panel at 1280 x 800, and its title is the entry clicked', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 })
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  const side = page.getByTestId('sidebar-interop')
  await expect(side.getByRole('button', { name: /^Agent readiness/ })).toBeInViewport({ ratio: 1 })
  await expect(side.getByRole('region', { name: 'Results' }).getByRole('button')).toHaveCount(4)
  for (const name of ['Overview', 'REST', 'Identity & Security', 'Invocation & Execution', 'Agent readiness']) {
    await side.getByRole('button', { name: new RegExp(`^${name}`) }).click()
    await expect(page.getByRole('heading', { level: 1, name: new RegExp(`^${name}`) }).filter({ visible: true })).toBeVisible()
  }
})

test('five protocols fit a 900 x 600 window, with the findings above the table', async ({ page }) => {
  await page.setViewportSize({ width: 900, height: 600 })
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  await page.evaluate(() => {
    type Output = { report: { checks: { name: string }[] } }
    const service = (window as unknown as { go: { main: { OverviewService: { CheckOverview: (input: unknown) => Promise<Output> } } } }).go.main.OverviewService
    const answer = service.CheckOverview
    service.CheckOverview = async input => {
      const out = await answer(input)
      out.report.checks = ['REST', 'MCP', 'WebSocket', 'gRPC', 'A2A'].map(name => ({ ...out.report.checks[0], name }))
      return out
    }
  })
  // the widest of the usual fonts: other systems set the same words wider than this one
  await page.addStyleTag({ content: '* { font-family: Verdana, "DejaVu Sans", sans-serif !important }' })
  const area = page.getByTestId('overview-check')
  await area.getByLabel('Address').fill('https://agent.example.com/mcp')
  await area.getByRole('button', { name: 'Run all checks' }).click()
  const table = area.getByRole('table', { name: 'Checks' })
  await expect(table.getByRole('columnheader', { name: 'A2A' })).toBeVisible()
  expect(await table.evaluate(t => t.parentElement!.scrollWidth - t.parentElement!.clientWidth)).toBeLessThanOrEqual(0)
})
