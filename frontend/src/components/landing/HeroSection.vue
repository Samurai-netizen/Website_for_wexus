<!-- Экран 1. Новая концепция (ноябрь 2026): внутри WEXUS нет своей памяти — устройство
     раздаёт по Wi-Fi накопитель, который вставил сам пользователь. На эскизе в нижний порт
     вставлена флешка, верхний порт свободен. Анимация сигнала перенесена из прототипа. -->
<script setup lang="ts">
import { inject } from 'vue'
import { OPEN_REQUEST } from '@/lib/request'
const openRequest = inject(OPEN_REQUEST)!
</script>

<template>
<section class="screen screen--deep" id="hero" data-theme="dark">
  <!-- знак прижат к верхней кромке экрана: верхнего меню нет, и эта полоса
       иначе оставалась бы пустой -->
  <div class="hero__top"><div class="wrap">
      <div class="hero__mark">
        <!-- viewBox обрезан по краям самого знака: иначе он визуально «висит»
             выше строчной надписи при выравнивании по центру -->
        <svg viewBox="14.8 10.8 70.4 60.4" role="img" aria-label="Знак WEXUS: узел с тремя подключёнными устройствами">
          <circle cx="50" cy="50" r="9" fill="#00C2B8"/>
          <circle cx="50" cy="14" r="3.2" fill="#EAE8DF"/>
          <circle cx="82" cy="68" r="3.2" fill="#EAE8DF"/>
          <circle cx="18" cy="68" r="3.2" fill="#EAE8DF"/>
          <line x1="50" y1="50" x2="50" y2="18" stroke="#EAE8DF" stroke-width="2.4"/>
          <line x1="50" y1="50" x2="79" y2="66" stroke="#EAE8DF" stroke-width="2.4"/>
          <line x1="50" y1="50" x2="21" y2="66" stroke="#EAE8DF" stroke-width="2.4"/>
        </svg>
        <span class="hero__wordmark">wexus</span>
      </div>
  </div></div>

  <div class="hero__bottom"><div class="wrap">
    <div class="hero__next"><i></i> Дальше: почему облако — это аренда</div>
  </div></div>

  <div class="wrap hero">
    <div>


      <h1 class="h-display">Твоя старая флешка —<br>теперь личное облако.</h1>

      <p class="lede hero__lede">Вставь в WEXUS флешку, внешний SSD или HDD, а то и телефон — и файлы на них откроются по Wi-Fi с ноутбука, телефона и планшета. Без подписки, без интернета, на твоём собственном накопителе.</p>

      <div class="hero__actions">
        <button class="btn" type="button" data-request @click="openRequest($event.currentTarget as HTMLElement)">Оставить заявку на прототип</button>
        <a class="link-quiet" href="#device">Что можно подключить</a>
      </div>
      <p class="note" style="margin-top:var(--s3)">Прототип уже работает — оставь заявку, чтобы попасть в число первых тестировщиков.</p>

    </div>

    <div class="hero__device">
      <div class="hero__glow" aria-hidden="true"></div>
      <svg viewBox="88 6 214 142" role="img" aria-label="WEXUS, вид сверху: индикатор соединения, шкала заряда, зона Wi-Fi и два порта USB Type-C, в один из них вставлена флешка">
        <defs>
          <!-- корпус поднят вместе с фоном: на тёмных тонах силуэт растворялся бы в поле -->
          <linearGradient id="heroTop" x1="6%" y1="0%" x2="94%" y2="100%">
            <stop offset="0%" stop-color="#454D79"/>
            <stop offset="38%" stop-color="#2B3257"/>
            <stop offset="100%" stop-color="#1F2646"/>
          </linearGradient>
          <filter id="heroGrain" x="0%" y="0%" width="100%" height="100%">
            <feTurbulence type="fractalNoise" baseFrequency="0.9" numOctaves="2" stitchTiles="stitch"/>
            <feColorMatrix type="saturate" values="0"/>
          </filter>
          <linearGradient id="heroBevel" x1="0%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" stop-color="#a2aad4" stop-opacity="0.5"/>
            <stop offset="100%" stop-color="#a2aad4" stop-opacity="0"/>
          </linearGradient>
          <radialGradient id="heroLed" cx="50%" cy="50%" r="50%">
            <stop offset="0%" stop-color="#00C2B8" stop-opacity="0.85"/>
            <stop offset="100%" stop-color="#00C2B8" stop-opacity="0"/>
          </radialGradient>
          <!-- корпус флешки: светлее устройства, чтобы читался как отдельный предмет -->
          <linearGradient id="heroStick" x1="0%" y1="0%" x2="0%" y2="100%">
            <stop offset="0%" stop-color="#8b93bf"/>
            <stop offset="100%" stop-color="#5a628e"/>
          </linearGradient>
        </defs>

        <!-- флешка в нижнем порту: рисуется до корпуса, чтобы штекер уходил под кромку -->
        <g class="hero-stick">
          <rect x="226" y="87" width="16" height="10" rx="2" fill="#b3bbdd"/>
          <rect x="240" y="80" width="54" height="24" rx="7" fill="url(#heroStick)"/>
          <rect x="240.4" y="80.4" width="53.2" height="23.2" rx="6.6" fill="none" stroke="#c3cae8" stroke-width="0.6" opacity="0.5"/>
          <circle cx="285" cy="92" r="3.2" fill="#161A31" opacity="0.7"/>
          <text x="248" y="95" font-family="IBM Plex Mono, monospace" font-size="7" fill="#161A31" opacity="0.6">64GB</text>
        </g>

        <!-- корпус -->
        <rect x="100" y="34" width="132" height="84" rx="12" fill="url(#heroTop)"/>
        <rect x="100" y="34" width="132" height="84" rx="12" filter="url(#heroGrain)" opacity="0.03" pointer-events="none"/>
        <rect x="100" y="34" width="132" height="13" rx="12" fill="url(#heroBevel)"/>
        <rect x="100.4" y="34.4" width="131.2" height="83.2" rx="11.6" fill="none" stroke="#737bab" stroke-width="0.7" opacity="0.6"/>
        <rect x="106" y="40" width="120" height="72" rx="7" fill="none" stroke="#949cca" stroke-width="0.4" opacity="0.16"/>

        <!-- фактура матовой поверхности -->
        <g stroke="#ffffff" stroke-width="0.35" opacity="0.05">
          <line x1="112" y1="72" x2="220" y2="72"/><line x1="112" y1="80" x2="220" y2="80"/>
          <line x1="112" y1="88" x2="220" y2="88"/>
        </g>

        <!-- два порта USB Type-C на торце: верхний свободен -->
        <rect x="228.5" y="57" width="5" height="11" rx="2.2" fill="#0b0e1a" stroke="#737bab" stroke-width="0.5"/>

        <!-- радиопрозрачная зона антенны -->
        <rect x="168" y="42" width="54" height="20" rx="5" fill="#2f3660" opacity="0.5"/>
        <rect x="168" y="42" width="54" height="20" rx="5" fill="none" stroke="#00C2B8" stroke-width="0.7" stroke-dasharray="2.2 2.2" opacity="0.85"/>
        <!-- значок радиомодуля: вспыхивает волной наружу в такт с дугами за корпусом -->
        <g class="hero-wifi" stroke="#00C2B8" fill="none" stroke-width="0.8" stroke-linecap="round">
          <circle class="wf1" cx="195" cy="57" r="1.2" fill="#00C2B8" stroke="none"/>
          <path class="wf2" d="M 191 55 A 3.9 3.9 0 0 1 199 55"/>
          <path class="wf3" d="M 187 53 A 8 8 0 0 1 203 53"/>
        </g>

        <!-- сигнал, уходящий за пределы корпуса: устройство раздаёт сеть -->
        <g class="sig" fill="none" stroke="#00C2B8" stroke-linecap="round">
          <path d="M 243.3 23.7 A 16 16 0 0 1 243.3 48.3" stroke-width="1.1" opacity="0.8"/>
          <path d="M 251.0 14.6 A 28 28 0 0 1 251.0 57.4" stroke-width="1" opacity="0.5"/>
          <path d="M 258.7 5.4 A 40 40 0 0 1 258.7 66.6" stroke-width="0.9" opacity="0.3"/>
        </g>

        <!-- индикатор соединения -->
        <circle class="led-halo" cx="117" cy="52" r="7.5" fill="url(#heroLed)"/>
        <circle class="led-core" cx="117" cy="52" r="2.7" fill="#00C2B8"/>

        <!-- шкала заряда, 4 сегмента -->
        <g>
          <rect x="129" y="50" width="6.4" height="4.2" rx="1.8" fill="#00C2B8" opacity="0.9"/>
          <rect x="138.5" y="50" width="6.4" height="4.2" rx="1.8" fill="#00C2B8" opacity="0.9"/>
          <rect x="148" y="50" width="6.4" height="4.2" rx="1.8" fill="#00C2B8" opacity="0.5"/>
          <rect x="157.5" y="50" width="6.4" height="4.2" rx="1.8" fill="#949cca" opacity="0.25"/>
        </g>

        <!-- гравировка знака -->
        <g opacity="0.6">
          <g transform="translate(111,95) scale(0.105)">
            <circle cx="50" cy="50" r="9" fill="#b3bbdd"/>
            <circle cx="50" cy="14" r="3.2" fill="#b3bbdd"/>
            <circle cx="82" cy="68" r="3.2" fill="#b3bbdd"/>
            <circle cx="18" cy="68" r="3.2" fill="#b3bbdd"/>
            <line x1="50" y1="50" x2="50" y2="18" stroke="#b3bbdd" stroke-width="2.4"/>
            <line x1="50" y1="50" x2="79" y2="66" stroke="#b3bbdd" stroke-width="2.4"/>
            <line x1="50" y1="50" x2="21" y2="66" stroke="#b3bbdd" stroke-width="2.4"/>
          </g>
          <text x="125" y="102" font-family="Space Grotesk, sans-serif" font-weight="600" font-size="11.5" fill="#b3bbdd">wexus</text>
        </g>
      </svg>
      <p class="mono">WX–01 prototype / rev 02 / 2 × USB Type-C / Wi-Fi 6</p>
      <p class="mono hero__status">Рабочий прототип: память не встроена — подключается твоя.</p>
    </div>
  </div>
</section>
</template>
