import { describe, expect, it } from 'vitest'
import { buildModel, bump, clamp, niceStep, paybackMonth, statsView, summary } from '@/lib/payback'
import { span } from '@/lib/format'

const nbsp = (s: string) => s.replace(/ | /g, ' ')

describe('Калькулятор окупаемости (FR-04)', () => {
  // T-05: эталонный пример из требований
  it('T-05: 299 ₽/мес, 7 990 ₽, 5 лет → 17 940 ₽, 27-й месяц, экономия 9 950 ₽', () => {
    const m = buildModel(299, 7990, 5)
    const v = statsView(m, m, 120)
    expect(m.months).toBe(60)
    expect(nbsp(v.total)).toBe('17 940 ₽')
    expect(v.be).toBe('27-й месяц')
    expect(v.beSub).toBe('через 2 года 3 месяца')
    expect(nbsp(v.save)).toBe('9 950 ₽')
    expect(nbsp(v.perMonthOwn)).toBe('133 ₽')
    expect(v.pays).toBe(true)
    expect(paybackMonth(299, 7990)).toBe(27)
  })

  // T-06: нулевой тариф — без деления на ноль, окупаемость не наступает
  it('T-06: fee = 0 → окупаемость не считается, нет NaN и Infinity', () => {
    const m = buildModel(0, 7990, 5)
    const v = statsView(m, m, 120)
    expect(paybackMonth(0, 7990)).toBeNull()
    expect(v.be).toBe('—')
    expect(v.total).toBe('—')
    expect(v.pays).toBe(false)
    expect(JSON.stringify(v)).not.toMatch(/NaN|Infinity/)
    expect(summary(m, 120)).toMatch(/Укажи, сколько стоит твой тариф/)
  })

  it('окупаемость позже срока: показывается разница, а не экономия', () => {
    const m = buildModel(100, 7990, 5) // окупится на 80-м месяце, срок 60
    const v = statsView(m, m, 120)
    expect(v.be).toBe('80-й месяц')
    expect(v.beSub).toBe('позже выбранного срока')
    expect(v.saveLabel).toBe('Разница за 5 лет')
    expect(nbsp(v.save)).toBe('−1 990 ₽')
  })

  it('окупаемость позже срока службы устройства', () => {
    const m = buildModel(50, 7990, 10)
    expect(statsView(m, m, 120).be).toBe('позже 10 лет')
    expect(statsView(m, m, 120).beSub).toBe('дольше срока службы устройства')
  })

  it('месяц окупаемости не зависит от срока', () => {
    for (const y of [1, 3, 10]) expect(statsView(buildModel(299, 7990, y), buildModel(299, 7990, y), 120).be).toBe('27-й месяц')
  })

  it('круглый шаг оси: 1, 2, 2,5 или 5 × 10ⁿ', () => {
    for (const max of [1000, 17940, 35880, 7990, 123456]) {
      const s = niceStep(max)
      const n = s / Math.pow(10, Math.floor(Math.log10(s)))
      expect([1, 2, 2.5, 5]).toContain(n)
      expect(max / s).toBeGreaterThanOrEqual(1.5)
      expect(max / s).toBeLessThanOrEqual(5)
    }
    const m = buildModel(299, 7990, 5)
    expect(m.top).toBeGreaterThanOrEqual(17940)
  })

  it('степпер встаёт на сетку шага и не выходит за границы', () => {
    expect(bump(299, 10, 1, 0, 99999)).toBe(300)
    expect(bump(299, 10, -1, 0, 99999)).toBe(290)
    expect(bump(5, 10, -1, 0, 99999)).toBe(0)
    expect(bump(99999, 10, 1, 0, 99999)).toBe(99999)
    expect(clamp(Number(''), 0, 10)).toBe(0)
    expect(clamp(Number('abc'), 0, 10)).toBe(0)
  })

  it('склонения срока', () => {
    expect(span(27)).toBe('2 года 3 месяца')
    expect(span(12)).toBe('1 год')
    expect(span(61)).toBe('5 лет 1 месяц')
    expect(span(11)).toBe('11 месяцев')
  })
})
