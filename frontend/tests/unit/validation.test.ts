import { describe, expect, it } from 'vitest'
import { validateComment, validateEmail, validateName } from '@/lib/validation'

describe('Проверка формы заявки на клиенте (повторяет серверную)', () => {
  it('имя', () => {
    expect(validateName('Анна')).toBe('')
    expect(validateName('   ')).not.toBe('')
    expect(validateName('я'.repeat(81))).not.toBe('')
  })
  it('e-mail', () => {
    expect(validateEmail('anna@example.ru')).toBe('')
    for (const bad of ['', 'abc@', 'abc@mail', 'a b@mail.ru', 'a'.repeat(116) + '@x.ru']) expect(validateEmail(bad)).not.toBe('')
  })
  it('комментарий', () => {
    expect(validateComment('x'.repeat(1000))).toBe('')
    expect(validateComment('x'.repeat(1001))).not.toBe('')
  })
})
