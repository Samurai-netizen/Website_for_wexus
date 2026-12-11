import { describe, expect, it } from 'vitest'
import { boxHit, buildChart, segHit, timeStep } from '@/lib/chart'
import { buildModel } from '@/lib/payback'

// В тестах нет canvas: ширина текста ≈ 7 px на символ
const textW = (t: string) => t.length * 7

function labels(html: string) {
  return [...html.matchAll(/<text x="([\d.-]+)" y="([\d.-]+)" text-anchor="(\w+)" class="ch-end">([^<]+)</g)].map((m) => ({
    x: +m[1], y: +m[2], anchor: m[3], text: m[4],
  }))
}

describe('График окупаемости', () => {
  it('строит обе линии, клин экономии и плашку окупаемости', () => {
    const m = buildModel(299, 7990, 5)
    const { html } = buildChart({ W: 700, H: 300, shown: m, target: m, reveal: 1, lifeMonths: 120, textW })
    expect(html).toContain('class="ch-sub"')
    expect(html).toContain('class="ch-own"')
    expect(html).toContain('class="ch-wash"')
    expect(html).toMatch(/окупается · 27-й мес/)
    expect(html).not.toMatch(/NaN|Infinity/)
  })

  it('подписи концов линий не накладываются друг на друга', () => {
    // цена почти равна сумме подписки — линии заканчиваются рядом
    for (const W of [320, 700]) {
      const m = buildModel(130, 7900, 5)
      const ls = labels(buildChart({ W, H: 260, shown: m, target: m, reveal: 1, lifeMonths: 120, textW }).html)
      expect(ls).toHaveLength(2)
      const box = (l: (typeof ls)[0]) => ({ x: l.anchor === 'end' ? l.x - textW(l.text) : l.x, y: l.y - 13, w: textW(l.text), h: 16 })
      expect(boxHit(box(ls[0]), box(ls[1]))).toBe(false)
    }
  })

  it('без цены — только линия подписки, без деления на ноль', () => {
    const m = buildModel(299, 0, 3)
    const { html } = buildChart({ W: 600, H: 260, shown: m, target: m, reveal: 1, lifeMonths: 120, textW })
    expect(html).not.toContain('class="ch-own"')
    expect(html).not.toMatch(/NaN|Infinity/)
  })

  it('шаг подписей оси времени делит срок без остатка', () => {
    expect(timeStep(60, 7)).toBe(12)
    expect(timeStep(12, 7)).toBe(3)
    expect(timeStep(120, 5)).toBe(24)
  })

  it('пересечение отрезка с прямоугольником', () => {
    const b = { x: 10, y: 10, w: 10, h: 10 }
    expect(segHit(b, 0, 0, 30, 30)).toBe(true)
    expect(segHit(b, 0, 40, 30, 40)).toBe(false)
  })
})
