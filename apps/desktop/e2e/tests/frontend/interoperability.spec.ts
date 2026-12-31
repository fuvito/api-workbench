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
  await area.getByRole('button', { name: 'Try it on a public test server' }).click()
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
  await area.getByRole('button', { name: 'Try it on a public demo server' }).click()
  await area.getByLabel('Server', { exact: true }).selectOption({ label: 'Proceptio demo (older MCP)' })
  await area.getByText('clrsig mcp check https://proceptio.com/api/demo/mcp', { exact: true }).click()
  await expect(area.getByText('Copied')).toBeVisible()
  expect(await page.evaluate(() => navigator.clipboard.readText())).toBe('clrsig mcp check https://proceptio.com/api/demo/mcp')
  await area.getByLabel('Server', { exact: true }).selectOption({ label: 'mockmcp demo (newest MCP)' })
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
  await area.getByRole('button', { name: 'Try it on a public server' }).click()
  await area.getByRole('button', { name: 'Fill in this agent' }).click()
  await expect(area.getByLabel('Address')).toHaveValue('https://app.mockmcp.com/servers/fpFnWsRviXla/mcp')
  await area.getByLabel('Address').fill('https://x.test/mcp')
  await area.getByRole('button', { name: 'Run all checks' }).click()
  await expect(area.getByTestId('overview-verdict')).toBeInViewport()
  await expect(area.getByTestId('overview-result')).toContainText('CS-MCP-015')
  await area.getByRole('button', { name: 'Open MCP' }).click()
  await expect(page.getByTestId('mcp-check').getByLabel('Address')).toHaveValue('https://x.test/mcp')
})

