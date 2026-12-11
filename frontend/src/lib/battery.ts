/**
 * Оценка времени работы WEXUS от встроенного аккумулятора (Li-Po 3,7 В, 1500 мА·ч).
 *
 * Исходные данные — два замера на прототипе:
 *   • 100 % времени активной работы (идёт передача файлов) — 4 часа;
 *   • 10 % активной работы и 90 % ожидания — 10 часов.
 *
 * Модель: средняя мощность линейно зависит от доли активной работы a:
 *   P(a) = a·Pакт + (1 − a)·Pожид,   T(a) = E / P(a),
 * откуда 1/T(a) = a/Tакт + (1 − a)/Tожид, где Tакт и Tожид — время работы
 * только в одном режиме. Tакт = 4 ч дано напрямую, Tожид выводится из второй точки.
 * Энергия аккумулятора E при этом сокращается и знать КПД преобразователя не нужно.
 *
 * Ниже 10 % активности замеров нет, поэтому оценка ограничена диапазоном 10–100 %.
 */

export const ACTIVE_HOURS = 4 // 100 % активной работы
export const MIXED_POINT = { share: 0.1, hours: 10 } as const // 10 % активной, 90 % ожидания
export const MIN_SHARE = MIXED_POINT.share
export const MAX_SHARE = 1

/** Время работы только в режиме ожидания, выведенное из двух замеров (= 12 ч). */
export const IDLE_HOURS =
  (1 - MIXED_POINT.share) / (1 / MIXED_POINT.hours - MIXED_POINT.share / ACTIVE_HOURS)

/** Время работы от батареи, ч, при доле активной работы share (0,1…1). */
export function batteryHours(share: number): number {
  const a = Math.min(MAX_SHARE, Math.max(MIN_SHARE, Number.isFinite(share) ? share : MIN_SHARE))
  return 1 / (a / ACTIVE_HOURS + (1 - a) / IDLE_HOURS)
}

/** «7 ч 30 мин» — округление до 10 минут: точнее модель по двум замерам не даёт. */
export function formatHours(hours: number): string {
  const total = Math.round((hours * 60) / 10) * 10
  const h = Math.floor(total / 60)
  const m = total % 60
  return m ? `${h} ч ${m} мин` : `${h} ч`
}
