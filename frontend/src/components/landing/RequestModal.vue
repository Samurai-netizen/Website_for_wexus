<!-- Окно заявки на тест прототипа (FR-01–FR-03). В прототипе форма только собирала текст письма;
     теперь она отправляет заявку в API и показывает состояния: отправка, успех, повтор,
     ошибки полей (422), лимит запросов (429), нет связи.
     152-ФЗ: галочка согласия не предзаполнена, без неё отправка недоступна, текст согласия
     раскрывается у формы; версия текста согласия сохраняется вместе с заявкой. -->
<script setup lang="ts">
import { computed, nextTick, reactive, ref } from 'vue'
import { storeToRefs } from 'pinia'
import { useConfigStore } from '@/stores/config'
import { ApiError, publicApi } from '@/lib/api'
import { MAX_COMMENT, MAX_EMAIL, MAX_NAME, validateComment, validateEmail, validateName } from '@/lib/validation'

const { config } = storeToRefs(useConfigStore())

const dialog = ref<HTMLDialogElement>()
const card = ref<HTMLElement>()
const nameInput = ref<HTMLInputElement>()
const isOpen = ref(false)
const consentOpen = ref(false)
const sending = ref(false)
const done = ref<null | { title: string; text: string }>(null)
const formError = ref('')
const doneClose = ref<HTMLButtonElement>()
let opener: HTMLElement | null = null

const form = reactive({ name: '', email: '', segment: '', comment: '', consent: false, website: '' })
const errors = reactive<Record<string, string>>({ name: '', email: '', comment: '', segment: '', consent: '' })

const hint = computed(() =>
  form.consent
    ? 'Заявка сохранится на сервере проекта WEXUS и будет использована только для связи по тесту.'
    : 'Кнопка станет активной, когда ты отметишь согласие.',
)

function open(from?: HTMLElement | null) {
  opener = from ?? null
  done.value = null
  formError.value = ''
  dialog.value!.showModal()
  // класс ставим следующим кадром — иначе переход не проигрывается
  requestAnimationFrame(() => (isOpen.value = true))
  setTimeout(() => nameInput.value?.focus({ preventScroll: true }), 260)
}

function close() {
  isOpen.value = false
  setTimeout(() => {
    dialog.value?.close()
    opener?.focus()
  }, 220)
}

function onCancel(e: Event) {
  e.preventDefault()
  close()
}
function onBackdrop(e: MouseEvent) {
  if (e.target === dialog.value) close()
}

// Проверка поля: на blur — всегда, на input — только если поле уже помечено ошибкой
const validators = { name: validateName, email: validateEmail, comment: validateComment } as const
type Checked = keyof typeof validators
function check(field: Checked): boolean {
  errors[field] = validators[field](form[field])
  return !errors[field]
}
function onInput(field: Checked) {
  if (errors[field]) check(field)
}

function utmSource(): string {
  return new URLSearchParams(window.location.search).get('utm_source')?.slice(0, 100) ?? ''
}

async function submit() {
  formError.value = ''
  const ok = [check('name'), check('email'), check('comment')].every(Boolean)
  if (!ok || !form.consent) {
    await nextTick()
    card.value?.querySelector<HTMLElement>('.field.is-bad input, .field.is-bad textarea')?.focus()
    return
  }
  sending.value = true
  try {
    const res = await publicApi.createRequest({
      name: form.name.trim(),
      email: form.email.trim(),
      segment: form.segment,
      comment: form.comment.trim(),
      consent: form.consent,
      consentVersion: config.value.consentVersion,
      utmSource: utmSource(),
      website: form.website,
    })
    done.value =
      res.status === 'duplicate'
        ? { title: 'Заявка уже есть', text: res.message }
        : { title: 'Заявка принята', text: `${res.message} Это место в списке на тест прототипа, а не покупка.` }
    Object.assign(form, { name: '', email: '', segment: '', comment: '', consent: false, website: '' })
    card.value!.scrollTop = 0
    await nextTick()
    doneClose.value?.focus({ preventScroll: true })
  } catch (e) {
    if (e instanceof ApiError && e.status === 422) {
      for (const [k, v] of Object.entries(e.fields)) if (k in errors) errors[k] = v
      formError.value = e.fields.consentVersion ?? 'Проверь поля, отмеченные красным.'
    } else if (e instanceof ApiError && e.status === 429) {
      formError.value = `Слишком много отправок подряд. Попробуй через ${e.retryAfter ?? 60} с.`
    } else if (e instanceof ApiError) {
      formError.value = e.status === 0 ? e.message : 'Сервер не смог принять заявку. Попробуй ещё раз чуть позже.'
    } else {
      formError.value = 'Что-то пошло не так. Попробуй ещё раз.'
    }
  } finally {
    sending.value = false
  }
}

defineExpose({ open })
</script>

<template>
  <dialog
    ref="dialog" class="modal" :class="{ 'is-open': isOpen }" id="requestModal" aria-labelledby="modalTitle"
    @cancel="onCancel" @click="onBackdrop"
  >
    <div ref="card" class="modal__card">
      <span class="modal__wire" aria-hidden="true"></span>
      <button class="modal__close" type="button" aria-label="Закрыть окно заявки" @click="close">
        <svg viewBox="0 0 16 16" aria-hidden="true"><line x1="3" y1="3" x2="13" y2="13" /><line x1="13" y1="3" x2="3" y2="13" /></svg>
      </button>

      <h2 class="modal__title" id="modalTitle">Заявка на тест прототипа</h2>
      <p class="note modal__lede">Это не покупка и не предзаказ. Собираем список тех, кому вышлем устройство на испытание, когда соберём первую партию прототипов.</p>

      <form v-if="!done" class="form" novalidate @submit.prevent="submit">
        <label class="field" :class="{ 'is-bad': errors.name }">
          <span class="field__label">Как к тебе обращаться</span>
          <input
            ref="nameInput" v-model="form.name" type="text" name="name" autocomplete="name" required
            :maxlength="MAX_NAME" placeholder="Имя" :aria-invalid="!!errors.name" @blur="check('name')" @input="onInput('name')"
          >
          <span class="field__error">{{ errors.name || 'Пожалуйста, впиши своё имя.' }}</span>
        </label>

        <label class="field" :class="{ 'is-bad': errors.email }">
          <span class="field__label">Впиши свою почту</span>
          <input
            v-model="form.email" type="email" name="email" autocomplete="email" required :maxlength="MAX_EMAIL"
            placeholder="name@mail.ru" :aria-invalid="!!errors.email" @blur="check('email')" @input="onInput('email')"
          >
          <span class="field__error">{{ errors.email || 'Проверь адрес: нужен формат name@mail.ru.' }}</span>
        </label>

        <label class="field" :class="{ 'is-bad': errors.segment }">
          <span class="field__label">Как планируешь использовать устройство <span class="field__opt">необязательно</span></span>
          <select v-model="form.segment" name="segment">
            <option value="">Не выбрано</option>
            <option v-for="s in config.segments" :key="s.code" :value="s.code">{{ s.title }}</option>
          </select>
          <span class="field__error">{{ errors.segment }}</span>
        </label>

        <label class="field" :class="{ 'is-bad': errors.comment }">
          <span class="field__label">Что хочешь проверить <span class="field__opt">необязательно</span></span>
          <textarea
            v-model="form.comment" name="comment" rows="3" :maxlength="MAX_COMMENT" @blur="check('comment')" @input="onInput('comment')"
            placeholder="Например: автономность на выезде и одновременная работа трёх устройств"
          ></textarea>
          <span class="field__error">{{ errors.comment }}</span>
        </label>

        <!-- Ловушка для ботов: человек это поле не видит и не заполняет -->
        <div class="sr-only" aria-hidden="true">
          <label>Сайт <input v-model="form.website" type="text" name="website" tabindex="-1" autocomplete="off"></label>
        </div>

        <!-- СОГЛАСИЕ. Галочка не предзаполнена: без неё отправка недоступна -->
        <div class="consent" :class="{ 'is-open': consentOpen }">
          <label class="consent__check">
            <input v-model="form.consent" type="checkbox" name="consent" required>
            <span class="consent__box" aria-hidden="true"><svg viewBox="0 0 14 14"><polyline points="2.5,7.5 5.8,10.6 11.5,3.8" /></svg></span>
            <span class="consent__text">Я даю согласие на обработку моих персональных данных на условиях, указанных ниже.</span>
          </label>

          <button
            class="consent__toggle" type="button" :aria-expanded="consentOpen ? 'true' : 'false'" aria-controls="consentText"
            @click="consentOpen = !consentOpen"
          >{{ consentOpen ? 'Свернуть условия' : 'Прочитать условия обработки' }}</button>
          <div class="consent__body" id="consentText">
            <div>
              <p>Оператор — Евцихевич Максим Андреевич, автор проекта WEXUS; e-mail для обращений: Evtsik@yandex.ru.</p>
              <p>Перечень данных: имя, адрес электронной почты, а также сведения, которые ты добровольно напишешь в полях «как планируешь использовать» и «что хочешь проверить».</p>
              <p>Цель: связаться с тобой по заявке на тест прототипа и вести список участников испытаний. Для других целей, включая рассылки и рекламу, данные не используются.</p>
              <p>Действия с данными: сбор, запись, хранение, уточнение, использование, удаление. Автоматизированного принятия решений и передачи третьим лицам не предусмотрено. IP-адрес не сохраняется — только его необратимый хеш для защиты от спама.</p>
              <p>Срок: до достижения цели или до отзыва согласия. Отозвать согласие можно письмом на Evtsik@yandex.ru; после отзыва заявка удаляется.</p>
              <p>Согласие даётся свободно, своей волей и в своём интересе. Отказ от согласия ничего не меняет в доступе к сайту — форма просто не отправится.</p>
              <p>Версия текста согласия: {{ config.consentVersion }}.</p>
            </div>
          </div>
          <p class="consent__links">
            <a class="consent__doc" href="/privacy.html" target="_blank" rel="noopener">Политика обработки персональных данных</a> — отдельный документ с правами и порядком обращений
          </p>
        </div>

        <p v-if="formError" class="note form__error" role="alert">{{ formError }}</p>

        <div class="form__foot">
          <button class="btn" type="submit" :disabled="!form.consent || sending">{{ sending ? 'Отправляем…' : 'Отправить заявку' }}</button>
          <p class="note form__hint">{{ hint }}</p>
        </div>
      </form>

      <!-- состояние после отправки -->
      <div v-else class="form-done" role="status">
        <div class="form-done__node" aria-hidden="true"></div>
        <h3 class="form-done__title">{{ done.title }}</h3>
        <p class="note">{{ done.text }}</p>
        <div class="form-done__actions">
          <button ref="doneClose" class="btn" type="button" @click="close">Закрыть</button>
        </div>
      </div>
    </div>
  </dialog>
</template>

<style scoped>
.form__error {
  color: #ff8a7a;
}
</style>
