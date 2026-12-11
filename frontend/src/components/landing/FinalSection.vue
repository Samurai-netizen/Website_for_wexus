<!-- Экран 7. Статус проекта, финальный призыв, вопросы и подвал.
     Вопросы переписаны под новую концепцию: памяти внутри нет, подключаются накопители
     пользователя. Про шифрование — только то, что схема пока не выбрана. В подвале и
     согласии — только автор проекта. -->
<script setup lang="ts">
import { inject, ref } from 'vue'
import WexusMark from '@/components/WexusMark.vue'
import { OPEN_REQUEST } from '@/lib/request'

const openRequest = inject(OPEN_REQUEST)!

const faq: { q: string; a: string[] }[] = [
  {
    q: 'Какие накопители можно подключить?',
    a: [
      'Флешки, внешние SSD и HDD с USB, а также смартфоны. На корпусе два порта USB Type-C, поэтому можно подключить два накопителя сразу — например, флешку и телефон.',
      'Старые флешки и диски с разъёмом USB-A подключаются через переходник USB-A → USB-C.',
    ],
  },
  {
    q: 'Что будет с файлами, которые уже лежат на флешке?',
    a: ['Ничего: WEXUS не форматирует накопитель и показывает файлы такими, какие они есть. Вынул флешку — она снова обычная флешка и открывается на любом компьютере.'],
  },
  {
    q: 'Как подключить телефон?',
    a: ['Кабелем USB-C в режиме передачи файлов. После этого фото и документы с телефона видят все устройства, подключённые к WEXUS, — удобно, чтобы сразу показать отснятое команде.'],
  },
  {
    q: 'Нужен ли интернет?',
    a: ['Нет. В автономном режиме устройство поднимает собственную сеть Wi-Fi, и файлы открываются напрямую. Интернет нужен, только если ты сам захочешь доступ издалека через домашний роутер.'],
  },
  { q: 'Сколько устройств подключается одновременно?', a: ['Сейчас до 4. Рассматриваем расширение до 8 устройств.'] },
  {
    q: 'Сколько работает от батареи?',
    a: [
      'От 4 до 10 часов. 4 часа — если файлы передаются без перерыва, 10 часов — если передача занимает около 10% времени, а остальное время устройство ждёт подключения.',
      'Внутри Li-Po аккумулятор 3,7 В на 1500 мА·ч. Устройство потребляет 0,5–1 Вт в ожидании и 1–2 Вт при активной работе. Диск HDD расходует больше энергии, чем флешка, — с ним батарея садится быстрее.',
    ],
  },
  {
    q: 'Как защищены данные и что, если накопитель потеряется?',
    a: [
      'Данные лежат только на твоём накопителе и никуда не уходят. Схема шифрования пока выбирается.',
      'Если накопитель потерян или сломан, файлы на нём пропадут: облако делает копию у себя, WEXUS — нет. Для важных данных держи вторую копию, например на втором накопителе.',
    ],
  },
  {
    q: 'Это уже можно купить?',
    a: ['Пока нет. Это проект программы «Стартап как диплом»: прототип собран и работает, продажи не начаты, цена не определена. Заявка — это место в списке на тест прототипа, а не покупка.'],
  },
]

// Раскрыт всегда один ответ; высота анимируется через grid-template-rows
const open = ref<number | null>(null)
const toggle = (i: number) => (open.value = open.value === i ? null : i)
</script>

<template>
  <section class="screen screen--deep screen--final" id="final" data-theme="dark">
    <div class="wrap closing">
      <div>
        <h2 class="h-screen">Часто задаваемые вопросы</h2>

        <div class="status">
          <div><span>Стадия проекта</span><b>рабочий прототип rev 02, идут испытания</b></div>
          <div><span>Как купить</span><b>предзаказы откроем после испытаний</b></div>
          <div><span>Как стать частью проекта</span><b>оставь заявку на тест прототипа</b></div>
        </div>

        <p class="lede" style="color: var(--fg)">Есть флешка, которая пылится в ящике? Проверь WEXUS на ней.</p>
        <div class="hero__actions" style="margin-top: var(--s3)">
          <button class="btn" type="button" data-request @click="openRequest($event.currentTarget as HTMLElement)">Оставить заявку на прототип</button>
        </div>
      </div>

      <div class="faq" id="faq">
        <div v-for="(item, i) in faq" :key="i" class="faq__item" :class="{ 'is-open': open === i }">
          <button
            :id="`faq-q${i + 1}`" class="faq__q" type="button"
            :aria-expanded="open === i ? 'true' : 'false'" :aria-controls="`faq-a${i + 1}`" @click="toggle(i)"
          >
            <span class="faq__node" aria-hidden="true"></span>
            <span class="faq__label">{{ item.q }}</span>
            <svg class="faq__sign" viewBox="0 0 16 16" aria-hidden="true"><line class="h" x1="2.5" y1="8" x2="13.5" y2="8" /><line class="v" x1="8" y1="2.5" x2="8" y2="13.5" /></svg>
          </button>
          <div :id="`faq-a${i + 1}`" class="faq__a" role="region" :aria-labelledby="`faq-q${i + 1}`">
            <div><p v-for="(p, k) in item.a" :key="k">{{ p }}</p></div>
          </div>
        </div>
      </div>
    </div>

    <footer class="wrap site-foot">
      <div class="site-foot__grid">
        <div class="site-foot__brand">
          <div class="site-foot__lockup">
            <WexusMark />
            <span>wexus</span>
          </div>
          <p class="site-foot__claim">Твой узел. Твой накопитель. Твои данные.</p>
          <p class="mono">WX–01 prototype / rev 02</p>
        </div>

        <nav class="site-foot__col" aria-label="Разделы страницы">
          <p class="site-foot__h">Разделы</p>
          <a href="#hero">Обзор</a>
          <a href="#problem">Проблема</a>
          <a href="#modes">Как работает</a>
          <a href="#device">Устройство</a>
          <a href="#compare">Сравнение</a>
          <a href="#economics">Экономика</a>
        </nav>

        <div class="site-foot__col">
          <p class="site-foot__h">Проект</p>
          <p class="note">Стартап как диплом.<br />Автор проекта — Евцихевич М.А.</p>
          <p class="note">Соцсети проекта — [уточнить]</p>
        </div>

        <div class="site-foot__col">
          <p class="site-foot__h">Данные и заявки</p>
          <p class="note"><a class="link-quiet" href="/privacy.html">Политика обработки персональных данных</a></p>
          <p class="note">Оператор ПД — Евцихевич М.А., Evtsik@yandex.ru</p>
          <p class="note">Заявка сохраняется на сервере проекта и используется только для связи по тесту прототипа.</p>
          <button class="link-quiet" type="button" data-request @click="openRequest($event.currentTarget as HTMLElement)">Оставить заявку</button>
        </div>
      </div>

      <div class="site-foot__bottom">
        <p class="note">Учебный проект, 2026. Страница не является офертой: продажи не начаты, цена не определена, названные сроки — планы проекта, а не обязательство.</p>
        <p class="note">Изображения устройства — абстрактные эскизы, а не фотографии серийного изделия. Время работы от батареи — оценка по замерам прототипа; часть характеристик уточняется по мере испытаний.</p>
        <svg class="site-foot__mark" viewBox="0 0 200 60" aria-hidden="true">
          <g stroke="currentColor" stroke-width="1" opacity="0.4" fill="none">
            <line x1="10" y1="30" x2="50" y2="15" /><line x1="50" y1="15" x2="90" y2="35" />
            <line x1="90" y1="35" x2="130" y2="20" /><line x1="130" y1="20" x2="170" y2="40" />
          </g>
          <g fill="#00C2B8"><circle cx="50" cy="15" r="3" /><circle cx="130" cy="20" r="3" /></g>
          <g fill="currentColor" opacity="0.5"><circle cx="10" cy="30" r="2.4" /><circle cx="90" cy="35" r="2.4" /><circle cx="170" cy="40" r="2.4" /></g>
        </svg>
      </div>
    </footer>
  </section>
</template>
