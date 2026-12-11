// Вставляет пререндеренный лендинг в dist/index.html (вызывается из npm run build).
import { readFile, writeFile, rm } from 'node:fs/promises'
import { fileURLToPath, pathToFileURL } from 'node:url'

const root = fileURLToPath(new URL('..', import.meta.url))
const { render } = await import(pathToFileURL(root + 'dist-ssr/entry-prerender.js').href)
const html = await render()
const file = root + 'dist/index.html'
const page = await readFile(file, 'utf8')
const mark = '<div id="app"></div>'
if (!page.includes(mark)) throw new Error('В dist/index.html нет <div id="app"></div>')
if (!html.includes('id="hero"')) throw new Error('Пререндер не содержит первого экрана')
// app.html — обычная оболочка SPA без пререндера: её nginx отдаёт для /admin и прочих путей,
// чтобы там не мелькала разметка лендинга.
await writeFile(root + 'dist/app.html', page)
// На главной основной модуль подключает boot.js после первой отрисовки.
const script = page.match(/<script type="module" crossorigin src="([^"]+)"><\/script>/)
if (!script) throw new Error('В dist/index.html не найден модульный скрипт приложения')
const landing = page
  .replace(script[0], `<script src="/boot.js" defer data-app="${script[1]}"></script>`)
  .replace(mark, `<div id="app">${html}</div>`)
await writeFile(file, landing)
await rm(root + 'dist-ssr', { recursive: true, force: true })
console.log(`prerender: в index.html вставлено ${(html.length / 1024).toFixed(1)} КБ разметки лендинга`)
