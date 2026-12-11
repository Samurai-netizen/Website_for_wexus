import type { InjectionKey } from 'vue'

/** Открыть окно заявки; opener — элемент, на который вернуть фокус после закрытия. */
export type OpenRequest = (opener?: HTMLElement | null) => void
export const OPEN_REQUEST: InjectionKey<OpenRequest> = Symbol('openRequest')

/** Общий помощник: бегунок сегментированного переключателя по фактической геометрии кнопки. */
export function placeMarker(marker: HTMLElement | null | undefined, btn: HTMLElement | null | undefined) {
  if (!marker || !btn) return
  marker.style.width = btn.offsetWidth + 'px'
  marker.style.height = btn.offsetHeight + 'px'
  marker.style.transform = `translate(${btn.offsetLeft}px,${btn.offsetTop}px)`
}

export const prefersReducedMotion = () =>
  typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches
