<!-- Экран 6. Калькулятор окупаемости (FR-04). Числа считает модуль lib/payback.ts,
     график строит lib/chart.ts. Здесь только состояние, анимация и обработка ввода.
     Значения по умолчанию и шаги приходят из API (FR-05). -->
<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { storeToRefs } from 'pinia'
import { useConfigStore } from '@/stores/config'
import { buildModel, bump, clamp, statsView, summary, type Model } from '@/lib/payback'
import { buildChart, buildHover, easeOut, type Geo } from '@/lib/chart'
import { fmt, yearWord } from '@/lib/format'
import { prefersReducedMotion } from '@/lib/request'

const FEE_MAX = 99999
const PRICE_MAX = 999999

const { config } = storeToRefs(useConfigStore())
const calc = computed(() => config.value.calc)
const lifeMonths = computed(() => calc.value.maxTermYears * 12)

// Поля ввода хранятся строками: пользователь может временно стереть число
const feeText = ref(String(calc.value.defaultFee))
const priceText = ref(String(calc.value.defaultPrice))
const term = ref(calc.value.defaultTerm)

// Значения по умолчанию пришли с сервера — подставляем, пока пользователь ничего не менял
let touched = false
watch(calc, (c) => {
  if (touched) return
  feeText.value = String(c.defaultFee)
  priceText.value = String(c.defaultPrice)
  term.value = c.defaultTerm
  update()
})

const readTarget = (): Model =>
  buildModel(clamp(Number(feeText.value), 0, FEE_MAX), clamp(Number(priceText.value), 0, PRICE_MAX), term.value)

let target = readTarget() // куда идёт анимация
const shown = reactive<Model>({ ...target }) // что нарисовано сейчас
const reveal = ref(1) // доля прочерченного графика при первом показе
const hoverM = ref<number | null>(null)
const tick = ref(0) // счётчик перерисовок — чтобы computed пересчитывались вслед за анимацией

const wrapEl = ref<HTMLElement>()
const boardEl = ref<HTMLElement>()
const canvasEl = ref<HTMLElement>()
const chartEl = ref<SVGSVGElement>()
const tipEl = ref<HTMLElement>()
const baseHtml = ref('')
const hoverHtml = ref('')
const pending = ref(false)
const revealed = ref(false)
const announceText = ref('')
const tipPos = ref('translate(0px,0px)')
const tipData = reactive({ title: '', sub: '', own: '', diffLabel: '', diff: '' })
let geo: Geo | null = null
let tween = 0
let announceTimer = 0
let ro: ResizeObserver | null = null
let io: IntersectionObserver | null = null
const reduced = prefersReducedMotion()

// Ширина подписи по настоящему шрифту: по ней считаются поля и коллизии подписей
// Холст создаётся при первом измерении: при пререндере на этапе сборки document нет
let ctx: CanvasRenderingContext2D | null = null
const textW = (text: string, font: string) => {
  ctx ??= document.createElement('canvas').getContext('2d')!
  ctx.font = font
  return ctx.measureText(text).width
}

const stats = computed(() => {
  void tick.value
  return statsView(shown, target, lifeMonths.value)
})

function draw() {
  const canvas = canvasEl.value
  if (!canvas) return
  const W = canvas.clientWidth
  const H = canvas.clientHeight
  if (!W || !H) return
  chartEl.value!.setAttribute('viewBox', `0 0 ${W} ${H}`)
  const r = buildChart({ W, H, shown, target, reveal: reveal.value, lifeMonths: lifeMonths.value, textW })
  geo = r.geo
  baseHtml.value = r.html
  tick.value++
  drawHover()
}

// Перекрестие и подсказка — отдельным слоем, чтобы не перерисовывать весь график
function drawHover() {
  if (hoverM.value == null || !geo || reveal.value < 1) {
    hoverHtml.value = ''
    tipData.title = ''
    return
  }
  const m = Math.max(0, Math.min(Math.round(shown.months), hoverM.value))
  const h = buildHover(geo, shown, m)
  hoverHtml.value = h.html
  const diff = h.spent - shown.price
  tipData.title = m === 0 ? 'день покупки' : `${m}-й месяц`
  tipData.sub = `${fmt(h.spent)} ₽`
  tipData.own = `${fmt(shown.price)} ₽`
  tipData.diffLabel = diff >= 0 ? 'экономия' : 'до окупаемости'
  tipData.diff = `${fmt(Math.abs(diff))} ₽`
  nextTick(() => {
    const tip = tipEl.value
    if (!tip || !geo) return
    const w = tip.offsetWidth
    const th = tip.offsetHeight
    let left: number
    let top: number
    // сбоку от перекрестия, где есть место; на узком графике — над точками или под ними
    if (h.x + 16 + w <= geo.W || h.x - 16 - w >= 0) {
      left = h.x + 16 + w <= geo.W ? h.x + 16 : h.x - 16 - w
      top = Math.max(0, Math.min((h.ys + h.yo) / 2 - th / 2, geo.H - th))
    } else {
      left = Math.max(0, Math.min(h.x - w / 2, geo.W - w))
      top = Math.min(h.ys, h.yo) - th - 14
      if (top < 0) top = Math.min(Math.max(h.ys, h.yo) + 14, geo.H - th)
    }
    tipPos.value = `translate(${Math.round(left)}px,${Math.round(top)}px)`
  })
}

function announce() {
  clearTimeout(announceTimer)
  announceTimer = window.setTimeout(() => (announceText.value = summary(target, lifeMonths.value)), 700)
}

// Новые числа: цифры и график догоняют их за полсекунды
function update() {
  target = readTarget()
  announce()
  if (reduced) {
    Object.assign(shown, target)
    draw()
    return
  }
  const from = { ...shown }
  const t0 = performance.now()
  const id = ++tween
  const frame = (now: number) => {
    if (id !== tween) return
    const p = Math.max(0, Math.min(1, (now - t0) / 480))
    const k = easeOut(p)
    if (p < 1) {
      shown.fee = from.fee + (target.fee - from.fee) * k
      shown.price = from.price + (target.price - from.price) * k
      shown.months = from.months + (target.months - from.months) * k
      shown.top = from.top + (target.top - from.top) * k
    } else Object.assign(shown, target)
    draw()
    if (p < 1) requestAnimationFrame(frame)
  }
  requestAnimationFrame(frame)
}

function onInput(field: 'fee' | 'price', e: Event) {
  touched = true
  const v = (e.target as HTMLInputElement).value
  if (field === 'fee') feeText.value = v
  else priceText.value = v
  update()
}
function onTerm(v: number) {
  touched = true
  term.value = v
  update()
}

// Поле по ширине числа: единица стоит вплотную к цифрам
const fitWidth = (v: string) => `calc(${Math.max(1, v.length) + 0.4}ch + var(--s3))`

// Степперы: шаг из настроек, значение встаёт на сетку шага; удержание — автоповтор.
// Мышь и перо реагируют сразу, палец — на отпускание (касание может оказаться прокруткой).
function stepper(field: 'fee' | 'price', dir: 1 | -1) {
  let delay = 0
  let repeat = 0
  let last = -1e6
  let held = false
  const step = () => {
    last = performance.now()
    const isFee = field === 'fee'
    const cur = Number(isFee ? feeText.value : priceText.value) || 0
    const next = bump(cur, isFee ? calc.value.feeStep : calc.value.priceStep, dir, 0, isFee ? FEE_MAX : PRICE_MAX)
    if (next === cur) return
    touched = true
    if (isFee) feeText.value = String(next)
    else priceText.value = String(next)
    update()
  }
  const stop = () => {
    clearTimeout(delay)
    clearInterval(repeat)
  }
  return {
    pointerdown(e: PointerEvent) {
      if (e.button !== 0) return
      stop()
      held = false
      if (e.pointerType !== 'touch') step()
      delay = window.setTimeout(() => {
        held = true
        repeat = window.setInterval(step, 70)
      }, 420)
    },
    pointerup(e: PointerEvent) {
      if (e.pointerType === 'touch' && !held) step()
      stop()
    },
    pointerleave() {
      held = true
      stop()
    },
    pointercancel() {
      held = true
      stop()
    },
    // Enter и пробел приходят как click; свои же нажатия отсекаем по времени
    click() {
      if (performance.now() - last > 350) step()
    },
  }
}
const steppers = {
  feeDown: stepper('fee', -1),
  feeUp: stepper('fee', 1),
  priceDown: stepper('price', -1),
  priceUp: stepper('price', 1),
}

// Наведение, касание, клавиатура
const clampM = (m: number) => Math.max(0, Math.min(target.months, m))
function onPoint(e: PointerEvent) {
  if (!geo) return
  const r = chartEl.value!.getBoundingClientRect()
  hoverM.value = clampM(Math.round(((e.clientX - r.left - geo.ML) / geo.PW) * shown.months))
  drawHover()
}
function onLeave(e: PointerEvent) {
  if (e.pointerType !== 'mouse') return // на таче подсказка живёт до касания мимо графика
  hoverM.value = null
  drawHover()
}
function onDocPointer(e: PointerEvent) {
  if (hoverM.value != null && !chartEl.value?.contains(e.target as Node)) {
    hoverM.value = null
    drawHover()
  }
}
function onFocus() {
  if (hoverM.value != null) return
  hoverM.value = clampM(target.fee > 0 && target.price > 0 ? Math.ceil(target.price / target.fee) : target.months)
  drawHover()
}
function onBlur() {
  hoverM.value = null
  drawHover()
}
function onKey(e: KeyboardEvent) {
  let m = hoverM.value ?? 0
  const st = e.shiftKey ? 12 : 1
  if (e.key === 'ArrowRight') m += st
  else if (e.key === 'ArrowLeft') m -= st
  else if (e.key === 'Home') m = 0
  else if (e.key === 'End') m = target.months
  else if (e.key === 'Escape') {
    hoverM.value = null
    drawHover()
    e.preventDefault()
    return
  } else return
  e.preventDefault()
  hoverM.value = clampM(m)
  drawHover()
}

// Пока вкладка скрыта, кадры анимации не идут — при возвращении показываем актуальные числа
function onVisibility() {
  if (document.visibilityState === 'visible') {
    Object.assign(shown, target)
    draw()
  }
}

// Первый показ: цифры поднимаются, линии прочерчиваются слева направо
function playReveal() {
  const t0 = performance.now()
  const frame = (now: number) => {
    reveal.value = Math.max(0, Math.min(1, (now - t0) / 1100))
    draw()
    if (reveal.value < 1) requestAnimationFrame(frame)
  }
  requestAnimationFrame(frame)
}

const termWord = (n: number) => yearWord(n)

onMounted(() => {
  if ('IntersectionObserver' in window && !reduced) {
    reveal.value = 0
    pending.value = true
    io = new IntersectionObserver(
      (entries) => {
        if (!entries[0].isIntersecting) return
        io?.disconnect()
        pending.value = false
        revealed.value = true
        playReveal()
      },
      { threshold: 0.12 },
    )
    io.observe(boardEl.value!)
  }
  draw()
  announceText.value = summary(target, lifeMonths.value)
  ro = new ResizeObserver(() => draw())
  ro.observe(canvasEl.value!)
  document.fonts?.ready.then(draw)
  document.addEventListener('pointerdown', onDocPointer)
  document.addEventListener('visibilitychange', onVisibility)
})

onBeforeUnmount(() => {
  tween++
  ro?.disconnect()
  io?.disconnect()
  clearTimeout(announceTimer)
  document.removeEventListener('pointerdown', onDocPointer)
  document.removeEventListener('visibilitychange', onVisibility)
})
</script>

<template>
  <section class="screen screen--quartz" id="economics" data-theme="light">
    <div ref="wrapEl" class="wrap econ" :class="{ 'is-pending': pending, 'is-in': revealed }">
      <div class="econ__head">
        <h2 class="h-screen">Аренда тратит бюджет вечно. Покупка&nbsp;— это инвестиция.</h2>
        <p class="lede">Накопитель у тебя уже есть — платишь только за сам WEXUS, один раз. Цена устройства ещё не определена, поэтому цифры подставляешь ты: смоделируй свой тариф и свою гипотезу цены.</p>
      </div>

      <div ref="boardEl" class="econ__board" :class="{ 'has-payback': stats.pays }">
        <!-- ввод: две цифры пользователя -->
        <div class="calc">
          <div class="calc__field">
            <label class="calc__label" for="fee">Платишь за облако сейчас</label>
            <div class="num">
              <input
                id="fee" type="number" :value="feeText" min="0" :max="FEE_MAX" :step="calc.feeStep"
                inputmode="numeric" aria-describedby="feeHint" :style="{ width: fitWidth(feeText) }"
                @input="onInput('fee', $event)"
              >
              <label class="num__unit" for="fee">₽ в месяц</label>
              <button class="num__btn" type="button" aria-label="Уменьшить тариф" v-on="steppers.feeDown"><svg viewBox="0 0 12 12" aria-hidden="true"><path d="M2 6h8" /></svg></button>
              <button class="num__btn" type="button" aria-label="Увеличить тариф" v-on="steppers.feeUp"><svg viewBox="0 0 12 12" aria-hidden="true"><path d="M2 6h8M6 2v8" /></svg></button>
            </div>
            <p class="calc__hint" id="feeHint">сумма, которая списывается каждый месяц</p>
          </div>
          <div class="calc__field">
            <label class="calc__label" for="price">Цена WEXUS без накопителя</label>
            <div class="num">
              <input
                id="price" type="number" :value="priceText" min="0" :max="PRICE_MAX" :step="calc.priceStep"
                inputmode="numeric" aria-describedby="priceHint" :style="{ width: fitWidth(priceText) }"
                @input="onInput('price', $event)"
              >
              <label class="num__unit" for="price">₽ разово</label>
              <button class="num__btn" type="button" aria-label="Уменьшить цену" v-on="steppers.priceDown"><svg viewBox="0 0 12 12" aria-hidden="true"><path d="M2 6h8" /></svg></button>
              <button class="num__btn" type="button" aria-label="Увеличить цену" v-on="steppers.priceUp"><svg viewBox="0 0 12 12" aria-hidden="true"><path d="M2 6h8M6 2v8" /></svg></button>
            </div>
            <p class="calc__hint" id="priceHint">накопитель свой — его покупать не нужно</p>
          </div>
          <!-- срок задаёт пользователь: окупаемость от него не зависит, а итог — зависит -->
          <fieldset class="term" aria-describedby="termHint">
            <legend class="calc__label">Сколько лет будешь пользоваться</legend>
            <div class="term__opts" :style="{ gridTemplateColumns: `repeat(${calc.terms.length},minmax(0,1fr))` }">
              <label v-for="y in calc.terms" :key="y">
                <input type="radio" name="term" :value="y" :checked="y === term" @change="onTerm(y)"><span>{{ y }}<i class="sr-only"> {{ termWord(y) }}</i></span>
              </label>
            </div>
            <p class="calc__hint" id="termHint">расчёт — на срок до {{ calc.maxTermYears }}&nbsp;{{ termWord(calc.maxTermYears) }}</p>
          </fieldset>

          <!-- месяц владения: подписка против цены, разделённой на выбранный срок -->
          <div class="permo">
            <p class="calc__label">В пересчёте на месяц</p>
            <span class="permo__name">подписка</span><i class="permo__bar"><span :style="{ width: stats.subBar + '%' }"></span></i><b>{{ stats.perMonthSub }}</b>
            <span class="permo__name">WEXUS</span><i class="permo__bar permo__bar--own"><span :style="{ width: stats.ownBar + '%' }"></span></i><b>{{ stats.perMonthOwn }}</b>
          </div>
        </div>

        <!-- итог: три цифры и график -->
        <div class="viz">
          <dl class="stats">
            <div class="stat">
              <dt>Подписка за <span>{{ stats.horizon }}</span></dt>
              <dd class="stat__value" data-test="total">{{ stats.total }}</dd>
              <dd class="stat__sub">{{ stats.totalSub }}</dd>
            </div>
            <div class="stat">
              <dt>Окупаемость</dt>
              <dd class="stat__value"><i class="stat__node" aria-hidden="true"></i><span data-test="payback">{{ stats.be }}</span></dd>
              <dd class="stat__sub">{{ stats.beSub }}</dd>
            </div>
            <div class="stat">
              <dt>{{ stats.saveLabel }}</dt>
              <dd class="stat__value" data-test="save">{{ stats.save }}</dd>
              <dd class="stat__sub">{{ stats.saveSub }}</dd>
            </div>
          </dl>
          <p class="sr-only" aria-live="polite">{{ announceText }}</p>

          <figure class="plot">
            <div class="plot__head">
              <ul class="plot__legend">
                <li><i class="key key--sub"></i>подписка</li>
                <li><i class="key key--own"></i>WEXUS, один платёж</li>
                <li><i class="key key--wash"></i>экономия</li>
              </ul>
            </div>
            <div ref="canvasEl" class="plot__canvas">
              <!-- Разметка графика строится из чисел (lib/chart.ts), пользовательский текст туда не попадает -->
              <svg
                ref="chartEl" role="img" tabindex="0" aria-labelledby="chartTitle"
                @pointermove="onPoint" @pointerdown="onPoint" @pointerleave="onLeave"
                @focus="onFocus" @blur="onBlur" @keydown="onKey"
              >
                <title id="chartTitle">График накопленных расходов: подписка против разовой покупки. С клавиатуры: стрелки влево и вправо — по месяцам, Shift со стрелкой — по годам.</title>
                <g v-html="baseHtml"></g>
                <g v-html="hoverHtml"></g>
              </svg>
              <div ref="tipEl" class="tip" aria-hidden="true" :hidden="!tipData.title" :style="{ transform: tipPos }">
                <p class="tip__title">{{ tipData.title }}</p>
                <div class="tip__row"><i class="key key--sub"></i><span>подписка</span><b>{{ tipData.sub }}</b></div>
                <div class="tip__row"><i class="key key--own"></i><span>WEXUS</span><b>{{ tipData.own }}</b></div>
                <div class="tip__row tip__row--diff"><i></i><span>{{ tipData.diffLabel }}</span><b>{{ tipData.diff }}</b></div>
              </div>
            </div>
            <figcaption class="note">Проведи по графику — он покажет расходы на любой месяц выбранного срока.</figcaption>
          </figure>
        </div>
      </div>
    </div>
  </section>
</template>
