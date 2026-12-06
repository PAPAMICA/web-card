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

  it('échappe la bannière et refuse javascript:', () => {
    const html = buildSignatureHtml(
      { firstname: 'A', lastname: 'B' },
      {
        template: 'stacked',
        color: '#000',
        bannerUrl: `javascript:alert(1)" onerror="`,
      },
    )
    expect(html).not.toContain('javascript:')
    expect(html).not.toContain('<img')
  })

  it('accepte une bannière https', () => {
    const html = buildSignatureHtml(
      { firstname: 'A', lastname: 'B' },
      { template: 'stacked', color: '#000', bannerUrl: 'https://cdn.example/b.png' },
    )
    expect(html).toContain('https://cdn.example/b.png')
  })
})