// Загрузчик приложения для пререндеренной главной страницы (NFR-07).
// Разметка лендинга уже есть в HTML и видна сразу; основной скрипт подключается
// после первой отрисовки, чтобы не конкурировать за канал с HTML и CSS.
;(function () {
  var src = document.currentScript && document.currentScript.getAttribute('data-app')
  if (!src) return
  function start() {
    var s = document.createElement('script')
    s.type = 'module'
    s.crossOrigin = ''
    s.src = src
    document.head.appendChild(s)
  }
  // два кадра: первый — отрисовка статической разметки, во втором подключаем приложение
  requestAnimationFrame(function () { requestAnimationFrame(start) })
})()
