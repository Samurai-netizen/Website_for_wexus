<!-- Вход администратора (FR-06). После входа сервер ставит HttpOnly-cookie сессии
     и возвращает CSRF-токен, который клиент прикладывает к изменяющим запросам. -->
<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import '@/styles/admin.css'
import WexusMark from '@/components/WexusMark.vue'
import { useAuthStore } from '@/stores/auth'
import { ApiError } from '@/lib/api'

const auth = useAuthStore()
const router = useRouter()
const route = useRoute()
const email = ref('')
const password = ref('')
const error = ref('')
const busy = ref(false)

async function submit() {
  error.value = ''
  if (!email.value || !password.value) {
    error.value = 'Введи e-mail и пароль.'
    return
  }
  busy.value = true
  try {
    await auth.login(email.value.trim(), password.value)
    const next = typeof route.query.next === 'string' && route.query.next.startsWith('/admin') ? route.query.next : '/admin'
    router.replace(next)
  } catch (e) {
    error.value =
      e instanceof ApiError && e.status === 429
        ? 'Слишком много попыток входа. Подожди несколько минут.'
        : e instanceof ApiError && e.status === 401
          ? 'Неверный e-mail или пароль.'
          : e instanceof ApiError
            ? e.message
            : 'Не удалось войти.'
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <section class="screen screen--deep login">
    <form class="login__card" novalidate @submit.prevent="submit">
      <div class="login__brand"><WexusMark color="#EAE8DF" /><span>wexus</span><small>админ-панель</small></div>
      <h1 class="modal__title">Вход для администратора</h1>
      <label class="field">
        <span class="field__label">E-mail</span>
        <input v-model="email" type="email" name="email" autocomplete="username" required>
      </label>
      <label class="field">
        <span class="field__label">Пароль</span>
        <input v-model="password" type="password" name="password" autocomplete="current-password" required>
      </label>
      <p v-if="error" class="login__error" role="alert">{{ error }}</p>
      <button class="btn" type="submit" :disabled="busy">{{ busy ? 'Входим…' : 'Войти' }}</button>
      <RouterLink class="link-quiet" to="/">← На сайт</RouterLink>
    </form>
  </section>
</template>

<style scoped>
.login {
  min-height: 100vh;
  align-items: center;
}
.login__card {
  position: relative;
  z-index: 1;
  width: min(420px, 100%);
  display: grid;
  gap: var(--s3);
  padding: var(--s5) var(--s4) var(--s4);
  background: var(--ink);
  border: 1px solid rgba(var(--quartz-rgb), 0.14);
  border-radius: var(--r);
  box-shadow: 0 30px 80px rgba(0, 0, 0, 0.5);
  --hair: rgba(var(--quartz-rgb), 0.16);
  --panel: rgba(var(--quartz-rgb), 0.05);
}
.login__brand {
  display: flex;
  align-items: center;
  gap: var(--s2);
  font-family: 'Space Grotesk', sans-serif;
  font-weight: 600;
  font-size: 22px;
}
.login__brand svg {
  width: 26px;
  height: 22px;
}
.login__brand small {
  font-family: 'IBM Plex Mono', monospace;
  font-weight: 400;
  font-size: 12px;
  opacity: 0.6;
}
.login__error {
  font-size: 13.5px;
  color: #ff8a7a;
}
</style>
