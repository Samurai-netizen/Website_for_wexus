import { defineStore } from 'pinia'
import { ref } from 'vue'
import { publicApi, type PublicConfig } from '@/lib/api'

// Значения по умолчанию совпадают с сидом БД: если API временно недоступен,
// сайт всё равно показывает калькулятор и характеристики, а не пустую страницу.
export const FALLBACK_CONFIG: PublicConfig = {
  calc: { defaultFee: 299, feeStep: 10, defaultPrice: 7990, priceStep: 500, terms: [1, 2, 3, 5, 7, 10], defaultTerm: 5, maxTermYears: 10 },
  storageKinds: [
    { code: 'flash', label: 'Флешка', connection: 'USB-C напрямую, USB-A — через переходник', note: 'Потребляет меньше всего энергии, поэтому с ней устройство дольше работает от батареи.' },
    { code: 'ssd', label: 'SSD', connection: 'Внешний SSD по кабелю USB', note: 'Быстрый и бесшумный: подходит для фото и видео, которые нужно смотреть сразу.' },
    { code: 'hdd', label: 'HDD', connection: 'Внешний 2,5″ диск по кабелю USB', note: 'Самый большой объём за свои деньги. Потребляет больше флешки, поэтому батарея садится быстрее.' },
    { code: 'phone', label: 'Телефон', connection: 'Кабелем USB-C в режиме передачи файлов', note: 'Фото и документы с телефона становятся доступны всем, кто подключён к WEXUS.' },
  ],
  specs: [
    { label: 'Модель, ревизия', value: 'WX–01 prototype / rev 02', preliminary: false },
    { label: 'Плата', value: 'Radxa ZERO 3W, RK3566', preliminary: false },
    { label: 'Беспроводная связь', value: 'Wi-Fi 6: своя сеть или роутер', preliminary: false },
    { label: 'Порты для накопителей', value: '2 × USB Type-C', preliminary: false },
    { label: 'Что подключается', value: 'Флешки, SSD, HDD, смартфоны', preliminary: false },
    { label: 'Аккумулятор', value: 'Li-Po 3,7 В, 1500 мА·ч', preliminary: false },
    { label: 'Потребление при 5 В', value: 'ожидание 0,5–1 Вт, работа 1–2 Вт', preliminary: false },
    { label: 'Подключений сразу', value: 'до 4 устройств', preliminary: true },
    { label: 'Скорость передачи', value: 'зависит от накопителя, уточняется', preliminary: true },
    { label: 'Шифрование', value: 'уточняется', preliminary: true },
  ],
  segments: [
    { code: 'personal', title: 'Безопасное хранение личных данных' },
    { code: 'corporate', title: 'Безопасное хранение корпоративных данных' },
    { code: 'study', title: 'Учёба, тяжёлые файлы' },
    { code: 'media', title: 'Фото и видеосъёмка' },
    { code: 'team', title: 'Общий доступ в небольшой команде' },
    { code: 'travel', title: 'Поездки без стабильной сети' },
    { code: 'other', title: 'Другое' },
  ],
  consentVersion: '2026-11-v2',
}

export const useConfigStore = defineStore('config', () => {
  const config = ref<PublicConfig>(FALLBACK_CONFIG)
  const loaded = ref(false)
  const failed = ref(false)

  async function load() {
    try {
      config.value = await publicApi.config()
      loaded.value = true
    } catch {
      failed.value = true
    }
  }
  return { config, loaded, failed, load }
})
