<script setup lang="ts">
import { useRoute, useRouter } from 'vue-router'
import '@/styles/admin.css'
import WexusMark from '@/components/WexusMark.vue'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()
const route = useRoute()

async function logout() {
  await auth.logout()
  router.replace({ name: 'login' })
}
</script>

<template>
  <div class="adm">
    <aside class="adm-side">
      <RouterLink class="adm-brand" to="/admin"><WexusMark color="#EAE8DF" />wexus<small>admin</small></RouterLink>
      <nav class="adm-nav" aria-label="Разделы админ-панели">
        <RouterLink to="/admin" :class="{ 'is-active': route.name === 'request' }"><i></i>Заявки</RouterLink>
        <RouterLink to="/admin/stats"><i></i>Статистика</RouterLink>
        <RouterLink to="/admin/settings"><i></i>Настройки сайта</RouterLink>
        <a href="/" target="_blank" rel="noopener"><i></i>Открыть сайт ↗</a>
      </nav>
      <div class="adm-user">
        <span>{{ auth.email }}</span>
        <button class="btn-line btn-line--sm" type="button" style="color: inherit; border-color: rgba(234,232,223,.25)" @click="logout">Выйти</button>
      </div>
    </aside>
    <main class="adm-main">
      <RouterView />
    </main>
  </div>
</template>
