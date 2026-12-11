// Модель калькулятора окупаемости (FR-04). Чистые функции без DOM:
// их проверяют модульные тесты (tests/unit/payback.test.ts).
//
// Обозначения: fee — плата за облако, ₽/мес; price — цена WEXUS, ₽ разово;
// M — срок использования в месяцах.
//   подписка за срок      = fee × M
//   стоимость месяца      = price / M
//   месяц окупаемости     = ⌈price / fee⌉ (от срока не зависит)
//   экономия за срок      = fee × M − price

import { fmt, span, yearWord } from './format'

export interface Model {
  fee: number
  price: number
  months: number
  step: number
  top: number
}

/** «Круглый» шаг оси ₽: 3–5 делений по 1, 2, 2,5 или 5 × 10ⁿ. */
export function niceStep(max: number): number {
  const raw = max / 3.5
  const mag = Math.pow(10, Math.floor(Math.log10(raw)))
  const n = raw / mag
  return (n <= 1 ? 1 : n <= 2 ? 2 : n <= 2.5 ? 2.5 : n <= 5 ? 5 : 10) * mag
}

/** Значение поля, ограниченное диапазоном [min, max]. Пустое или нечисловое — min. */
export function clamp(value: number, min: number, max: number): number {
  if (!Number.isFinite(value)) return min
  return Math.max(min, Math.min(max, value))
}

/** Модель для графика: числа пользователя и масштаб оси. */
export function buildModel(fee: number, price: number, termYears: number): Model {
  const months = termYears * 12
  const max = Math.max(fee * months, price, 1000)
  const step = niceStep(max)
  return { fee, price, months, step, top: Math.ceil(max / step - 1e-9) * step }
}

/** Месяц окупаемости или null, если посчитать нельзя (нет одной из цифр). */
export function paybackMonth(fee: number, price: number): number | null {
  return fee > 0 && price > 0 ? Math.ceil(price / fee) : null
}

/** Следующее значение степпера: встаёт на сетку шага и не выходит за границы. */
export function bump(cur: number, step: number, dir: 1 | -1, min: number, max: number): number {
  const st = step || 1
  const next = dir > 0 ? Math.floor(cur / st) * st + st : Math.ceil(cur / st) * st - st
  return clamp(next, min, max)
}

export interface StatsView {
  horizon: string
  total: string
  totalSub: string
  be: string
  beSub: string
  saveLabel: string
  save: string
  saveSub: string
  pays: boolean
  perMonthSub: string
  perMonthOwn: string
  subBar: number // ширина полосы, %
  ownBar: number
}

/**
 * Три цифры и «стоимость месяца». shown — текущие (анимируемые) значения,
 * target — значения, к которым идёт анимация; lifeMonths — предельный срок расчёта (срок службы устройства).
 */
export function statsView(shown: Model, target: Model, lifeMonths: number): StatsView {
  const years = target.months / 12
  const hz = `${years} ${yearWord(years)}`
  const total = shown.fee * shown.months
  const hasFee = target.fee > 0
  const both = hasFee && target.price > 0
  const bmT = both ? Math.ceil(target.price / target.fee) : Infinity
  const pays = bmT <= target.months

  const v = {
    horizon: hz,
    total: hasFee ? `${fmt(total)} ₽` : '—',
    totalSub: hasFee ? `${fmt(shown.fee)} ₽ × ${Math.round(shown.months)} мес` : 'укажи свой тариф',
  } as StatsView

  if (!both) {
    v.be = '—'
    v.beSub = hasFee ? 'подставь цену WEXUS' : 'нужны обе цифры'
  } else if (bmT > lifeMonths) {
    v.be = `позже ${lifeMonths / 12} лет`
    v.beSub = 'дольше срока службы устройства'
  } else {
    v.be = `${bmT}-й месяц`
    v.beSub = pays ? `через ${span(bmT)}` : 'позже выбранного срока'
  }

  const diff = total - shown.price
  const diffText = `${diff < 0 ? '−' : ''}${fmt(Math.abs(diff))} ₽`
  if (both && !pays) {
    v.saveLabel = `Разница за ${hz}`
    v.save = diffText
    v.saveSub = 'на этом сроке подписка дешевле'
  } else {
    v.saveLabel = `Экономия за ${hz}`
    v.save = both ? diffText : '—'
    v.saveSub = both ? 'остаётся у тебя' : ' '
  }
  v.pays = pays

  const own = shown.months > 0 ? shown.price / shown.months : 0
  const mx = Math.max(shown.fee, own, 1)
  v.perMonthSub = `${fmt(shown.fee)} ₽`
  v.perMonthOwn = `${fmt(own)} ₽`
  v.subBar = Number(((shown.fee / mx) * 100).toFixed(1))
  v.ownBar = Number(((own / mx) * 100).toFixed(1))
  return v
}

/** Итог одной фразой — для скринридера (aria-live). */
export function summary(t: Model, lifeMonths: number): string {
  if (t.fee <= 0) return 'Укажи, сколько стоит твой тариф сейчас, — страница пересчитает расходы за выбранный срок.'
  const years = t.months / 12
  const total = t.fee * t.months
  let s = `За ${years} ${yearWord(years)} подписка по ${fmt(t.fee)} ₽ в месяц обойдётся в ${fmt(total)} ₽. `
  if (t.price <= 0) return s + 'Подставь цену WEXUS, чтобы увидеть точку окупаемости.'
  const bm = Math.ceil(t.price / t.fee)
  const buy = `Разовая покупка за ${fmt(t.price)} ₽ `
  if (bm <= t.months) s += `${buy}окупается на ${bm}-м месяце, экономия за срок — ${fmt(total - t.price)} ₽.`
  else if (bm <= lifeMonths)
    s += `${buy}окупается на ${bm}-м месяце — это позже выбранного срока, на нём подписка дешевле на ${fmt(t.price - total)} ₽.`
  else s += `${buy}окупается позже ${lifeMonths / 12} лет — дольше срока службы устройства.`
  return s + ` В пересчёте на месяц это ${fmt(t.price / t.months)} ₽ против ${fmt(t.fee)} ₽.`
}
