// Пререндер публичной страницы на этапе сборки (NFR-07).
// Лендинг рисуется в HTML без браузера (серверный рендеринг Vue) и вставляется в dist/index.html,
// поэтому первый экран виден сразу после загрузки HTML и CSS, ещё до выполнения JavaScript.
// В браузере приложение монтируется как обычно и заменяет статическую разметку такой же живой.
import { createSSRApp } from 'vue'
import { createPinia } from 'pinia'
import { renderToString } from 'vue/server-renderer'
import LandingView from './views/LandingView.vue'

export async function render(): Promise<string> {
  const app = createSSRApp(LandingView)
  app.use(createPinia())
  return renderToString(app)
}
