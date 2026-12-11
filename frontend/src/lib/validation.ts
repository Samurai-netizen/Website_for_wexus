// Клиентская проверка формы заявки. Повторяет правила сервера (backend/internal/domain/request.go),
// чтобы показать подсказку сразу; окончательно данные проверяет сервер.

export const MAX_NAME = 80
export const MAX_EMAIL = 120
export const MAX_COMMENT = 1000

const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/

export function validateName(v: string): string {
  const n = v.trim()
  if (!n) return 'Пожалуйста, впиши своё имя.'
  if ([...n].length > MAX_NAME) return 'Имя длиннее 80 символов.'
  return ''
}

export function validateEmail(v: string): string {
  const e = v.trim()
  if (!e || !EMAIL_RE.test(e) || [...e].length > MAX_EMAIL) return 'Проверь адрес: нужен формат name@mail.ru.'
  return ''
}

export function validateComment(v: string): string {
  return [...v.trim()].length > MAX_COMMENT ? 'Не больше 1000 символов.' : ''
}
