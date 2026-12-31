import { test, expect, gotoApp, openTool } from '../../fixtures/test.js'

test('Agent Interoperability checks a gRPC agent and calls a method only when asked', async ({ page }) => {
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  const area = page.getByTestId('interoperability-page')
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
  await expect(area.getByTestId('agent-readiness-page')).toBeVisible()
  await side.getByRole('button', { name: /gRPC/ }).click()
  await expect(area.getByLabel('Address')).toHaveValue('localhost:50051')
})

test('the help on the gRPC page fills in a public test server', async ({ page }) => {
  await gotoApp(page)
  await openTool(page, 'Agent Interoperability')
  const area = page.getByTestId('interoperability-page')
  await area.getByRole('button', { name: 'Try it on a public test server' }).click()
  await area.getByRole('button', { name: 'Fill in a call that works' }).click()
  await expect(area.getByLabel('Address')).toHaveValue('grpcb.in:443')
  await expect(area.getByRole('button', { name: 'Call method' })).toBeEnabled()
})
