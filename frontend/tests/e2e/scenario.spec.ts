import { expect, test } from '@playwright/test'

const ADMIN_EMAIL = process.env.E2E_ADMIN_EMAIL ?? 'admin@wexus.local'
const ADMIN_PASSWORD = process.env.E2E_ADMIN_PASSWORD ?? 'wexus-admin-2026'

// T-10: полный сквозной сценарий «гость → администратор»
test('T-10: гость считает выгоду и оставляет заявку, администратор её обрабатывает', async ({ page }) => {
  const email = `e2e-${Date.now()}@example.ru`

  // 1. Гость открывает сайт и пользуется калькулятором
  await page.goto('/')
  await page.locator('#economics').scrollIntoViewIfNeeded()
  await expect(page.locator('[data-test="payback"]')).toHaveText('27-й месяц')
  await expect(page.locator('[data-test="total"]')).toHaveText(/17\s940 ₽/)
  await page.getByRole('button', { name: 'Увеличить тариф' }).click() // 299 → 300
  await expect(page.locator('#fee')).toHaveValue('300')
  await expect(page.locator('[data-test="payback"]')).toHaveText('27-й месяц')
  await page.locator('.term__opts label', { hasText: '2' }).first().click() // срок 2 года — окупится позже
  await expect(page.locator('[data-test="save"]')).toHaveText(/−/)

  // 2. Открывает форму: без согласия отправить нельзя
  await page.getByRole('button', { name: 'Оставить заявку на прототип' }).first().click()
  const dialog = page.locator('#requestModal')
  await expect(dialog).toBeVisible()
  const submit = dialog.getByRole('button', { name: 'Отправить заявку' })
  await expect(submit).toBeDisabled()

  // клиентская проверка e-mail
  await dialog.getByPlaceholder('Имя').fill('Тестер E2E')
  await dialog.getByPlaceholder('name@mail.ru').fill('abc@')
  await dialog.getByPlaceholder('Имя').focus()
  await expect(dialog.locator('.field.is-bad')).toHaveCount(1)

  await dialog.getByPlaceholder('name@mail.ru').fill(email)
  await dialog.locator('select[name="segment"]').selectOption('media')
  await dialog.locator('textarea[name="comment"]').fill('Проверить просмотр отснятого без сети')
  await dialog.locator('.consent__check').click()
  await expect(submit).toBeEnabled()
  await submit.click()
  await expect(dialog.getByRole('heading', { name: 'Заявка принята' })).toBeVisible()
  await dialog.getByRole('button', { name: 'Закрыть', exact: true }).click()

  // 3. Администратор входит в панель
  await page.goto('/admin')
  await expect(page).toHaveURL(/\/admin\/login/)
  await page.getByLabel('E-mail').fill(ADMIN_EMAIL)
  await page.getByLabel('Пароль').fill('неверный-пароль')
  await page.getByRole('button', { name: 'Войти' }).click()
  await expect(page.getByRole('alert')).toHaveText('Неверный e-mail или пароль.')
  await page.getByLabel('Пароль').fill(ADMIN_PASSWORD)
  await page.getByRole('button', { name: 'Войти' }).click()
  await expect(page.getByRole('heading', { name: 'Заявки на тест прототипа' })).toBeVisible()

  // 4. Находит новую заявку поиском и открывает карточку
  await page.getByPlaceholder('Например, anna@').fill(email)
  const row = page.locator('tbody tr', { hasText: email })
  await expect(row).toHaveCount(1)
  await expect(row.locator('.badge')).toHaveText('Новая')
  await row.click()
  await expect(page.getByRole('heading', { name: /Заявка №/ })).toBeVisible()
  await expect(page.getByText('Фото и видеосъёмка')).toBeVisible()

  // 5. Меняет статус «Новая → Связались» с заметкой, изменение попадает в журнал
  await page.getByPlaceholder('Например: написали').fill('Написали на почту')
  await page.locator('button[data-status="contacted"]').click()
  await expect(page.getByRole('status')).toHaveText(/Связались/)
  await expect(page.locator('.timeline li')).toHaveCount(2)
  await expect(page.locator('.timeline li').last()).toContainText('Новая → Связались')
  await expect(page.locator('.timeline li').last()).toContainText(ADMIN_EMAIL)
  // недопустимый переход назад в «Новая» не предлагается
  await expect(page.locator('button[data-status="new"]')).toHaveCount(0)

  // 6. Статистика и выгрузка CSV
  await page.getByRole('link', { name: 'Статистика' }).click()
  await expect(page.locator('[data-test="stat-total"]')).not.toHaveText('0')
  await page.getByRole('link', { name: 'Заявки' }).click()
  const [download] = await Promise.all([page.waitForEvent('download'), page.getByRole('link', { name: 'Выгрузить CSV' }).click()])
  const csv = await (await download.createReadStream()).toArray()
  const text = Buffer.concat(csv).toString('utf8')
  expect(text.charCodeAt(0)).toBe(0xfeff) // BOM для Excel
  expect(text).toContain(email)
  expect(text).toContain('Связались')

  // 7. Выход: защищённые страницы снова недоступны
  await page.getByRole('button', { name: 'Выйти' }).click()
  await expect(page).toHaveURL(/\/admin\/login/)
  const me = await page.request.get('/api/auth/me')
  expect(me.status()).toBe(401)
})
