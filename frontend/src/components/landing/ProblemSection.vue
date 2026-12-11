<!-- Экран 2. Статичный экран из прототипа. С новой концепцией к аренде облака добавилась
     вторая половина проблемы: накопители, которые уже куплены и лежат без дела. -->
<template>
<section class="screen screen--paper" id="problem" data-theme="light">
  <div class="wrap">
    <div class="problem">
      <div>
        <h2 class="h-screen">Облако не продаётся. Оно сдаётся в аренду.</h2>
        <p class="lede">Пока платишь — доступ есть. Перестал платить или пропал интернет — доступа нет. А в ящике стола тем временем лежат флешки и старые диски с сотнями свободных гигабайт.</p>

        <ul class="facts">
          <li><i></i><span><b>Подписочная кабала.</b> Плата взимается столько, сколько нужны файлы, — а они нужны годами.</span></li>
          <li><i></i><span><b>Объём хранилища ограничен тарифом.</b> Кончилось место — покупай тариф дороже, и ещё дороже, и ещё...</span></li>
          <li><i></i><span><b>Никакого контроля за данными.</b> Условия хранения и доступа определяет провайдер, а не ты.</span></li>
          <li><i></i><span><b>Нет интернета — нет файлов.</b> В поезде, на съёмке за городом, при замедлении сети доступ пропадает целиком.</span></li>
          <li><i></i><span><b>Свои накопители простаивают.</b> Флешка или диск открываются только на одном устройстве и только по кабелю — поэтому ими почти не пользуются.</span></li>
        </ul>
      </div>

      <div class="problem__scheme">
        <svg viewBox="0 0 480 322" role="img" aria-label="Схема: твои устройства обращаются к чужому дата-центру через интернет; связь может прерваться, а платёж идёт каждый месяц">
          <!-- твои устройства -->
          <g fill="none" stroke="#12162B" stroke-width="1.1" opacity="0.75">
            <rect x="20" y="46" width="92" height="56" rx="5"/>
            <rect x="25" y="51" width="82" height="46" rx="2" opacity="0.5"/>
            <line x1="12" y1="107" x2="120" y2="107" stroke-width="1.1"/>
            <rect x="42" y="132" width="44" height="68" rx="7"/>
            <rect x="47" y="139" width="34" height="54" rx="2" opacity="0.5"/>
            <rect x="26" y="230" width="80" height="58" rx="6"/>
            <rect x="34" y="236" width="66" height="46" rx="2" opacity="0.5"/>
          </g>
          <circle cx="30" cy="259" r="1.6" fill="#12162B" opacity="0.5"/>
          <text x="20" y="34" font-family="IBM Plex Sans, sans-serif" font-size="12.5" fill="#12162B" opacity="0.8">твои устройства</text>

          <!-- сведение в один канал -->
          <g stroke="#12162B" stroke-width="1" opacity="0.45" fill="none">
            <path d="M 112 74 C 145 74, 150 160, 178 160"/>
            <path d="M 86 166 L 178 161"/>
            <path d="M 106 259 C 145 259, 150 162, 178 162"/>
          </g>
          <circle cx="178" cy="161" r="3.4" fill="#12162B" opacity="0.6"/>

          <!-- канал до чужого сервера: пунктир с разрывом -->
          <g stroke="#12162B" stroke-width="1.2" opacity="0.5">
            <line x1="182" y1="161" x2="232" y2="161" stroke-dasharray="4 4"/>
            <line x1="262" y1="161" x2="308" y2="161" stroke-dasharray="4 4"/>
            <line x1="240" y1="150" x2="254" y2="172"/>
            <line x1="254" y1="150" x2="240" y2="172"/>
          </g>
          <text x="196" y="192" font-family="IBM Plex Sans, sans-serif" font-size="12.5" fill="#12162B" opacity="0.8">интернет</text>

          <!-- чужой дата-центр -->
          <g fill="none" stroke="#12162B" stroke-width="1.1" opacity="0.75">
            <rect x="312" y="96" width="146" height="130" rx="10"/>
            <line x1="330" y1="130" x2="440" y2="130"/>
            <line x1="330" y1="161" x2="440" y2="161"/>
            <line x1="330" y1="192" x2="440" y2="192"/>
          </g>
          <g fill="#12162B" opacity="0.35">
            <circle cx="336" cy="115" r="3"/><circle cx="336" cy="146" r="3"/><circle cx="336" cy="177" r="3"/>
          </g>
          <text x="458" y="84" text-anchor="end" font-family="IBM Plex Sans, sans-serif" font-size="12.5" fill="#12162B" opacity="0.8">чужой дата-центр</text>

          <!-- платёж каждый месяц: двенадцать отметок = год аренды -->
          <g fill="#12162B" opacity="0.32">
            <rect x="312" y="262" width="6" height="16" rx="1"/><rect x="325" y="262" width="6" height="16" rx="1"/>
            <rect x="338" y="262" width="6" height="16" rx="1"/><rect x="351" y="262" width="6" height="16" rx="1"/>
            <rect x="364" y="262" width="6" height="16" rx="1"/><rect x="377" y="262" width="6" height="16" rx="1"/>
            <rect x="390" y="262" width="6" height="16" rx="1"/><rect x="403" y="262" width="6" height="16" rx="1"/>
            <rect x="416" y="262" width="6" height="16" rx="1"/><rect x="429" y="262" width="6" height="16" rx="1"/>
            <rect x="442" y="262" width="6" height="16" rx="1"/><rect x="455" y="262" width="6" height="16" rx="1"/>
          </g>
          <text x="458" y="296" text-anchor="end" font-family="IBM Plex Sans, sans-serif" font-size="12.5" fill="#12162B" opacity="0.8">платежи каждый месяц</text>
        </svg>
      </div>
    </div>

    <!-- чья это проблема: сегменты строками, как в брендборде -->
    <div class="segments">
      <div><b>Малые команды</b>Доступ нужен нескольким людям сразу — общий диск дешевле тарифа на всех.</div>
      <div><b>Фотографы и видеографы</b>Отснятое нужно посмотреть прямо на площадке, где сети обычно нет.</div>
      <div><b>Путешественники</b>Сеть чужая, нестабильная и небезопасная — данные не должны быть скомпрометированы.</div>
      <div><b>Студенты</b>Проекты весят сотни гигабайт, а старые флешки и диск от ноутбука уже есть — подписка не нужна.</div>
    </div>
  </div>
</section>
</template>
