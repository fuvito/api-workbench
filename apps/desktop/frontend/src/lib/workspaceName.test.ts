import { describe, it, expect } from 'vitest'
import { workspaceName } from './workspaceName'

describe('workspaceName', () => {
  it('is the folder, for a workspace of the user', () => {
    expect(workspaceName('C:\\work\\shop-api\\')).toEqual({ name: 'shop-api', temporary: false })
  })

  it('names the server, not the random folder, for a temporary workspace', () => {
    expect(workspaceName('/tmp/clrsig-conformance-123')).toEqual({ name: 'Conformance Server', temporary: true })
  })
})
