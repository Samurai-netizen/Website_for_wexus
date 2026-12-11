import { describe, expect, it } from 'vitest'
import { IDLE_HOURS, batteryHours, formatHours } from '@/lib/battery'

describe('Оценка автономности (Li-Po 1500 мА·ч)', () => {
  // T-25: модель проходит через обе точки замера
  it('T-25: 100 % активной работы → 4 ч, 10 % активной → 10 ч', () => {
    expect(batteryHours(1)).toBeCloseTo(4, 10)
    expect(batteryHours(0.1)).toBeCloseTo(10, 10)
  })

  it('время только в ожидании выводится из замеров: 12 ч', () => {
    expect(IDLE_HOURS).toBeCloseTo(12, 10)
  })

  it('промежуточные значения: 50 % → 6 ч, 30 % → 7,5 ч; чем активнее, тем меньше', () => {
    expect(batteryHours(0.5)).toBeCloseTo(6, 10)
    expect(batteryHours(0.3)).toBeCloseTo(7.5, 10)
    let prev = Infinity
    for (let a = 0.1; a <= 1.0001; a += 0.05) {
      const h = batteryHours(a)
      expect(h).toBeLessThan(prev)
      prev = h
    }
  })

  it('вне диапазона замеров оценка не экстраполируется', () => {
    expect(batteryHours(0)).toBeCloseTo(10, 10)
    expect(batteryHours(-1)).toBeCloseTo(10, 10)
    expect(batteryHours(2)).toBeCloseTo(4, 10)
    expect(batteryHours(Number.NaN)).toBeCloseTo(10, 10)
  })

  it('формат: целые часы и остаток с шагом 10 минут', () => {
    expect(formatHours(4)).toBe('4 ч')
    expect(formatHours(7.5)).toBe('7 ч 30 мин')
    expect(formatHours(batteryHours(0.2))).toBe('8 ч 30 мин') // 8,57 ч → 8 ч 34 мин → 8 ч 30 мин
    expect(formatHours(9.99)).toBe('10 ч')
  })
})
