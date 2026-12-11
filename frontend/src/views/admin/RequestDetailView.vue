<!-- Карточка заявки: смена статуса только на допустимые значения, заметка, журнал изменений (FR-08),
     удаление персональных данных по запросу заявителя (FR-12). -->
<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { adminApi, ApiError, STATUS_TITLE, type RequestDetail, type Status } from '@/lib/api'
import { fmtDateTime } from '@/lib/format'

const props = defineProps<{ id: number }>()
const router = useRouter()

const data = ref<RequestDetail | null>(null)
const note = ref('')
const error = ref('')
const saved = ref('')
const busy = ref(false)
const notFound = ref(false)
const confirmEl = ref<HTMLDialogElement>()

async function load() {
  try {
    data.value = await adminApi.get(props.id)
    note.value = data.value.request.adminNote
  } catch (e) {
    if (e instanceof ApiError && e.status === 404) notFound.value = true
    else if (e instanceof ApiError && e.status === 401) router.replace({ name: 'login' })
    else error.value = e instanceof ApiError ? e.message : 'Не удалось загрузить заявку'
  }
}

async function update(body: { status?: Status; note?: string }, okText: string) {
  busy.value = true
  error.value = ''
  saved.value = ''
  try {
    data.value = await adminApi.update(props.id, body)
    note.value = data.value.request.adminNote
    saved.value = okText
  } catch (e) {
    error.value = e instanceof ApiError ? (Object.values(e.fields)[0] ?? e.message) : 'Не удалось сохранить'
  } finally {
    busy.value = false
  }
}

const setStatus = (s: Status) => update({ status: s, note: note.value }, `Статус изменён: «${STATUS_TITLE[s]}»`)
const saveNote = () => update({ note: note.value }, 'Заметка сохранена')

async function remove() {
  confirmEl.value?.close()
  busy.value = true
  try {
    await adminApi.remove(props.id)
    router.replace({ name: 'requests' })
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Не удалось удалить'
    busy.value = false
  }
}

onMounted(load)
</script>

<template>
  <div>
    <RouterLink class="link-quiet" :to="{ name: 'requests' }">← Все заявки</RouterLink>

    <p v-if="notFound" class="adm-empty">Заявка не найдена — возможно, она удалена.</p>

    <template v-else-if="data">
      <div class="adm-head" style="margin-top: var(--s3)">
        <div>
          <h1>Заявка № {{ data.request.id }}</h1>
          <p>Получена {{ fmtDateTime(data.request.createdAt) }} · согласие на обработку ПД, версия {{ data.request.consentVersion }}</p>
        </div>
        <span class="badge" :class="`badge--${data.request.status}`">{{ STATUS_TITLE[data.request.status] }}</span>
      </div>

      <div class="grid-2">
        <div>
          <div class="adm-card">
            <h2>Данные заявителя</h2>
            <dl class="dl">
              <dt>Имя</dt><dd>{{ data.request.name }}</dd>
              <dt>E-mail</dt><dd><a :href="`mailto:${data.request.email}`">{{ data.request.email }}</a></dd>
              <dt>Сценарий</dt><dd>{{ data.request.segmentTitle ?? 'не указан' }}</dd>
              <dt>Что хочет проверить</dt><dd style="white-space: pre-line">{{ data.request.comment || 'не указано' }}</dd>
              <dt>Источник</dt><dd>{{ data.request.utmSource ?? '—' }}</dd>
            </dl>
          </div>

          <div class="adm-card">
            <h2>Обработка</h2>
            <p class="mono" style="margin-bottom: var(--s2)">Перевести в статус:</p>
            <div class="actions">
              <button
                v-for="s in data.nextStatuses" :key="s" class="btn-line" type="button" :disabled="busy"
                :data-status="s" @click="setStatus(s)"
              >{{ STATUS_TITLE[s] }}</button>
            </div>
            <label class="adm-field" style="margin-top: var(--s3)">
              <span>Заметка администратора (видна только в админ-панели)</span>
              <textarea v-model="note" maxlength="2000" placeholder="Например: написали 25.11, ждём ответа"></textarea>
            </label>
            <div class="actions" style="margin-top: var(--s2); align-items: center">
              <button class="btn" type="button" :disabled="busy || note === data.request.adminNote" @click="saveNote">Сохранить заметку</button>
              <span v-if="saved" class="adm-ok" role="status">{{ saved }}</span>
              <span v-if="error" class="adm-error" role="alert">{{ error }}</span>
            </div>
          </div>
        </div>

        <div>
          <div class="adm-card">
            <h2>Журнал</h2>
            <ol class="timeline">
              <li v-for="e in data.log" :key="e.id">
                <div>
                  {{ e.fromStatus ? `${STATUS_TITLE[e.fromStatus]} → ${STATUS_TITLE[e.toStatus]}` : STATUS_TITLE[e.toStatus] }}
                  <small>{{ fmtDateTime(e.changedAt) }} · {{ e.changedBy ?? 'сайт' }}</small>
                  <small v-if="e.note">{{ e.note }}</small>
                </div>
              </li>
            </ol>
          </div>
          <div class="adm-card">
            <h2>Удаление данных</h2>
            <p class="mono" style="margin-bottom: var(--s2)">Если заявитель отозвал согласие. Удаление необратимо; в журнале действий останется только факт удаления.</p>
            <button class="btn-line btn-line--danger" type="button" :disabled="busy" @click="confirmEl?.showModal()">Удалить заявку</button>
          </div>
        </div>
      </div>

      <dialog ref="confirmEl" class="confirm" aria-labelledby="confirmTitle">
        <div>
          <h2 id="confirmTitle" style="font-size: 20px">Удалить заявку № {{ data.request.id }}?</h2>
          <p style="font-size: 14px">Имя, e-mail и комментарий будут удалены без возможности восстановления.</p>
          <div class="actions">
            <button class="btn-line btn-line--danger" type="button" @click="remove">Удалить навсегда</button>
            <button class="btn-line" type="button" @click="confirmEl?.close()">Отмена</button>
          </div>
        </div>
      </dialog>
    </template>
    <p v-else-if="error" class="adm-error">{{ error }}</p>
  </div>
</template>
