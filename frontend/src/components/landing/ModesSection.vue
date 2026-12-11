<!-- Экран 3. Два режима работы: переключатель (role="tablist") и живая схема обмена данными.
     Связи прочерчиваются при первом показе экрана, затем по ним бегут «пакеты»;
     узлы мигают в момент отправки и приёма. Логика перенесена из прототипа. -->
<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { placeMarker, prefersReducedMotion } from '@/lib/request'

type Mode = 'solo' | 'local'
const mode = ref<Mode>('solo')
const live = ref(false)
const sectionEl = ref<HTMLElement>()
const schemeEl = ref<HTMLElement>()
const switchEl = ref<HTMLElement>()
const markerEl = ref<HTMLElement>()

const NS = 'http://www.w3.org/2000/svg'
const MIN_SCALE = 1 // базовый размер пакета
const MAX_SCALE = 2.5 // самый крупный — в 2,5 раза больше
const BASE_R = 2.4 // радиус при базовом размере, единицы viewBox
const BASE_SPEED = 92 // единиц в секунду при базовом размере (крупный пакет медленнее)
const FADE_LEN = 26 // путь на появление и угасание
const FADE_MAX = 0.3 // но не больше этой доли короткой связи
const TRAIL_DRAW = 620, TRAIL_STEP = 90, TRAIL_HOLD = 120, TRAIL_MELT = 300
const TRAIL_EASE = 'cubic-bezier(.33,1,.68,1)'

interface Link {
  path: SVGPathElement
  mode: string
  len: number
  from: Element | null
  to: Element | null
  dot: SVGCircleElement
  tail: { el: SVGCircleElement; lag: number }[]
  busy: boolean
  next: number
  arrived: boolean
  fade: number
  dir: 1 | -1
  scale: number
  dur: number
  t0: number
  timers: number[]
}

let links: Link[] = []
let running = false
let started = false
let io: IntersectionObserver | null = null
const reduced = prefersReducedMotion()

function activeTab(): HTMLElement | null {
  return switchEl.value?.querySelector<HTMLElement>(`button[data-mode="${mode.value}"]`) ?? null
}
function syncMarker() {
  placeMarker(markerEl.value, activeTab())
}

function activate(m: Mode) {
  mode.value = m
  nextTick(syncMarker)
  links.forEach((l) => {
    l.next = 0
    if (l.busy) idle(l, performance.now())
  })
  if (live.value && !reduced) drawTrails(m)
}

// Стрелки — штатная клавиатурная навигация для role="tablist"
function onTabKey(e: KeyboardEvent) {
  if (e.key !== 'ArrowRight' && e.key !== 'ArrowLeft') return
  const next: Mode = mode.value === 'solo' ? 'local' : 'solo'
  activate(next)
  nextTick(() => activeTab()?.focus())
}

function blink(el: Element | null) {
  if (!el) return
  el.classList.remove('is-blink')
  void (el as SVGElement).getBoundingClientRect()
  el.classList.add('is-blink')
}

function setupLinks(svg: SVGSVGElement) {
  const paths = Array.from(svg.querySelectorAll<SVGPathElement>('g[stroke-dasharray] > path'))
  links = paths.map((path) => {
    const group = path.closest('[data-mode]')
    const origin = path.getPointAtLength(0)
    const circle = () => {
      const c = document.createElementNS(NS, 'circle') as SVGCircleElement
      c.setAttribute('class', 'pkt')
      c.setAttribute('fill', '#00C2B8')
      // до первого запуска точка стоит в начале связи с нулевым радиусом
      c.setAttribute('r', '0')
      c.setAttribute('cx', origin.x.toFixed(2))
      c.setAttribute('cy', origin.y.toFixed(2))
      path.parentNode!.appendChild(c)
      return c
    }
    // шлейф: две догоняющие точки меньшего размера — пакет читается как комета
    const tail = [0.045, 0.085].map((lag) => ({ el: circle(), lag }))
    const len = path.getTotalLength()
    return {
      path,
      mode: group?.getAttribute('data-mode') ?? '',
      len,
      from: svg.querySelector('#' + path.getAttribute('data-from')),
      to: svg.querySelector('#' + path.getAttribute('data-to')),
      dot: circle(),
      tail,
      busy: false,
      next: 0,
      arrived: false,
      fade: Math.min(FADE_MAX, FADE_LEN / len),
      dir: 1,
      scale: 1,
      dur: 0,
      t0: 0,
      timers: [],
    } as Link
  })
}

function spawn(l: Link, now: number) {
  l.busy = true
  l.arrived = false
  l.dir = Math.random() < 0.5 ? 1 : -1 // в обе стороны
  l.scale = MIN_SCALE + Math.random() * (MAX_SCALE - MIN_SCALE)
  l.dot.setAttribute('r', (BASE_R * l.scale).toFixed(2))
  l.tail.forEach((t, i) => t.el.setAttribute('r', (BASE_R * l.scale * (i ? 0.42 : 0.66)).toFixed(2)))
  l.dur = (l.len / (BASE_SPEED / l.scale)) * 1000
  l.t0 = now
  blink(l.dir > 0 ? l.from : l.to) // узел отправил
}

function idle(l: Link, now: number) {
  l.busy = false
  l.dot.style.opacity = '0'
  l.tail.forEach((t) => (t.el.style.opacity = '0'))
  l.next = now + 500 + Math.random() * 3400 // случайные паузы
}

function frame(now: number) {
  if (!running) return
  for (const l of links) {
    if (l.mode !== mode.value) {
      if (l.busy) idle(l, now)
      continue
    }
    if (!l.busy) {
      if (l.next === 0) l.next = now + Math.random() * 1800
      if (now >= l.next) spawn(l, now)
      continue
    }
    const t = (now - l.t0) / l.dur
    if (t >= 1) {
      if (!l.arrived) blink(l.dir > 0 ? l.to : l.from)
      idle(l, now)
      continue
    }
    const pt = l.path.getPointAtLength(l.dir > 0 ? t * l.len : (1 - t) * l.len)
    l.dot.setAttribute('cx', pt.x.toFixed(2))
    l.dot.setAttribute('cy', pt.y.toFixed(2))
    // плавное появление у отправителя и угасание у получателя
    const fade = Math.min(1, t / l.fade, (1 - t) / l.fade)
    l.dot.style.opacity = (0.92 * fade).toFixed(3)
    l.tail.forEach((tl, k) => {
      const tt = t - tl.lag
      if (tt <= 0) {
        tl.el.style.opacity = '0'
        return
      }
      const tp = l.path.getPointAtLength(l.dir > 0 ? tt * l.len : (1 - tt) * l.len)
      tl.el.setAttribute('cx', tp.x.toFixed(2))
      tl.el.setAttribute('cy', tp.y.toFixed(2))
      const tf = Math.min(1, tt / l.fade, (1 - tt) / l.fade)
      tl.el.style.opacity = (0.92 * fade * tf * (k ? 0.2 : 0.42)).toFixed(3)
    })
    // принимающий узел мигает, когда пакет начинает гаснуть
    if (!l.arrived && t > 1 - l.fade) {
      blink(l.dir > 0 ? l.to : l.from)
      l.arrived = true
    }
  }
  requestAnimationFrame(frame)
}

function clearTrail(l: Link) {
  l.timers.forEach(clearTimeout)
  l.timers = []
  const s = l.path.style
  s.transition = ''
  s.strokeDasharray = ''
  s.strokeDashoffset = ''
}

// Связи прочерчиваются сплошными («канал поднялся»), держат паузу и распадаются в пунктир
function drawTrails(m: Mode) {
  links.forEach(clearTrail)
  links
    .filter((l) => l.mode === m)
    .forEach((l, i) => {
      const path = l.path
      const len = Math.ceil(path.getTotalLength())
      const melt = TRAIL_DRAW + i * TRAIL_STEP + TRAIL_HOLD
      path.style.transition = 'none'
      path.style.opacity = '1'
      path.style.strokeDasharray = `${len} ${len}`
      path.style.strokeDashoffset = String(len)
      void path.getBoundingClientRect()
      path.style.transition = `stroke-dashoffset ${TRAIL_DRAW}ms cubic-bezier(.22,1,.36,1) ${i * TRAIL_STEP}ms`
      path.style.strokeDashoffset = '0'
      l.timers = [
        window.setTimeout(() => {
          path.style.transition = 'none'
          path.style.strokeDasharray = '10 0'
          void path.getBoundingClientRect()
          path.style.transition = `stroke-dasharray ${TRAIL_MELT}ms ${TRAIL_EASE}`
          path.style.strokeDasharray = '5 5'
        }, melt),
        window.setTimeout(() => {
          path.style.transition = ''
          path.style.strokeDasharray = ''
          path.style.strokeDashoffset = ''
        }, melt + TRAIL_MELT + 60),
      ]
      // пакет не выезжает, пока связь не дорисована
      l.next = performance.now() + melt + TRAIL_MELT + 200 + Math.random() * 1200
    })
  // узлы по очереди подтверждают, что связь поднялась
  const svg = schemeEl.value!.querySelector('svg')!
  svg.querySelectorAll(`[data-mode="${m}"] .node-led, #led-wexus`).forEach((led, i) => {
    window.setTimeout(() => blink(led), 260 + i * 120)
  })
}

function start() {
  running = true
  requestAnimationFrame(frame)
}

onMounted(() => {
  const svg = schemeEl.value!.querySelector('svg')!
  setupLinks(svg)
  syncMarker()
  window.addEventListener('resize', syncMarker)
  document.fonts?.ready.then(syncMarker)
  // первый показ: связи появляются, когда пользователь дошёл до экрана; вне экрана кадры не тратим
  io = new IntersectionObserver(
    (entries) => {
      for (const e of entries) {
        if (e.isIntersecting) {
          if (!started) {
            started = true
            live.value = true
            if (!reduced) {
              drawTrails(mode.value)
              window.setTimeout(start, 700)
            }
          } else if (!reduced && !running) start()
        } else if (running) running = false
      }
    },
    { threshold: 0.35 },
  )
  io.observe(sectionEl.value!)
})

onBeforeUnmount(() => {
  running = false
  io?.disconnect()
  links.forEach(clearTrail)
  window.removeEventListener('resize', syncMarker)
})
</script>

<template>
<section ref="sectionEl" class="screen screen--deep" id="modes" data-theme="dark">
  <div class="wrap modes">
    <div>
      <h2 class="h-screen">Работает там, где не работает облако</h2>
      <p class="lede">Вставил накопитель — и он стал сетевым. Два способа подключения, главный — автономный: без роутера, без интернета, без учётных записей, <strong>без доступа извне.</strong></p>

      <div ref="switchEl" class="switch" role="tablist" aria-label="Режимы работы">
        <span ref="markerEl" class="switch__marker" aria-hidden="true"></span>
        <button type="button" role="tab" id="tab-solo" aria-controls="panel-solo" data-mode="solo" :aria-selected="mode === 'solo' ? 'true' : 'false'" @click="activate('solo')" @keydown="onTabKey">Без интернета</button>
        <button type="button" role="tab" id="tab-local" aria-controls="panel-local" data-mode="local" :aria-selected="mode === 'local' ? 'true' : 'false'" @click="activate('local')" @keydown="onTabKey">В домашней сети</button>
      </div>

      <div class="mode-text">
        <div :class="{ 'is-on': mode === 'solo' }" id="panel-solo" role="tabpanel" aria-labelledby="tab-solo">
          <p class="lede">Основной режим. Устройство работает от своего аккумулятора 4–10 часов и поднимает собственную сеть Wi-Fi — файлы с флешки или диска открываются там, где сети нет вообще: в поезде, на съёмке, в горах.</p>
        </div>
        <div :class="{ 'is-on': mode === 'local' }" id="panel-local" role="tabpanel" aria-labelledby="tab-local">
          <p class="lede">Дополнительный режим. Дома или в офисе устройство подключается к обычному Wi-Fi: подключённые накопители видят все устройства в этой сети, а при наличии интернета доступ появляется в любой точке мира.</p>
        </div>
      </div>

      <p class="note">К одному WEXUS одновременно подключаются до 4 устройств, а в два порта — два накопителя сразу.</p>

      <!-- порядок действий, а не список преимуществ -->
      <div class="steps">
        <div><b>1</b><span>Вставить флешку, диск или телефон</span></div>
        <div><b>2</b><span>Включить кнопкой</span></div>
        <div><b>3</b><span>Подключиться к сети WEXUS по Wi-Fi</span></div>
      </div>
    </div>

    <div class="modes__scheme">
      <div ref="schemeEl" class="scheme" :class="['is-' + mode, { 'is-live': live }]" id="scheme">
        <svg viewBox="0 -18 640 368" role="img" aria-label="Схема подключения: в домашней сети устройства соединяются через роутер, в автономном режиме — напрямую с WEXUS">
          <!-- ——— общие узлы: WEXUS слева, три клиента справа ——— -->
          <!-- ноутбук -->
          <g fill="none" stroke="#EAE8DF" stroke-width="1.1" opacity="0.8">
            <rect x="470" y="26" width="130" height="78" rx="5"/>
            <rect x="477" y="33" width="116" height="64" rx="2" opacity="0.45"/>
            <rect x="458" y="108" width="154" height="6" rx="3"/>
            <!-- телефон -->
            <rect x="508" y="138" width="54" height="92" rx="9"/>
            <rect x="514" y="147" width="42" height="74" rx="2" opacity="0.45"/>
            <!-- планшет -->
            <rect x="470" y="262" width="130" height="72" rx="6"/>
            <rect x="480" y="269" width="112" height="58" rx="2" opacity="0.45"/>
          </g>
          <circle cx="474" cy="298" r="1.8" fill="#EAE8DF" opacity="0.5"/>
          <!-- сигнальные точки: клиент подтверждает подключение -->
          <circle id="led-c0" class="node-led" cx="578" cy="47" r="3.2" fill="#00C2B8"/>
          <circle id="led-c1" class="node-led" cx="543" cy="160" r="3.2" fill="#00C2B8"/>
          <circle id="led-c2" class="node-led" cx="578" cy="283" r="3.2" fill="#00C2B8"/>
          <text x="600" y="8" text-anchor="end" font-family="IBM Plex Sans, sans-serif" font-size="12.5" fill="#EAE8DF" opacity="0.72">до 4-х устройств сразу</text>

          <!-- корпус WEXUS -->
          <rect x="40" y="148" width="176" height="64" rx="12" fill="#12162B" stroke="#737bab" stroke-width="0.8"/>
          <circle cx="62" cy="168" r="7" fill="#00C2B8" opacity="0.2"/>
          <circle id="led-wexus" class="node-led" style="--idle:1" cx="62" cy="168" r="2.6" fill="#00C2B8"/>
          <g>
            <rect x="78" y="166" width="7" height="4.4" rx="1.8" fill="#00C2B8" opacity="0.9"/>
            <rect x="88" y="166" width="7" height="4.4" rx="1.8" fill="#00C2B8" opacity="0.9"/>
            <rect x="98" y="166" width="7" height="4.4" rx="1.8" fill="#00C2B8" opacity="0.5"/>
            <rect x="108" y="166" width="7" height="4.4" rx="1.8" fill="#949cca" opacity="0.3"/>
          </g>
          <text x="56" y="199" font-family="Space Grotesk, sans-serif" font-weight="600" font-size="15" fill="#EAE8DF">wexus</text>
          <!-- накопитель пользователя в порту на торце: памяти внутри устройства нет -->
          <g>
            <rect x="30" y="175" width="10" height="10" rx="2" fill="#b3bbdd" opacity="0.85"/>
            <rect x="2" y="169" width="30" height="22" rx="6" fill="#5a628e"/>
            <rect x="2.5" y="169.5" width="29" height="21" rx="5.5" fill="none" stroke="#c3cae8" stroke-width="0.6" opacity="0.5"/>
            <circle cx="9" cy="180" r="2.4" fill="#12162B" opacity="0.7"/>
          </g>
          <text x="2" y="232" font-family="IBM Plex Sans, sans-serif" font-size="12.5" fill="#EAE8DF" opacity="0.72">твоя флешка</text>

          <!-- ——— режим 1: через существующий Wi-Fi ——— -->
          <g data-mode="local">
            <rect x="282" y="40" width="116" height="48" rx="8" fill="none" stroke="#EAE8DF" stroke-width="1.1" opacity="0.8"/>
            <g stroke="#EAE8DF" stroke-width="1.1" opacity="0.8" fill="none" stroke-linecap="round">
              <line x1="308" y1="40" x2="300" y2="20"/>
              <line x1="372" y1="40" x2="380" y2="20"/>
            </g>
            <circle id="led-router" class="node-led" cx="340" cy="64" r="3.6" fill="#00C2B8"/>
            <text x="282" y="108" font-family="IBM Plex Sans, sans-serif" font-size="12.5" fill="#EAE8DF" opacity="0.72">твой роутер</text>

            <g stroke="#00C2B8" stroke-width="1.4" fill="none" stroke-dasharray="5 5" opacity="0.9" stroke-linecap="round">
              <path data-from="led-wexus" data-to="led-router" d="M 225 172 C 254 168, 262 118, 273 82"/>
              <path data-from="led-router" data-to="led-c0" d="M 407 54 C 426 40, 444 42, 461 54"/>
              <path data-from="led-router" data-to="led-c1" d="M 407 74 C 436 96, 444 152, 499 178"/>
              <path data-from="led-router" data-to="led-c2" d="M 368 95 C 378 165, 404 252, 461 288"/>
            </g>
            <text x="40" y="262" font-family="IBM Plex Sans, sans-serif" font-size="12.5" fill="#EAE8DF" opacity="0.72">все в одной сети, стационарное питание</text>
          </g>

          <!-- ——— режим 2: собственная сеть устройства ——— -->
          <g data-mode="solo">
            <g opacity="0.2">
              <rect x="282" y="40" width="116" height="48" rx="8" fill="none" stroke="#EAE8DF" stroke-width="1.1"/>
              <g stroke="#EAE8DF" stroke-width="1.1" fill="none" stroke-linecap="round">
                <line x1="308" y1="40" x2="300" y2="20"/>
                <line x1="372" y1="40" x2="380" y2="20"/>
                <line x1="290" y1="46" x2="390" y2="82"/>
                <line x1="390" y1="46" x2="290" y2="82"/>
              </g>
            </g>
            <text x="282" y="108" font-family="IBM Plex Sans, sans-serif" font-size="12.5" fill="#EAE8DF" opacity="0.45">твой роутер</text>

            <!-- собственная сеть: волны от корпуса -->
            <g stroke="#00C2B8" fill="none" stroke-width="1.1" opacity="0.5" stroke-linecap="round">
              <path d="M 232 158 A 26 26 0 0 1 232 202"/>
              <path d="M 246 146 A 42 42 0 0 1 246 214"/>
              <path d="M 260 134 A 58 58 0 0 1 260 226"/>
            </g>
            <g stroke="#00C2B8" stroke-width="1.4" fill="none" stroke-dasharray="5 5" opacity="0.9" stroke-linecap="round">
              <path data-from="led-wexus" data-to="led-c0" d="M 292 158 C 386 152, 426 92, 461 68"/>
              <path data-from="led-wexus" data-to="led-c1" d="M 298 181 C 360 182, 430 182, 499 182"/>
              <path data-from="led-wexus" data-to="led-c2" d="M 292 200 C 356 244, 410 282, 461 292"/>
            </g>
            <text x="40" y="262" font-family="IBM Plex Sans, sans-serif" font-size="12.5" fill="#EAE8DF" opacity="0.72">своя сеть, питание от батареи</text>
          </g>
        </svg>
      </div>
    </div>
  </div>
</section>
</template>
