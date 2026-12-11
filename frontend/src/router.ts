import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from './stores/auth'
// Лендинг — точка входа большинства посетителей: подключается сразу, без отдельного чанка,
// чтобы не было второго сетевого запроса перед первой отрисовкой. Админ-панель грузится лениво.
import LandingView from './views/LandingView.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'landing', component: LandingView },
    { path: '/admin/login', name: 'login', component: () => import('./views/admin/LoginView.vue') },
    {
      path: '/admin',
      component: () => import('./views/admin/AdminLayout.vue'),
      meta: { auth: true },
      children: [
        { path: '', name: 'requests', component: () => import('./views/admin/RequestsView.vue') },
        { path: 'requests/:id', name: 'request', component: () => import('./views/admin/RequestDetailView.vue'), props: (r) => ({ id: Number(r.params.id) }) },
        { path: 'stats', name: 'stats', component: () => import('./views/admin/StatsView.vue') },
        { path: 'settings', name: 'settings', component: () => import('./views/admin/SettingsView.vue') },
      ],
    },
    { path: '/:pathMatch(.*)*', name: 'not-found', component: () => import('./views/NotFoundView.vue') },
  ],
  // Якорные ссылки лендинга (#problem и т. п.) прокручивает сам браузер внутри .deck
  scrollBehavior: (to) => (to.hash ? false : { top: 0 }),
})

// Защищённые маршруты: без действующей сессии — на страницу входа (FR-06)
router.beforeEach(async (to) => {
  if (!to.matched.some((r) => r.meta.auth)) return true
  const auth = useAuthStore()
  if (!auth.checked || !auth.email) {
    const ok = await auth.check().catch(() => false)
    if (!ok) return { name: 'login', query: { next: to.fullPath } }
  }
  return true
})
