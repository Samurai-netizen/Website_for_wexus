<!-- Список заявок (FR-07): фильтр по статусу и сценарию, поиск по имени и e-mail,
     сортировка, пагинация; выгрузка в CSV с теми же фильтрами (FR-10).
     Состояние фильтров хранится в адресе страницы — ссылку можно открыть заново. -->
<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { adminApi, ApiError, STATUSES, STATUS_TITLE, type RequestPage, type Segment, type Stats, publicApi } from '@/lib/api'
import { fmtDateTime } from '@/lib/format'

const route = useRoute()
const router = useRouter()

const page = ref<RequestPage | null>(null)
const counts = ref<Stats['byStatus'] | null>(null)
const segments = ref<Segment[]>([])
const loading = ref(false)
const error = ref('')

const q = (k: string) => (typeof route.query[k] === 'string' ? (route.query[k] as string) : '')
const status = computed(() => q('status'))
const segment = computed(() => q('segment'))
const sort = computed(() => q('sort') || '-created_at')
const pageNo = computed(() => Number(q('page')) || 1)
const search = ref(q('q'))

const params = computed(() => {
  const p = new URLSearchParams()
  if (status.value) p.set('status', status.value)
  if (segment.value) p.set('segment', segment.value)
  if (search.value.trim()) p.set('q', search.value.trim())
  return p
})
const csvHref = computed(() => adminApi.csvUrl(params.value))
const pages = computed(() => (page.value ? Math.max(1, Math.ceil(page.value.total / page.value.perPage)) : 1))

function setQuery(patch: Record<string, string>) {
  const query = { ...route.query, ...patch }
  for (const k of Object.keys(query)) if (!query[k]) delete query[k]
  if (!('page' in patch)) delete query.page
  router.replace({ query })
}

let debounce = 0
watch(search, (v) => {
  clearTimeout(debounce)
  debounce = window.setTimeout(() => setQuery({ q: v.trim() }), 300)
})

async function load() {
  loading.value = true
  error.value = ''
  try {
    const p = new URLSearchParams(params.value)
    p.set('sort', sort.value)
    p.set('page', String(pageNo.value))
    const [list, st] = await Promise.all([adminApi.list(p), adminApi.stats(1)])
    page.value = list
    counts.value = st.byStatus
  } catch (e) {
    if (e instanceof ApiError && e.status === 401) router.replace({ name: 'login', query: { next: route.fullPath } })
    else error.value = e instanceof ApiError ? e.message : 'Не удалось загрузить заявки'
  } finally {
    loading.value = false
  }
}

watch(() => route.query, load)
onMounted(async () => {
  load()
  segments.value = (await publicApi.config().catch(() => null))?.segments ?? []
})

const totalAll = computed(() => (counts.value ? Object.values(counts.value).reduce((a, b) => a + b, 0) : 0))
</script>

<template>
  <div>
    <div class="adm-head">
      <div>
        <h1>Заявки на тест прототипа</h1>
        <p>Новые заявки приходят с публичного сайта. Нажми на строку, чтобы открыть карточку.</p>
      </div>
      <a class="btn-line" :href="csvHref" download>Выгрузить CSV</a>
    </div>

    <div class="chips" role="group" aria-label="Фильтр по статусу">
      <button class="chip" type="button" :aria-pressed="!status ? 'true' : 'false'" @click="setQuery({ status: '' })">
        Все<b>{{ totalAll }}</b>
      </button>
      <button
        v-for="s in STATUSES" :key="s" class="chip" type="button" :aria-pressed="status === s ? 'true' : 'false'"
        @click="setQuery({ status: s })"
      >{{ STATUS_TITLE[s] }}<b>{{ counts?.[s] ?? 0 }}</b></button>
    </div>

    <div class="toolbar">
      <label class="adm-field">
        <span>Поиск по имени или e-mail</span>
        <input v-model="search" class="adm-input" type="search" placeholder="Например, anna@" maxlength="100">
      </label>
      <label class="adm-field">
        <span>Сценарий</span>
        <select :value="segment" @change="setQuery({ segment: ($event.target as HTMLSelectElement).value })">
          <option value="">Все сценарии</option>
          <option v-for="s in segments" :key="s.code" :value="s.code">{{ s.title }}</option>
        </select>
      </label>
      <label class="adm-field">
        <span>Сортировка</span>
        <select :value="sort" @change="setQuery({ sort: ($event.target as HTMLSelectElement).value })">
          <option value="-created_at">Сначала новые</option>
          <option value="created_at">Сначала старые</option>
          <option value="name">Имя А→Я</option>
          <option value="-name">Имя Я→А</option>
          <option value="status">По статусу</option>
        </select>
      </label>
    </div>

    <p v-if="error" class="adm-error" role="alert">{{ error }}</p>

    <div class="adm-card" :aria-busy="loading">
      <table v-if="page && page.items.length" class="adm-table">
        <thead>
          <tr>
            <th>№</th>
            <th>Дата</th>
            <th>Имя и e-mail</th>
            <th class="hide-sm">Сценарий</th>
            <th>Статус</th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="r in page.items" :key="r.id" tabindex="0"
            @click="router.push({ name: 'request', params: { id: r.id } })"
            @keydown.enter="router.push({ name: 'request', params: { id: r.id } })"
          >
            <td class="mono">{{ r.id }}</td>
            <td class="mono">{{ fmtDateTime(r.createdAt) }}</td>
            <td>{{ r.name }}<small>{{ r.email }}</small></td>
            <td class="hide-sm">{{ r.segmentTitle ?? '—' }}<small v-if="r.comment">{{ r.comment.length > 70 ? r.comment.slice(0, 70) + '…' : r.comment }}</small></td>
            <td><span class="badge" :class="`badge--${r.status}`">{{ STATUS_TITLE[r.status] }}</span></td>
          </tr>
        </tbody>
      </table>
      <p v-else-if="!loading" class="adm-empty">
        {{ status || segment || search ? 'По этим условиям заявок нет.' : 'Заявок пока нет. Они появятся, когда посетители заполнят форму на сайте.' }}
      </p>
      <p v-else class="adm-empty">Загружаем…</p>
    </div>

    <div v-if="page && page.total > page.perPage" class="pager">
      <span>Показано {{ (page.page - 1) * page.perPage + 1 }}–{{ Math.min(page.page * page.perPage, page.total) }} из {{ page.total }}</span>
      <div>
        <button class="btn-line btn-line--sm" type="button" :disabled="page.page <= 1" @click="setQuery({ page: String(page.page - 1) })">← Назад</button>
        <button class="btn-line btn-line--sm" type="button" :disabled="page.page >= pages" @click="setQuery({ page: String(page.page + 1) })">Вперёд →</button>
      </div>
    </div>
  </div>
</template>
