import { describe, expect, it } from 'vitest'
import { compareWindows, sparklineValues, sumDaily, trendPct } from '../lib/analyticsDash'
import { userGreetingFirst, userGreetingName } from '../lib/user'

describe('userGreetingName', () => {
  const base = { id: '1', email: 'marie.dupont@example.com', is_super_admin: false, locale: 'fr', created_at: '' }

  it('uses display name when set', () => {
    expect(userGreetingName({ ...base, display_name: 'Marie Dupont' })).toBe('Marie Dupont')
  })

  it('falls back to email local part for Administrateur', () => {
    expect(userGreetingFirst({ ...base, display_name: 'Administrateur' })).toBe('marie.dupont')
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

  it('builds sparkline values', () => {
    const v = sparklineValues([{ day: '1', views: 0, saves: 0, leads: 0 }, { day: '2', views: 10, saves: 0, leads: 0 }], 'views')
    expect(v[1]).toBe(1)
  })
})