<!-- Настройки публичного сайта (FR-05): значения калькулятора, поддерживаемые накопители и характеристики.
     После сохранения сайт берёт новые значения при следующей загрузке, без пересборки. -->
<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { adminApi, ApiError, type SiteSettings, type StorageCode } from '@/lib/api'

const s = ref<SiteSettings | null>(null)
const termsText = ref('')
const errors = ref<Record<string, string>>({})
const saved = ref(false)
const busy = ref(false)
const error = ref('')

async function load() {
  try {
    s.value = await adminApi.settings()
    termsText.value = s.value.calc.terms.join(', ')
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : 'Не удалось загрузить настройки'
  }
}

async function save() {
  if (!s.value) return
  busy.value = true
  saved.value = false
  errors.value = {}
  error.value = ''
  const terms = termsText.value
    .split(/[,\s;]+/)
    .filter(Boolean)
    .map(Number)
  try {
    s.value = await adminApi.saveSettings({ ...s.value, calc: { ...s.value.calc, terms } })
    termsText.value = s.value.calc.terms.join(', ')
    saved.value = true
  } catch (e) {
    if (e instanceof ApiError && e.status === 422) errors.value = e.fields
    else error.value = e instanceof ApiError ? e.message : 'Не удалось сохранить'
  } finally {
    busy.value = false
  }
}

// Тип накопителя выбирает рисунок на чертеже сайта, поэтому выбирается из известного списка
const KIND_CODES: { code: StorageCode; title: string }[] = [
  { code: 'flash', title: 'Флешка' },
  { code: 'ssd', title: 'SSD' },
  { code: 'hdd', title: 'HDD' },
  { code: 'phone', title: 'Телефон' },
]
const freeCode = () => KIND_CODES.find((k) => !s.value!.storageKinds.some((x) => x.code === k.code))
function addKind() {
  const free = freeCode()
  if (free) s.value!.storageKinds.push({ code: free.code, label: free.title, connection: '', note: '' })
}
const addSpec = () => s.value!.specs.push({ label: '', value: '', preliminary: true })

onMounted(load)
</script>

<template>
  <div>
    <div class="adm-head">
      <div>
        <h1>Настройки сайта</h1>
        <p>Значения по умолчанию в калькуляторе, накопители, которые можно подключить, и таблица характеристик.</p>
      </div>
    </div>
    <p v-if="error" class="adm-error">{{ error }}</p>

    <form v-if="s" novalidate @submit.prevent="save">
      <div class="adm-card">
        <h2>Калькулятор окупаемости</h2>
        <div class="form-grid">
          <label class="adm-field"><span>Плата за облако по умолчанию, ₽/мес</span>
            <input v-model.number="s.calc.defaultFee" class="adm-input" type="number" min="0" name="defaultFee">
            <small class="adm-error">{{ errors.defaultFee }}</small></label>
          <label class="adm-field"><span>Шаг кнопок ±, ₽</span>
            <input v-model.number="s.calc.feeStep" class="adm-input" type="number" min="1">
            <small class="adm-error">{{ errors.feeStep }}</small></label>
          <label class="adm-field"><span>Цена WEXUS по умолчанию, ₽</span>
            <input v-model.number="s.calc.defaultPrice" class="adm-input" type="number" min="1" name="defaultPrice">
            <small class="adm-error">{{ errors.defaultPrice }}</small></label>
          <label class="adm-field"><span>Шаг кнопок ±, ₽</span>
            <input v-model.number="s.calc.priceStep" class="adm-input" type="number" min="1">
            <small class="adm-error">{{ errors.priceStep }}</small></label>
          <label class="adm-field" style="grid-column: span 2"><span>Варианты срока, лет (через запятую)</span>
            <input v-model="termsText" class="adm-input" type="text" name="terms">
            <small class="adm-error">{{ errors.terms }}</small></label>
          <label class="adm-field"><span>Срок по умолчанию, лет</span>
            <input v-model.number="s.calc.defaultTerm" class="adm-input" type="number" min="1" name="defaultTerm">
            <small class="adm-error">{{ errors.defaultTerm }}</small></label>
          <label class="adm-field"><span>Максимальный срок расчёта, лет</span>
            <input v-model.number="s.calc.maxTermYears" class="adm-input" type="number" min="1" max="30">
            <small class="adm-error">{{ errors.maxTermYears }}</small></label>
        </div>
      </div>

      <div class="adm-card">
        <h2>Что можно подключить</h2>
        <p class="mono" style="margin-bottom: var(--s2)">Тип задаёт рисунок на чертеже сайта; порядок строк — порядок кнопок.</p>
        <div class="rows">
          <div v-for="(k, i) in s.storageKinds" :key="i" class="row row--kind">
            <select v-model="k.code" class="adm-input" :aria-label="`Тип накопителя №${i + 1}`">
              <option v-for="c in KIND_CODES" :key="c.code" :value="c.code">{{ c.title }} ({{ c.code }})</option>
            </select>
            <input v-model="k.label" class="adm-input" maxlength="24" aria-label="Подпись на кнопке" placeholder="Флешка">
            <input v-model="k.connection" class="adm-input" maxlength="160" aria-label="Как подключается" placeholder="Как подключается">
            <input v-model="k.note" class="adm-input" maxlength="200" aria-label="Пояснение" placeholder="Чем удобен и что учесть">
            <button class="icon-btn" type="button" :aria-label="`Удалить накопитель ${k.label}`" @click="s.storageKinds.splice(i, 1)">×</button>
          </div>
        </div>
        <small class="adm-error">{{ errors.storageKinds }}</small>
        <button v-if="freeCode()" class="btn-line btn-line--sm" type="button" style="margin-top: var(--s2)" @click="addKind">+ Добавить накопитель</button>
      </div>

      <div class="adm-card">
        <h2>Характеристики</h2>
        <div class="rows">
          <div v-for="(sp, i) in s.specs" :key="i" class="row row--spec">
            <input v-model="sp.label" class="adm-input" maxlength="80" aria-label="Параметр" placeholder="Параметр">
            <input v-model="sp.value" class="adm-input" maxlength="200" aria-label="Значение" placeholder="Значение">
            <label class="check"><input v-model="sp.preliminary" type="checkbox">уточняется</label>
            <button class="icon-btn" type="button" :aria-label="`Удалить ${sp.label}`" @click="s.specs.splice(i, 1)">×</button>
          </div>
        </div>
        <small class="adm-error">{{ errors.specs }}</small>
        <button class="btn-line btn-line--sm" type="button" style="margin-top: var(--s2)" @click="addSpec">+ Добавить строку</button>
      </div>

      <div class="actions" style="margin-top: var(--s3); align-items: center">
        <button class="btn" type="submit" :disabled="busy">{{ busy ? 'Сохраняем…' : 'Сохранить настройки' }}</button>
        <span v-if="saved" class="adm-ok" role="status">Сохранено. Сайт покажет новые значения при следующей загрузке.</span>
        <span v-if="Object.keys(errors).length" class="adm-error" role="alert">Проверь отмеченные поля.</span>
      </div>
    </form>
  </div>
</template>
