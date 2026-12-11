// Форматирование чисел и русские склонения для калькулятора и админ-панели.

/** 17940 → «17 940» (неразрывный пробел, как в toLocaleString('ru-RU')). */
export function fmt(n: number): string {
  return Math.round(n).toLocaleString('ru-RU')
}

export function r1(n: number): number {
  return Math.round(n * 10) / 10
}

/** Выбор формы слова: 1 год, 2 года, 5 лет. */
export function plural(n: number, one: string, few: string, many: string): string {
  const t = n % 100
  const d = n % 10
  if (t >= 11 && t <= 14) return many
  if (d === 1) return one
  if (d >= 2 && d <= 4) return few
  return many
}

export const yearWord = (n: number) => plural(n, 'год', 'года', 'лет')
export const monthWord = (n: number) => plural(n, 'месяц', 'месяца', 'месяцев')

/** 27 → «2 года 3 месяца». */
export function span(months: number): string {
  const y = Math.floor(months / 12)
  const r = months % 12
  const parts: string[] = []
  if (y) parts.push(`${y} ${yearWord(y)}`)
  if (r) parts.push(`${r} ${monthWord(r)}`)
  return parts.join(' ')
}

/** Дата и время по Москве для админ-панели. */
export function fmtDateTime(iso: string): string {
  return new Date(iso).toLocaleString('ru-RU', {
    timeZone: 'Europe/Moscow',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}
