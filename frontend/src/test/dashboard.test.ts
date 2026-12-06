import { describe, expect, it } from 'vitest'
import { compareWindows, sparklineValues, sumDaily, trendOf, trendPct } from '../lib/analyticsDash'
import { dashboardGreetingName, isUsableFirstName, userGreetingFirst } from '../lib/user'
import { coverLogo, stepsDone } from '../app/dashboard/logic'

describe('dashboard greeting', () => {
  it('uses the first word of the display name', () => {
    expect(userGreetingFirst({ display_name: 'Marie Dupont' })).toBe('Marie')
  })

  it('never greets with mailbox or role words', () => {
    for (const w of ['contact', 'Info', 'admin', 'Administrateur', 'support', 'secrétariat', 'marie@example.com', '']) {
      expect(isUsableFirstName(w)).toBe(false)
    }
    expect(userGreetingFirst({ display_name: 'contact' })).toBe('')
  })

  it('falls back to own card first name, then organisation, then neutral', () => {
    expect(dashboardGreetingName({ display_name: 'contact' }, { cardFirstNames: ['', 'Jean'], orgName: 'Acme' })).toBe('Jean')
    expect(dashboardGreetingName({ display_name: 'Administrateur' }, { cardFirstNames: ['info'], orgName: 'Acme SA' })).toBe('Acme SA')
    expect(dashboardGreetingName({ display_name: '' })).toBe('')
    expect(dashboardGreetingName(undefined, {})).toBe('')
  })
})

describe('analyticsDash', () => {
  const daily = Array.from({ length: 60 }, (_, i) => ({
    day: String(i),
    views: i < 30 ? 1 : 2,
    saves: 0,
    leads: 0,
  }))

  it('compares 30-day windows', () => {
    const { current, previous } = compareWindows(daily, 30)
    expect(current).toHaveLength(30)
    expect(previous).toHaveLength(30)
    expect(sumDaily(current, 'views')).toBe(60)
    expect(sumDaily(previous, 'views')).toBe(30)
    expect(trendPct(60, 30)).toBe(100)
  })

  it('classifies trends as up, down or stable', () => {
    expect(trendOf(60, 30)).toEqual({ dir: 'up', pct: 100 })
    expect(trendOf(20, 40)).toEqual({ dir: 'down', pct: -50 })
    expect(trendOf(1000, 1005).dir).toBe('flat')
    expect(trendOf(0, 0)).toEqual({ dir: 'flat', pct: 0 })
    expect(trendOf(5, 0)).toEqual({ dir: 'up', pct: null })
  })

  it('builds sparkline values', () => {
    const v = sparklineValues([{ day: '1', views: 0, saves: 0, leads: 0 }, { day: '2', views: 10, saves: 0, leads: 0 }], 'views')
    expect(v[1]).toBe(1)
  })
})

describe('card mini-preview', () => {
  const assets = { avatar: '', welcome: '', banner: '', logo: 'l.png', logo_dark: 'd.png' }

  it('uses the dark-background logo on dark covers', () => {
    expect(coverLogo({ assets, color1: '#0f172a', color2: '#1d4ed8' })).toEqual({ src: 'd.png', plate: false })
    expect(coverLogo({ assets, color1: '#ffffff', color2: '#fde047' })).toEqual({ src: 'l.png', plate: false })
  })

  it('puts the regular logo on a plate when no dark variant exists', () => {
    expect(coverLogo({ assets: { ...assets, logo_dark: '' }, color1: '#0f172a', color2: '#0f172a' })).toEqual({ src: 'l.png', plate: true })
    expect(coverLogo({ assets: { ...assets, logo: '', logo_dark: '' }, color1: '#000', color2: '#000' })).toBeNull()
  })
})

describe('getting started checklist', () => {
  it('derives completion from card data and visited tools', () => {
    const done = stepsDone({ assets: { avatar: 'a.png', welcome: '', banner: '', logo: '', logo_dark: 'd.png' }, slug: 'marie' }, ['qr'])
    expect(done).toEqual({ photo: true, logo: true, link: true, signature: false, qr: true })
  })
})
