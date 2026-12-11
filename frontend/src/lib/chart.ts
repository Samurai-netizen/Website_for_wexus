// Построение SVG-графика «подписка против покупки». Перенесено из прототипа:
// та же геометрия, круглый шаг оси и алгоритм размещения подписей без наложений.
// Функция чистая: на вход размеры, числа и способ измерить ширину текста,
// на выход — разметка SVG и геометрия для слоя наведения.

import { fmt, r1 } from './format'
import type { Model } from './payback'

export const F_TICK = '11px "IBM Plex Mono", monospace'
export const F_END = '500 12.5px "IBM Plex Sans", sans-serif'
export const F_NOTE = '12px "IBM Plex Sans", sans-serif'

export type TextWidth = (text: string, font: string) => number

export interface Geo {
  W: number
  H: number
  ML: number
  PW: number
  MT: number
  BY: number
  X: (m: number) => number
  Y: (v: number) => number
}

export interface Box {
  x: number
  y: number
  w: number
  h: number
}

export function easeOut(p: number): number {
  return 1 - Math.pow(1 - p, 3)
}
export function easeInOut(p: number): number {
  return p < 0.5 ? 4 * p * p * p : 1 - Math.pow(-2 * p + 2, 3) / 2
}

/** SVG-элемент строкой: геометрия — атрибутами, цвета — классами в CSS. */
function tag(name: string, attrs: Record<string, string | number>, text?: string): string {
  let s = '<' + name
  for (const k in attrs) s += ` ${k}="${attrs[k]}"`
  return s + (text == null ? '/>' : `>${text}</${name}>`)
}

/** Пересекает ли отрезок (x1,y1)–(x2,y2) прямоугольник b. */
export function segHit(b: Box, x1: number, y1: number, x2: number, y2: number): boolean {
  const xa = Math.max(b.x, Math.min(x1, x2))
  const xb = Math.min(b.x + b.w, Math.max(x1, x2))
  if (xa > xb) return false
  const m = (y2 - y1) / (x2 - x1 || 1e-6)
  const ya = y1 + m * (xa - x1)
  const yb = y1 + m * (xb - x1)
  return !(Math.min(ya, yb) > b.y + b.h || Math.max(ya, yb) < b.y)
}

export function boxHit(a: Box, b: Box): boolean {
  return !(a.x + a.w <= b.x || b.x + b.w <= a.x || a.y + a.h <= b.y || b.y + b.h <= a.y)
}

/** Шаг подписей оси времени: делит срок без остатка, не больше maxTicks подписей. */
export function timeStep(months: number, maxTicks: number): number {
  for (const s of [3, 6, 12, 18, 24, 30, 36, 42, 48, 54, 60]) {
    if (months % s === 0 && months / s <= maxTicks) return s
  }
  return months
}

interface EndLabel {
  y: number
  v: number
  cls: 'sub' | 'own'
  sloped: boolean
  lx?: number
  ly?: number
  dx?: number
  anchor?: 'start' | 'end'
}

export interface ChartInput {
  W: number
  H: number
  shown: Model
  target: Model
  reveal: number // 0..1 — доля прочерченного графика при первом показе
  lifeMonths: number
  textW: TextWidth
}

export function buildChart({ W, H, shown: s, target: t, reveal, lifeMonths, textW }: ChartInput): {
  html: string
  geo: Geo
} {
  const { fee, price, months } = s
  const total = fee * months

  // Поля: слева — по самой длинной подписи оси ₽, справа — по суммам на концах линий.
  // На узком графике суммы уходят внутрь поля, чтобы не отнимать ширину.
  const narrow = W < 480
  const yTicks: number[] = []
  for (let v = 0; v <= t.top + 1e-6; v += t.step) yTicks.push(v)
  const ML = 14 + Math.max(...yTicks.map((v) => textW(fmt(v), F_TICK)))
  const MR = narrow
    ? 8
    : 22 +
      Math.max(
        textW(`${fmt(t.fee * t.months)} ₽`, F_END),
        textW(`${fmt(t.price)} ₽`, F_END),
        textW(`${fmt(fee * months)} ₽`, F_END),
        textW(`${fmt(price)} ₽`, F_END),
      )
  const MT = 12
  const MB = 30
  const PW = W - ML - MR
  const PH = H - MT - MB
  const BY = MT + PH
  const X = (m: number) => ML + (m / months) * PW
  const Y = (v: number) => BY - (v / s.top) * PH
  const geo: Geo = { W, H, ML, PW, MT, BY, X, Y }

  let g =
    '<defs>' +
    '<linearGradient id="econWash" x1="0" x2="1" y1="0" y2="0">' +
    '<stop offset="0" style="stop-color:var(--accent);stop-opacity:var(--wash-lo)"/><stop offset="1" style="stop-color:var(--accent);stop-opacity:var(--wash-hi)"/>' +
    '</linearGradient>' +
    `<clipPath id="econReveal"><rect x="0" y="0" height="${H}" width="${r1(ML - 8 + (W - ML + 16) * easeInOut(reveal))}"/></clipPath>` +
    '</defs>'

  // Сетка и подписи оси ₽
  for (const v of yTicks) {
    const y = r1(Y(v))
    if (y < MT - 1) continue
    g += tag('line', { x1: r1(ML), x2: r1(ML + PW), y1: y, y2: y, class: v === 0 ? 'ch-base' : 'ch-grid' })
    g += tag('text', { x: r1(ML - 10), y: r1(y + 3.5), 'text-anchor': 'end', class: 'ch-tick' }, fmt(v))
  }

  // Подписи оси времени: одна на ~60 px ширины
  const step = timeStep(t.months, Math.max(2, Math.min(7, Math.floor(PW / 60))))
  for (let m = 0; m <= t.months; m += step) {
    if (m > months + 0.01) break
    const last = m === t.months
    g += tag(
      'text',
      { x: r1(X(m)), y: r1(BY + 20), 'text-anchor': m === 0 ? 'start' : last ? 'end' : 'middle', class: 'ch-tick' },
      m + (last ? ' мес' : ''),
    )
  }

  let d = ''
  const yP = Y(price)
  const yT = Y(total)
  const xE = X(months)
  const bmf = fee > 0 && price > 0 ? price / fee : Infinity
  const xB = X(bmf)
  const pays = bmf <= months
  const slope = (BY - yT) / PW // наклон линии подписки, px на px

  // Подпись не должна лежать на линии, на узле или на другой подписи
  const taken: Box[] = []
  const free = (b: Box, gutter = false): boolean => {
    if (b.x < ML - 2 || b.y < MT - 8 || b.y + b.h > BY - 2) return false
    if (b.x + b.w > ML + PW + (gutter ? MR - 10 : 2)) return false
    if (segHit(b, ML, BY, xE, yT)) return false // линия подписки
    if (price > 0 && segHit(b, ML, yP, xE, yP)) return false // линия покупки
    if (pays && xB >= b.x - 6 && xB <= b.x + b.w + 6 && yP >= b.y - 6 && yP <= b.y + b.h + 6) return false // узел
    return !taken.some((o) => boxHit(b, o))
  }

  // Суммы на концах линий
  const ends: EndLabel[] = [{ y: yT, v: total, cls: 'sub', sloped: true }]
  if (price > 0) ends.push({ y: yP, v: price, cls: 'own', sloped: false })
  let hi = ends[0]
  let lo: EndLabel | null = null
  if (ends.length === 2) {
    hi = ends[0].y <= ends[1].y ? ends[0] : ends[1]
    lo = hi === ends[0] ? ends[1] : ends[0]
  }
  if (narrow) {
    // Внутри поля: сначала над своей линией, иначе под ней — с поправкой на наклон
    for (const p of [hi, lo]) {
      if (!p) continue
      const w = textW(`${fmt(p.v)} ₽`, F_END)
      const spots: [number, number][] = []
      for (const dx of [0, 0.2 * PW, 0.4 * PW]) {
        const ly = p.sloped ? p.y + slope * dx : p.y
        const above = ly - 10
        const below = ly + 17 + (p.sloped ? slope * (w + 8) : 0)
        spots.push([dx, p === hi ? above : below], [dx, p === hi ? below : above])
      }
      for (const [dx, base] of spots) {
        const b = { x: xE - 9 - dx - w, y: base - 14, w: w + 6, h: 19 }
        if (free(b)) {
          p.dx = dx
          p.ly = base
          taken.push(b)
          break
        }
      }
      if (p.ly == null) {
        p.dx = 0
        p.ly = Math.min(Math.max(p.y - 10, MT + 11), BY - 2)
        taken.push({ x: xE - 9 - w, y: p.ly - 14, w: w + 6, h: 19 })
      }
      p.lx = xE - 6 - (p.dx ?? 0)
      p.anchor = 'end'
    }
  } else {
    // На поле справа: близкие подписи разводим по вертикали
    for (const p of ends) {
      p.lx = xE + 12
      p.ly = p.y + 4.5
      p.anchor = 'start'
    }
    if (lo) {
      if (lo.ly! - hi.ly! < 18) {
        const mid = (hi.y + lo.y) / 2 + 4.5
        hi.ly = mid - 9
        lo.ly = mid + 9
      }
      const dn = Math.max(0, lo.ly! - (BY + 2))
      const up = Math.max(0, MT + 8 - hi.ly!)
      hi.ly! += up - dn
      lo.ly! += up - dn
    }
    for (const p of ends) taken.push({ x: p.lx! - 3, y: p.ly! - 14, w: textW(`${fmt(p.v)} ₽`, F_END) + 6, h: 19 })
  }

  // Экономия: клин между линиями после точки окупаемости
  if (pays) {
    d += tag('polygon', { points: `${r1(xB)},${r1(yP)} ${r1(xE)},${r1(yT)} ${r1(xE)},${r1(yP)}`, class: 'ch-wash' })
    const note = `экономия ${fmt(total - price)} ₽`
    const nw = textW(note, F_NOTE)
    const nx = xE - 12
    const ny = yP - 10
    const nb = { x: nx - nw - 3, y: ny - 14, w: nw + 6, h: 19 }
    if (!narrow && nb.x > xB + 16 && free(nb)) {
      d += tag('text', { x: r1(nx), y: r1(ny), 'text-anchor': 'end', class: 'ch-note' }, note)
      taken.push(nb)
    }
  }

  // Линии: подписка растёт без остановки, покупка — один платёж и дальше ровно
  d += tag('line', { x1: r1(ML), y1: r1(BY), x2: r1(xE), y2: r1(yT), class: 'ch-sub' })
  if (price > 0) d += tag('path', { d: `M${r1(ML)} ${r1(BY)}V${r1(yP)}H${r1(xE)}`, class: 'ch-own' })

  // Плашка окупаемости: первое место, где она никому не мешает; иначе её нет
  const pillAt = (text: string, spots: [number, number, 'start' | 'end'][], cls = ''): string => {
    const w = textW(text, F_NOTE) + 24
    const h = 24
    for (const [sx, sy, anchor] of spots) {
      const b = { x: sx - (anchor === 'end' ? w : 0), y: sy, w, h }
      if (free(b, !narrow)) {
        taken.push(b)
        return (
          `<g class="ch-pill${cls ? ' ' + cls : ''}">` +
          tag('rect', { x: r1(b.x), y: r1(b.y), width: r1(w), height: h, rx: 12 }) +
          tag('text', { x: r1(b.x + w / 2), y: r1(b.y + 16), 'text-anchor': 'middle' }, text) +
          '</g>'
        )
      }
    }
    return '' // месяц окупаемости всё равно есть в цифрах над графиком
  }

  if (pays) {
    const bx = r1(xB)
    const by = r1(yP)
    d += tag('line', { x1: bx, x2: bx, y1: r1(yP + 8), y2: r1(BY), class: 'ch-guide' })
    d += tag('circle', { cx: bx, cy: r1(BY), r: 2.5, class: 'ch-dot--own' })
    d += tag('circle', { cx: bx, cy: by, r: 5, class: 'be-halo' })
    d += tag('circle', { cx: bx, cy: by, r: 5, class: 'ch-node' })
    d += pillAt(`окупается · ${Math.ceil(bmf)}-й мес`, [
      [xB - 12, yP - 12 - 24, 'end'], // над узлом слева
      [xB + 12, yP + 12, 'start'], // под узлом справа
      [xB + 12, yP - 12 - 24, 'start'], // над узлом справа
      [xB - 12, yP + 12, 'end'], // под узлом слева
      [ML + 6, MT - 6, 'start'], // верхний левый угол
    ])
  } else if (bmf < Infinity) {
    // Окупаемость за пределами срока — приглушённая плашка у правого края
    const later =
      bmf <= lifeMonths ? `окупится на ${Math.ceil(bmf)}-м мес →` : `не окупится за ${lifeMonths / 12} лет`
    d += pillAt(
      later,
      [
        [xE - 8, yP - 12 - 24, 'end'],
        [xE - 8, yP + 12, 'end'],
        [ML + 6, MT - 6, 'start'],
      ],
      'ch-pill--later',
    )
  }

  // Точки и подписи концов
  for (const p of ends) {
    d += tag('circle', { cx: r1(xE), cy: r1(p.y), r: 4, class: `ch-dot ch-dot--${p.cls}` })
    d += tag('text', { x: r1(p.lx!), y: r1(p.ly!), 'text-anchor': p.anchor!, class: 'ch-end' }, `${fmt(p.v)} ₽`)
  }

  return { html: g + '<g clip-path="url(#econReveal)">' + d + '</g>', geo }
}

/** Слой наведения: перекрестие и две точки на месяце m. */
export function buildHover(geo: Geo, s: Model, m: number): { html: string; spent: number; ys: number; yo: number; x: number } {
  const spent = s.fee * m
  const x = r1(geo.X(m))
  const ys = geo.Y(spent)
  const yo = geo.Y(s.price)
  let h = tag('line', { x1: x, x2: x, y1: geo.MT, y2: r1(geo.BY), class: 'ch-cross' })
  if (s.price > 0) h += tag('circle', { cx: x, cy: r1(yo), r: 4, class: 'ch-dot ch-dot--own' })
  h += tag('circle', { cx: x, cy: r1(ys), r: 4, class: 'ch-dot ch-dot--sub' })
  return { html: h, spent, ys, yo, x }
}
