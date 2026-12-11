import { defineStore } from 'pinia'
import { ref } from 'vue'
import { adminApi, ApiError, setCsrf } from '@/lib/api'

// Состояние входа администратора. Токен сессии хранится в HttpOnly-cookie и
// недоступен скрипту; здесь только e-mail и CSRF-токен из ответа сервера.
export const useAuthStore = defineStore('auth', () => {
  const email = ref<string | null>(null)
  const checked = ref(false)

  async function check(): Promise<boolean> {
    try {
      const me = await adminApi.me()
      email.value = me.email
      setCsrf(me.csrfToken)
    } catch (e) {
      if (!(e instanceof ApiError) || e.status !== 401) throw e
      email.value = null
    } finally {
      checked.value = true
    }
    return email.value !== null
  }

  async function login(mail: string, password: string) {
    const me = await adminApi.login(mail, password)
    email.value = me.email
    setCsrf(me.csrfToken)
    checked.value = true
  }

  async function logout() {
    try {
      await adminApi.logout()
    } finally {
      email.value = null
      setCsrf('')
    }
  }

  return { email, checked, check, login, logout }
})
