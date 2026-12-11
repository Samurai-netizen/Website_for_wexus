<!-- Дашборд воронки (FR-09): заявки по статусам, по сценариям и по дням. -->
<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { adminApi, ApiError, STATUSES, STATUS_TITLE, type Stats } from '@/lib/api'

const days = ref(30)
const stats = ref<Stats | null>(null)
const error = ref('')

async function load() {
  try {
    stats.value = await adminApi.stats(days.value)
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Не удалось загрузить статистику'
  }
}
watch(days, load)
onMounted(load)

const maxSeg = computed(() => Math.max(1, ...(stats.value?.bySegment.map((s) => s.count) ?? [1])))

// Столбчатая диаграмма по дням: высота столбца — доля от максимума за период
const W = 720
const H = 180
const chart = computed(() => {
  const d = stats.value?.byDay ?? []
  const max = Math.max(1, ...d.map((x) => x.count))
  const bw = W / Math.max(1, d.length)
  return {
    max,
    bars: d.map((x, i) => {
      const h = (x.count / max) * (H - 24)
      return { ...x, x: i * bw + bw * 0.15, w: bw * 0.7, y: H - 20 - h, h }
    }),
    // подписи: первая, последняя и каждая неделя; промежуточная не ставится вплотную к последней
    labels: d.filter((_, i) => i === 0 || i === d.length - 1 || (d.length > 14 ? i % 7 === 0 && d.length - 1 - i >= 4 : true)).map((x) => ({
      day: x.day.slice(8, 10) + '.' + x.day.slice(5, 7),
      // крайние подписи прижаты к краям, чтобы не обрезались
      x: d.indexOf(x) === 0 ? 0 : d.indexOf(x) === d.length - 1 ? W : d.indexOf(x) * bw + bw / 2,
      anchor: d.indexOf(x) === 0 ? 'start' : d.indexOf(x) === d.length - 1 ? 'end' : 'middle',
    })),
  }
})
const conversion = computed(() => {
  const s = stats.value
  if (!s || !s.total) return '—'
  return `${Math.round((s.byStatus.invited / s.total) * 100)}%`
})
</script>

<template>
  <div>
    <div class="adm-head">
      <div>
        <h1>Статистика</h1>
        <p>Сколько заявок пришло и на каком они этапе обработки.</p>
      </div>
      <label class="adm-field" style="width: 200px">
        <span>Период графика</span>
        <select v-model.number="days">
          <option :value="7">7 дней</option>
          <option :value="30">30 дней</option>
          <option :value="90">90 дней</option>
        </select>
      </label>
    </div>
    <p v-if="error" class="adm-error">{{ error }}</p>

    <template v-if="stats">
      <div class="tiles">
        <div class="tile"><span>Всего</span><b data-test="stat-total">{{ stats.total }}</b></div>
        <div v-for="s in STATUSES" :key="s" class="tile">
          <span>{{ STATUS_TITLE[s] }}</span><b>{{ stats.byStatus[s] }}</b>
        </div>
      </div>

      <div class="grid-2">
        <div class="adm-card">
          <h2>Заявки по дням</h2>
          <svg :viewBox="`0 0 ${W} ${H}`" role="img" :aria-label="`Заявки по дням за ${days} дней, максимум ${chart.max} в день`" style="width: 100%; height: auto">
            <line x1="0" :x2="W" :y1="H - 20" :y2="H - 20" stroke="rgba(18,22,43,.2)" />
            <g v-for="b in chart.bars" :key="b.day">
              <rect :x="b.x" :y="b.y" :width="b.w" :height="Math.max(b.h, b.count ? 2 : 0)" rx="2" fill="#009189">
                <title>{{ b.day }}: {{ b.count }}</title>
              </rect>
            </g>
            <text v-for="l in chart.labels" :key="l.day" :x="l.x" :y="H - 4" :text-anchor="l.anchor" font-family="IBM Plex Mono, monospace" font-size="11" fill="rgba(18,22,43,.6)">{{ l.day }}</text>
          </svg>
          <p class="mono" style="margin-top: var(--s2)">Доля приглашённых на тест от всех заявок: {{ conversion }}</p>
        </div>

        <div class="adm-card">
          <h2>Сценарии использования</h2>
          <div v-for="s in stats.bySegment" :key="s.code ?? 'none'" class="hbar">
            <span>{{ s.title }}</span>
            <i><span :style="{ width: (s.count / maxSeg) * 100 + '%' }"></span></i>
            <b>{{ s.count }}</b>
          </div>
          <p v-if="!stats.bySegment.length" class="adm-empty">Пока нет данных</p>
        </div>
      </div>
    </template>
  </div>
</template>
