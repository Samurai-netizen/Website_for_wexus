<!-- Экран 4. Чертёж устройства, выбор накопителя, оценка автономности и характеристики.
     Новая концепция: своей памяти в WEXUS нет — в один из двух портов USB Type-C вставляется
     накопитель пользователя. Список накопителей и таблица характеристик приходят из API (FR-05),
     время работы от батареи считает lib/battery.ts по двум замерам на прототипе. -->
<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { storeToRefs } from 'pinia'
import { useConfigStore } from '@/stores/config'
import { placeMarker } from '@/lib/request'
import { MAX_SHARE, MIN_SHARE, batteryHours, formatHours } from '@/lib/battery'

const { config } = storeToRefs(useConfigStore())
const kinds = computed(() => config.value.storageKinds)
const specs = computed(() => config.value.specs)

const selected = ref(0)
const kind = computed(() => kinds.value[selected.value] ?? kinds.value[0])

const kindsMarker = ref<HTMLElement>()
const kindButtons: HTMLButtonElement[] = []
const blueprintEl = ref<SVGSVGElement>()
const drawn = ref(false)
let io: IntersectionObserver | null = null

const moveMarker = () => placeMarker(kindsMarker.value, kindButtons[selected.value])

// На узком экране выноски прячутся в легенду, и чертёж кадрируется по корпусу с накопителем:
// иначе половину ширины занимает пустое место под подписями и рисунок становится мелким
// При пререндере на этапе сборки (SSR) окна нет — рисуется широкий вариант
const narrowMq = typeof window !== 'undefined' ? window.matchMedia('(max-width:900px)') : null
const narrow = ref(narrowMq?.matches ?? false)
const onNarrow = (e: MediaQueryListEvent) => (narrow.value = e.matches)
const viewBox = computed(() => (narrow.value ? '286 44 596 286' : '40 0 900 340'))

function select(i: number) {
  selected.value = i
  nextTick(moveMarker)
}

// Список пришёл с сервера (или администратор его сократил) — не выходим за границы
watch(kinds, () => {
  if (selected.value >= kinds.value.length) selected.value = 0
  nextTick(moveMarker)
})

// Автономность: доля времени, когда файлы реально передаются, в процентах
const sharePct = ref(30)
const hours = computed(() => batteryHours(sharePct.value / 100))
const hoursText = computed(() => formatHours(hours.value))
const minPct = MIN_SHARE * 100
const maxPct = MAX_SHARE * 100
// шкала полосы — от нуля до максимума модели, чтобы разница 4 ч и 10 ч читалась глазом
const barWidth = computed(() => (hours.value / batteryHours(MIN_SHARE)) * 100)

onMounted(() => {
  moveMarker()
  window.addEventListener('resize', moveMarker)
  narrowMq?.addEventListener('change', onNarrow)
  document.fonts?.ready.then(moveMarker)
  // Чертёж собирается при первом появлении: корпус, выноски, подписи
  io = new IntersectionObserver(
    (entries) => {
      if (entries[0].isIntersecting) {
        drawn.value = true
        io?.disconnect()
      }
    },
    { threshold: 0.3 },
  )
  io.observe(blueprintEl.value!)
})
onBeforeUnmount(() => {
  window.removeEventListener('resize', moveMarker)
  narrowMq?.removeEventListener('change', onNarrow)
  io?.disconnect()
})
</script>

<template>
<section class="screen screen--quartz" id="device" data-theme="light">
  <div class="wrap device">
    <!-- шапка разворота: заголовок и пояснение разнесены по ширине -->
    <div class="device__head">
      <h2 class="h-screen">Своей памяти у WEXUS нет. Есть твоя.</h2>
      <p class="lede">Внутри — плата Radxa ZERO 3W, Wi-Fi 6 и аккумулятор на 1500 мА·ч. На торце — два порта USB Type-C: вставь флешку, внешний диск или телефон, и устройство сделает из них сетевое хранилище.</p>
    </div>

    <div class="device__drawing">
      <svg
        ref="blueprintEl" class="blueprint" :class="{ 'is-in': drawn }" :viewBox="viewBox" role="img"
        :aria-label="`Чертёж WEXUS: индикатор соединения, шкала заряда, зона Wi-Fi, гравировка, два порта USB Type-C и кнопка питания. В порт подключено: ${kind?.label ?? ''}`"
      >
        <defs>
          <linearGradient id="bpTop" x1="8%" y1="0%" x2="92%" y2="100%">
            <stop offset="0%" stop-color="#404973"/>
            <stop offset="42%" stop-color="#252c4c"/>
            <stop offset="100%" stop-color="#12172e"/>
          </linearGradient>
          <linearGradient id="bpSide" x1="0%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" stop-color="#5a628e"/>
            <stop offset="18%" stop-color="#2b3257"/>
            <stop offset="72%" stop-color="#161b34"/>
            <stop offset="100%" stop-color="#3a4166"/>
          </linearGradient>
          <linearGradient id="bpBevel" x1="0%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" stop-color="#aab2da" stop-opacity="0.55"/>
            <stop offset="100%" stop-color="#aab2da" stop-opacity="0"/>
          </linearGradient>
          <radialGradient id="bpLed" cx="50%" cy="50%" r="50%">
            <stop offset="0%" stop-color="#00C2B8" stop-opacity="0.85"/>
            <stop offset="100%" stop-color="#00C2B8" stop-opacity="0"/>
          </radialGradient>
          <!-- чужие предметы светлее корпуса: так видно, где кончается WEXUS -->
          <linearGradient id="bpDrive" x1="0%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" stop-color="#9aa2ce"/>
            <stop offset="100%" stop-color="#6a729e"/>
          </linearGradient>
        </defs>

        <!-- ПОДКЛЮЧЁННЫЙ НАКОПИТЕЛЬ: меняется переключателем под чертежом -->
        <Transition name="bp-swap" mode="out-in">
          <g :key="kind?.code" class="bp-drive">
            <template v-if="kind?.code === 'flash'">
              <rect x="580" y="107" width="26" height="14" rx="2.5" fill="#b7bfe0"/>
              <rect x="602" y="92" width="130" height="44" rx="11" fill="url(#bpDrive)"/>
              <rect x="602.5" y="92.5" width="129" height="43" rx="10.5" fill="none" stroke="#d3d8ee" stroke-width="0.8" opacity="0.6"/>
              <circle cx="716" cy="114" r="5.5" fill="#EAE8DF"/>
              <text x="620" y="119" font-family="IBM Plex Mono, monospace" font-size="13" fill="#12162B" opacity="0.6">64 GB</text>
            </template>
            <template v-else>
              <!-- штекер и кабель: SSD, HDD и телефон подключаются проводом -->
              <rect x="580" y="106" width="30" height="16" rx="3" fill="#2b3257"/>
              <path
                d="M 610 114 C 640 114, 644 142, 676 142"
                fill="none" stroke="#2b3257" stroke-width="4" stroke-linecap="round"
              />
              <g v-if="kind?.code === 'ssd'">
                <rect x="676" y="96" width="172" height="92" rx="12" fill="url(#bpDrive)"/>
                <rect x="676.5" y="96.5" width="171" height="91" rx="11.5" fill="none" stroke="#d3d8ee" stroke-width="0.8" opacity="0.6"/>
                <text x="762" y="148" text-anchor="middle" font-family="Space Grotesk, sans-serif" font-weight="600" font-size="20" fill="#12162B" opacity="0.55">SSD</text>
              </g>
              <g v-else-if="kind?.code === 'hdd'">
                <rect x="676" y="64" width="196" height="156" rx="10" fill="url(#bpDrive)"/>
                <rect x="676.5" y="64.5" width="195" height="155" rx="9.5" fill="none" stroke="#d3d8ee" stroke-width="0.8" opacity="0.6"/>
                <circle cx="774" cy="142" r="54" fill="none" stroke="#12162B" stroke-width="1" opacity="0.3"/>
                <circle cx="774" cy="142" r="8" fill="#12162B" opacity="0.35"/>
                <text x="690" y="86" font-family="IBM Plex Mono, monospace" font-size="12" fill="#12162B" opacity="0.6">HDD 2,5″</text>
              </g>
              <g v-else>
                <!-- телефон лежит горизонтально, разъёмом к WEXUS: кабель идёт так же, как у дисков -->
                <rect x="676" y="98" width="176" height="88" rx="16" fill="url(#bpDrive)"/>
                <rect x="690" y="105" width="148" height="74" rx="5" fill="#12162B" opacity="0.75"/>
                <!-- на экране — сетка снимков: файлы телефона видны в сети WEXUS -->
                <g fill="#9aa2ce" opacity="0.5">
                  <rect x="698" y="113" width="24" height="26" rx="2"/><rect x="726" y="113" width="24" height="26" rx="2"/><rect x="754" y="113" width="24" height="26" rx="2"/><rect x="782" y="113" width="24" height="26" rx="2"/><rect x="810" y="113" width="20" height="26" rx="2"/>
                  <rect x="698" y="143" width="24" height="26" rx="2"/><rect x="726" y="143" width="24" height="26" rx="2"/><rect x="754" y="143" width="24" height="26" rx="2"/>
                </g>
              </g>
            </template>
          </g>
        </Transition>

        <!-- ВИД СВЕРХУ -->
        <ellipse cx="440" cy="244" rx="140" ry="7" fill="#12162B" opacity="0.07"/>
        <g class="bp-body">
          <rect x="300" y="56" width="280" height="176" rx="22" fill="url(#bpTop)"/>
          <rect x="300" y="56" width="280" height="28" rx="22" fill="url(#bpBevel)"/>
          <rect x="300.5" y="56.5" width="279" height="175" rx="21.5" fill="none" stroke="#7d85b5" stroke-width="0.9" opacity="0.55"/>
          <rect x="312" y="68" width="256" height="152" rx="14" fill="none" stroke="#9aa2ce" stroke-width="0.5" opacity="0.15"/>
          <g stroke="#ffffff" stroke-width="0.5" opacity="0.04">
            <line x1="320" y1="140" x2="560" y2="140"/><line x1="320" y1="160" x2="560" y2="160"/>
            <line x1="320" y1="180" x2="560" y2="180"/>
          </g>
          <!-- два порта USB Type-C на торце -->
          <rect x="574" y="104" width="10" height="20" rx="4" fill="#05060c" stroke="#7d85b5" stroke-width="0.6"/>
          <rect x="574" y="152" width="10" height="20" rx="4" fill="#05060c" stroke="#7d85b5" stroke-width="0.6"/>
        </g>

        <!-- радиопрозрачная зона антенны -->
        <g class="bp-ant">
          <rect x="452" y="72" width="104" height="44" rx="12" fill="#2f3660" opacity="0.45"/>
          <rect x="452" y="72" width="104" height="44" rx="12" fill="none" stroke="#00C2B8" stroke-width="0.9" stroke-dasharray="3.5 3.5" opacity="0.85"/>
          <g stroke="#00C2B8" fill="none" stroke-width="1.3" opacity="0.65" stroke-linecap="round">
            <path d="M 490 102 A 14 14 0 0 1 518 102"/>
            <path d="M 497 107 A 7 7 0 0 1 511 107"/>
          </g>
          <circle cx="504" cy="111" r="2" fill="#00C2B8" opacity="0.8"/>
        </g>

        <!-- индикатор соединения и шкала заряда -->
        <circle class="bp-glow" cx="336" cy="90" r="17" fill="url(#bpLed)"/>
        <circle class="bp-led" cx="336" cy="90" r="5.5" fill="#00C2B8"/>
        <g class="bp-batt">
          <rect x="360" y="85.5" width="15" height="9" rx="4" fill="#00C2B8" opacity="0.92"/>
          <rect x="382" y="85.5" width="15" height="9" rx="4" fill="#00C2B8" opacity="0.92"/>
          <rect x="404" y="85.5" width="15" height="9" rx="4" fill="#00C2B8" opacity="0.5"/>
          <rect x="426" y="85.5" width="15" height="9" rx="4" fill="#9aa2ce" opacity="0.26"/>
        </g>

        <!-- гравировка знака -->
        <g class="bp-engrave" opacity="0.62">
          <g transform="translate(318,176) scale(0.24)">
            <circle cx="50" cy="50" r="9" fill="#b7bfe0"/>
            <circle cx="50" cy="14" r="3.2" fill="#b7bfe0"/>
            <circle cx="82" cy="68" r="3.2" fill="#b7bfe0"/>
            <circle cx="18" cy="68" r="3.2" fill="#b7bfe0"/>
            <line x1="50" y1="50" x2="50" y2="18" stroke="#b7bfe0" stroke-width="2.4"/>
            <line x1="50" y1="50" x2="79" y2="66" stroke="#b7bfe0" stroke-width="2.4"/>
            <line x1="50" y1="50" x2="21" y2="66" stroke="#b7bfe0" stroke-width="2.4"/>
          </g>
          <text x="348" y="197" font-family="Space Grotesk, sans-serif" font-weight="600" font-size="22" fill="#b7bfe0">wexus</text>
        </g>

        <!-- ВИД СБОКУ -->
        <g class="bp-side">
          <rect x="300" y="290" width="280" height="28" rx="14" fill="url(#bpSide)"/>
          <rect x="300.5" y="290.5" width="279" height="27" rx="13.5" fill="none" stroke="#7d85b5" stroke-width="0.8" opacity="0.5"/>
          <line x1="314" y1="295.5" x2="566" y2="295.5" stroke="#aab2da" stroke-width="0.6" opacity="0.3"/>
          <rect x="318" y="299.5" width="24" height="9" rx="4.5" fill="#0d1124" opacity="0.92"/>
        </g>

        <!-- ВЫНОСКИ: слева четыре, сверху зона Wi-Fi, справа порты -->
        <g class="bp-leaders" stroke="#12162B" stroke-width="0.8" fill="none" opacity="0.5">
          <path d="M 286 90 H 336"/>
          <path d="M 286 146 H 372 L 411 94"/>
          <path d="M 286 188 H 330"/>
          <path d="M 286 304 H 330"/>
          <path d="M 504 72 V 36"/>
          <path d="M 584 162 H 604 L 624 262 H 640"/>
        </g>
        <g class="bp-dots" fill="#12162B">
          <circle cx="336" cy="90" r="2.6" opacity="0.55"/>
          <circle cx="411" cy="94" r="2.6" opacity="0.55"/>
          <circle cx="330" cy="188" r="2.6" opacity="0.55"/>
          <circle cx="330" cy="304" r="2.6" opacity="0.55"/>
          <circle cx="504" cy="72" r="2.6" opacity="0.55"/>
          <circle cx="584" cy="162" r="2.6" opacity="0.55"/>
        </g>
        <g class="bp-callouts" font-family="IBM Plex Sans, sans-serif" font-size="15" fill="#12162B">
          <text x="274" y="94" text-anchor="end">Индикатор соединения</text>
          <text x="274" y="150" text-anchor="end">Шкала заряда, 4 сегмента</text>
          <text x="274" y="192" text-anchor="end">Гравировка знака</text>
          <text x="274" y="308" text-anchor="end">Кнопка питания на торце</text>
          <text x="504" y="26" text-anchor="middle">Радиопрозрачная зона Wi-Fi</text>
          <text x="650" y="266">Два порта USB Type-C</text>
        </g>
        <text class="bp-kind" x="650" y="288" font-family="IBM Plex Mono, monospace" font-size="13" fill="#12162B" opacity="0.6">в порту: {{ kind?.label }}</text>
      </svg>

      <!-- на узком экране подписи внутри чертежа не читаются: там их место занимает этот список -->
      <div class="legend">
        <div><i></i>Индикатор соединения</div>
        <div><i></i>Шкала заряда, 4 сегмента</div>
        <div><i></i>Радиопрозрачная зона Wi-Fi</div>
        <div><i></i>Гравировка знака</div>
        <div><i></i>Два порта USB Type-C</div>
        <div><i></i>Кнопка питания на торце</div>
      </div>
    </div>

    <div class="device__data">
      <!-- что подключить: переключатель меняет накопитель на чертеже -->
      <div class="kind">
        <p class="kit__label" id="kindsLabel">Что подключить</p>
        <div
          class="caps" role="group" aria-labelledby="kindsLabel"
          :style="{ gridTemplateColumns: `repeat(${kinds.length},minmax(0,1fr))` }"
        >
          <span ref="kindsMarker" class="caps__marker" aria-hidden="true"></span>
          <button
            v-for="(k, i) in kinds"
            :key="k.code"
            :ref="(el) => (kindButtons[i] = el as HTMLButtonElement)"
            type="button"
            :data-kind="k.code"
            :aria-pressed="i === selected ? 'true' : 'false'"
            @click="select(i)"
          >{{ k.label }}</button>
        </div>
        <div class="kind__text" aria-live="polite">
          <p v-if="kind?.connection" class="kind__conn"><span>Подключение</span>{{ kind.connection }}</p>
          <p v-if="kind?.note" class="note">{{ kind.note }}</p>
        </div>
      </div>

      <!-- сколько проработает: одна ручка, одна цифра -->
      <div class="batt">
        <label class="kit__label" for="battShare">Сколько проработает от батареи</label>
        <p class="batt__value"><b data-test="battery-hours">{{ hoursText }}</b><span>при {{ sharePct }}% времени активной работы</span></p>
        <i class="batt__bar" aria-hidden="true"><span :style="{ width: barWidth + '%' }"></span></i>
        <input
          id="battShare" v-model.number="sharePct" class="batt__range" type="range"
          :min="minPct" :max="maxPct" step="5"
          :aria-valuetext="`${sharePct}% активной работы: около ${hoursText}`"
          aria-describedby="battHint"
        >
        <div class="batt__scale" aria-hidden="true"><span>реже передаёт файлы</span><span>передаёт без пауз</span></div>
        <p class="note" id="battHint">Активная работа — когда файлы передаются. Замеры прототипа: 4 ч без пауз, 10 ч при 10% активной работы. С HDD — меньше, чем с флешкой.</p>
      </div>

      <table class="spec">
        <caption class="sr-only">Технические характеристики прототипа</caption>
        <tbody>
          <tr v-for="s in specs" :key="s.label">
            <th scope="row">{{ s.label }}</th><td :data-tbd="s.preliminary ? '' : undefined">{{ s.value }}</td>
          </tr>
        </tbody>
      </table>
    </div>

</div>
</section>
</template>
