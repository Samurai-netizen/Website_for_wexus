<!-- Публичный сайт: лента из семи экранов, мини-шапка, индикатор разделов и полоса прогресса.
     Прокрутку не перехватываем: только подсвечиваем текущий экран и перекрашиваем
     шапку и индикатор под его фон (логика из прототипа). -->
<script setup lang="ts">
import { onBeforeUnmount, onMounted, provide, ref } from 'vue'
import WexusMark from '@/components/WexusMark.vue'
import HeroSection from '@/components/landing/HeroSection.vue'
import ProblemSection from '@/components/landing/ProblemSection.vue'
import ModesSection from '@/components/landing/ModesSection.vue'
import DeviceSection from '@/components/landing/DeviceSection.vue'
import CompareSection from '@/components/landing/CompareSection.vue'
import EconomicsSection from '@/components/landing/EconomicsSection.vue'
import FinalSection from '@/components/landing/FinalSection.vue'
import RequestModal from '@/components/landing/RequestModal.vue'
import { useConfigStore } from '@/stores/config'
import { OPEN_REQUEST } from '@/lib/request'

const rail = [
  ['hero', 'Обзор'],
  ['problem', 'Проблема'],
  ['modes', 'Как работает'],
  ['device', 'Устройство'],
  ['compare', 'Сравнение'],
  ['economics', 'Экономика'],
  ['final', 'Вопросы'],
] as const

const deck = ref<HTMLElement>()
const modal = ref<InstanceType<typeof RequestModal>>()
const current = ref('hero')
const theme = ref<'dark' | 'light'>('dark')
const barOn = ref(false)
const progress = ref(0)

provide(OPEN_REQUEST, (opener) => modal.value?.open(opener))
// Настройки с сервера загружаются только в браузере; пререндер использует встроенные значения
if (!import.meta.env.SSR) useConfigStore().load()

let screenIO: IntersectionObserver | null = null
let barIO: IntersectionObserver | null = null
let heroIn = true
let finalIn = false
let lastY = 0
const mobile = () => window.matchMedia('(max-width:900px)').matches
// Скроллером может быть лента или сама страница (на узких экранах) — берём тот, что прокручивается
const scroller = () => {
  const d = deck.value!
  return d.scrollHeight - d.clientHeight > 4 ? d : (document.scrollingElement as HTMLElement)
}

function onScroll() {
  const el = scroller()
  const max = el.scrollHeight - el.clientHeight
  progress.value = max > 0 ? (el.scrollTop / max) * 100 : 0
  // на мобильном панель скрывается при прокрутке вниз и возвращается при прокрутке вверх
  if (!mobile()) return
  const y = el.scrollTop
  if (y > lastY + 6) barOn.value = false
  else if (y < lastY - 6 && !heroIn && !finalIn) barOn.value = true
  lastY = y
}

onMounted(() => {
  const screens = Array.from(deck.value!.querySelectorAll<HTMLElement>('.screen'))
  const themeMeta = document.querySelector('meta[name="theme-color"]')
  screenIO = new IntersectionObserver(
    (entries) => {
      for (const e of entries) {
        if (!e.isIntersecting) continue
        const el = e.target as HTMLElement
        current.value = el.id
        theme.value = (el.dataset.theme as 'dark' | 'light') ?? 'dark'
        // полоса браузера идёт за экраном
        themeMeta?.setAttribute('content', getComputedStyle(el).backgroundColor)
      }
    },
    { threshold: 0.55 },
  )
  screens.forEach((s) => screenIO!.observe(s))

  // Мини-шапка живёт между первым и последним экраном
  barIO = new IntersectionObserver(
    (entries) => {
      for (const e of entries) {
        if (e.target.id === 'hero') heroIn = e.isIntersecting
        if (e.target.id === 'final') finalIn = e.isIntersecting
      }
      if (mobile()) {
        if (heroIn || finalIn) barOn.value = false
      } else barOn.value = !heroIn && !finalIn
    },
    { threshold: 0.5 },
  )
  barIO.observe(document.getElementById('hero')!)
  barIO.observe(document.getElementById('final')!)

  deck.value!.addEventListener('scroll', onScroll, { passive: true })
  window.addEventListener('scroll', onScroll, { passive: true })
  window.addEventListener('resize', onScroll)
  onScroll()
})

onBeforeUnmount(() => {
  screenIO?.disconnect()
  barIO?.disconnect()
  deck.value?.removeEventListener('scroll', onScroll)
  window.removeEventListener('scroll', onScroll)
  window.removeEventListener('resize', onScroll)
})
</script>

<template>
  <a class="skip" href="#modes">Перейти к описанию продукта</a>

  <!-- Мини-шапка: появляется после первого экрана и несёт то же единственное действие -->
  <header class="bar" :class="{ 'is-on': barOn }" :data-theme="theme">
    <a class="bar__brand" href="#hero"><WexusMark /><span>wexus</span></a>
    <button class="btn btn--sm" type="button" data-request @click="modal?.open($event.currentTarget as HTMLElement)">Оставить заявку</button>
  </header>

  <!-- Индикатор положения: семь узлов на одной линии -->
  <nav class="rail" :data-theme="theme" aria-label="Разделы страницы">
    <a v-for="[id, label] in rail" :key="id" :href="`#${id}`" :aria-current="current === id ? 'true' : 'false'">
      <span class="rail__label">{{ label }}</span><span class="rail__dot"></span>
    </a>
  </nav>
  <div class="progress" aria-hidden="true"><span :style="{ width: progress + '%' }"></span></div>

  <main ref="deck" class="deck" id="deck">
    <HeroSection />
    <ProblemSection />
    <ModesSection />
    <DeviceSection />
    <CompareSection />
    <EconomicsSection />
    <FinalSection />
  </main>

  <RequestModal ref="modal" />
</template>
