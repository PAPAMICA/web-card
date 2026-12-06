import { describe, expect, it } from 'vitest'
import { buildSignatureHtml } from './signature'

describe('buildSignatureHtml', () => {
  it('génère du HTML table pour Outlook', () => {
    const html = buildSignatureHtml(
      { firstname: 'A', lastname: 'B', email: 'a@b.fr' },
      { template: 'wide' as const, color: '#000', cardUrl: 'https://exemple.fr/x' },
    )
    expect(html).toContain('<table')
    expect(html).toContain('a@b.fr')
  })
})