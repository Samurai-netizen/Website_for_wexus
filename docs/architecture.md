# Архитектура веб-платформы WEXUS

Материал для главы 2 расчётно-пояснительной записки. Все схемы соответствуют коду в репозитории;
диаграммы записаны в Mermaid и открываются в GitHub, VS Code или на mermaid.live
(оттуда их можно экспортировать в PNG/SVG для записки).

## 1. Компоненты

```mermaid
flowchart LR
  subgraph Клиент
    G[Браузер гостя<br/>публичный сайт]
    A[Браузер администратора<br/>/admin]
  end
  subgraph "Docker Compose"
    N["Nginx<br/>статика SPA (Vue 3)<br/>+ прокси /api"]
    API["Go API<br/>net/http, pgx"]
    DB[("PostgreSQL 16")]
  end
  TG["Telegram Bot API<br/>(необязательно)"]
  G -- HTTPS --> N
  A -- HTTPS --> N
  N -- "/api/*" --> API
  API -- SQL --> DB
  API -. "уведомление о заявке" .-> TG
```

| Компонент | Технологии | Ответственность |
|---|---|---|
| Публичный сайт | Vue 3, TypeScript, Vite, Pinia | 7 экранов лендинга, калькулятор окупаемости, форма заявки |
| Админ-панель | тот же SPA, маршрут `/admin` | вход, список и карточка заявки, статистика, настройки сайта |
| Nginx | nginx 1.27 | раздача статики, SPA-fallback, прокси `/api`, заголовки безопасности и CSP |
| API | Go 1.24, стандартный `net/http`, `pgx/v5`, `goose`, `bcrypt` | валидация, бизнес-правила, сессии, лимиты, CSV, статистика |
| БД | PostgreSQL 16 | хранение заявок, журналов, справочников и настроек |

### Слои бэкенда

```mermaid
flowchart TB
  H["internal/httpapi<br/>маршруты, middleware, JSON"] --> S["internal/service<br/>создание заявки, вход"]
  H --> ST
  S --> ST["internal/storage<br/>SQL-запросы, транзакции"]
  S --> N["internal/notify<br/>Telegram / лог"]
  H --> RL["internal/ratelimit"]
  S --> D["internal/domain<br/>модели, статусы, валидация"]
  H --> D
  ST --> D
  ST --> M["migrations<br/>SQL, встроены в бинарник"]
```

Порядок middleware для каждого запроса: журнал (ID запроса, код, время) → перехват паники → заголовки безопасности → маршрутизатор → для отдельных маршрутов лимит частоты и проверка сессии/CSRF.

## 2. Модель данных

```mermaid
erDiagram
  admin_user ||--o{ session : "входит"
  admin_user ||--o{ request_status_log : "меняет статус"
  admin_user ||--o{ audit_log : "действует"
  admin_user |o--o{ calc_settings : "последним изменил"
  segment |o--o{ request : "сценарий"
  request ||--o{ request_status_log : "история"

  admin_user {
    bigint id PK
    varchar email "UNIQUE (lower)"
    text password_hash "bcrypt"
    timestamptz created_at
  }
  session {
    bigint id PK
    bigint user_id FK
    bytea token_hash "SHA-256, UNIQUE"
    text csrf_token
    timestamptz expires_at
  }
  segment {
    smallint id PK
    varchar code "UNIQUE"
    varchar title
    smallint sort
  }
  request {
    bigint id PK
    varchar name "1..80"
    varchar email "до 120"
    smallint segment_id FK "NULL"
    varchar comment "до 1000"
    timestamptz consent_at
    varchar consent_text_version
    request_status status "ENUM"
    varchar admin_note
    char ip_hash "SHA-256(соль+IP)"
    varchar user_agent
    varchar utm_source
    timestamptz created_at
    timestamptz updated_at
  }
  request_status_log {
    bigint id PK
    bigint request_id FK "ON DELETE CASCADE"
    request_status from_status "NULL для первой записи"
    request_status to_status
    varchar note
    bigint changed_by FK "NULL — сайт"
    timestamptz changed_at
  }
  audit_log {
    bigint id PK
    bigint admin_id FK
    varchar action
    varchar entity
    bigint entity_id
    jsonb details "без ПД"
  }
  storage_kind {
    smallint id PK
    varchar code "UNIQUE: flash, ssd, hdd, phone"
    varchar label
    varchar connection
    varchar note
  }
  device_spec {
    smallint id PK
    varchar label
    varchar value
    bool preliminary
  }
  calc_settings {
    smallint id PK "всегда 1"
    int default_fee
    int fee_step
    int default_price
    int price_step
    smallint_array terms
    smallint default_term
    smallint max_term_years
    bigint updated_by FK
  }
```

Ограничения целостности, которые стоит упомянуть в записке:

- статус — тип `ENUM request_status`, другого значения записать нельзя даже в обход API;
- `CHECK` на непустое имя, наличие `@` в e-mail, положительные цены и шаги, `default_term ∈ terms`;
- в `calc_settings` ровно одна строка (`CHECK (id = 1)`);
- уникальность e-mail администратора без учёта регистра — уникальный индекс по `lower(email)`;
- удаление заявки каскадно удаляет её журнал статусов, а факт удаления пишется в `audit_log` без ПД.

Индексы: `(status, created_at)` — список с фильтром по статусу; `(lower(email), created_at)` — проверка повторной заявки; триграммные GIN по `name` и `email` — поиск по подстроке; `created_at` — статистика по дням; `segment_id` — группировка по сценарию. Эффект триграммных индексов измерен в `docs/testing.md`.

Миграции: `backend/migrations/00001_init.sql` (схема), `00002_seed.sql` (справочники и значения из прототипа), `00003_search_indexes.sql` (индексы по итогам нагрузочного теста). Применяются автоматически при старте API (goose).

## 3. Сценарий «отправка заявки»

```mermaid
sequenceDiagram
  actor Г as Гость
  participant UI as Vue (RequestModal)
  participant N as Nginx
  participant API as Go API
  participant DB as PostgreSQL
  participant TG as Telegram

  Г->>UI: заполняет форму, отмечает согласие
  UI->>UI: проверка полей (validation.ts)
  UI->>N: POST /api/requests {name, email, segment, comment, consent, consentVersion, website}
  N->>API: + X-Real-IP
  API->>API: лимит 5/мин с IP (иначе 429)
  API->>API: JSON ≤16 КБ, без лишних полей (иначе 400)
  alt поле-ловушка website заполнено
    API-->>UI: 201 (как при успехе, запись не создаётся)
  end
  API->>DB: SELECT EXISTS segment WHERE code = $1
  API->>API: валидация (domain.Validate)
  alt ошибки полей
    API-->>UI: 422 {fields}
  end
  API->>DB: заявка с этим e-mail за 24 ч?
  alt есть
    API-->>UI: 200 {status: duplicate}
  else нет
    API->>DB: транзакция: INSERT request, INSERT request_status_log (new)
    API--)TG: sendMessage (в фоне, без e-mail)
    API-->>UI: 201 {status: created, id}
  end
  UI-->>Г: «Заявка принята»
```

## 4. Сценарий «смена статуса»

```mermaid
sequenceDiagram
  actor А as Администратор
  participant UI as Vue (RequestDetailView)
  participant API as Go API
  participant DB as PostgreSQL

  А->>UI: «Связались» + заметка
  UI->>API: PATCH /api/admin/requests/42 {status, note}<br/>Cookie: wexus_session, X-CSRF-Token
  API->>DB: сессия по SHA-256(токена), не истекла?
  alt нет сессии
    API-->>UI: 401
  end
  API->>API: CSRF-токен совпадает? (иначе 403)
  API->>API: статус из справочника? (иначе 422)
  API->>DB: транзакция: SELECT … FOR UPDATE
  API->>API: переход разрешён? (иначе откат, 409)
  API->>DB: UPDATE request, INSERT request_status_log, COMMIT
  API->>DB: карточка + журнал
  API-->>UI: 200 {request, log, nextStatuses}
  UI-->>А: новый статус и запись в журнале
```

## 5. Состояния заявки

```mermaid
stateDiagram-v2
  [*] --> new: заявка с сайта
  new --> contacted: связались
  new --> rejected
  new --> archived
  contacted --> invited: приглашён на тест
  contacted --> rejected
  contacted --> archived
  invited --> archived
  rejected --> new: вернуть в работу
  rejected --> archived
  archived --> new: восстановить
  new --> [*]: удаление ПД (из любого состояния)
```

Правила переходов заданы в одном месте — `backend/internal/domain/status.go`; клиент получает список допустимых переходов в поле `nextStatuses` и показывает только эти кнопки.

## 6. Варианты использования

```mermaid
flowchart LR
  Гость((Гость))
  Админ((Администратор))
  subgraph Платформа WEXUS
    U1[Изучить устройство и режимы работы]
    U2[Рассчитать окупаемость]
    U3[Оставить заявку на тест]
    U4[Войти в админ-панель]
    U5[Найти и отфильтровать заявки]
    U6[Сменить статус, оставить заметку]
    U7[Удалить заявку по запросу]
    U8[Смотреть статистику]
    U9[Выгрузить CSV]
    U10[Изменить калькулятор и характеристики]
  end
  Гость --- U1 & U2 & U3
  Админ --- U4 & U5 & U6 & U7 & U8 & U9 & U10
```

## 7. Безопасность (вопросы на защите по п. 7.2 методички)

| Угроза | Защита | Где в коде |
|---|---|---|
| SQL-инъекция | только параметризованные запросы; сортировка — из белого списка; спецсимволы LIKE экранируются | `storage/requests.go` (`sortColumns`, `escapeLike`), тест T-09 |
| Подбор пароля | bcrypt (cost 12); лимит 10 попыток / 5 мин с IP; одинаковое время ответа для несуществующего e-mail | `service/auth.go`, `httpapi/server.go` |
| Кража сессии через XSS | токен в HttpOnly-cookie, в БД только его SHA-256; CSP запрещает чужие скрипты | `httpapi/auth.go`, `frontend/nginx.conf` |
| CSRF | SameSite=Strict + CSRF-токен в заголовке для изменяющих запросов | `httpapi/middleware.go`, тест T-16 |
| Спам формой | лимит 5/мин с IP, поле-ловушка, защита от повторов за 24 ч | тесты T-04, T-11, T-12 |
| Массовое присвоение полей | JSON-декодер отклоняет неизвестные поля | `httpapi/respond.go`, тест T-03 |
| CSV-инъекция в Excel | значения, начинающиеся с `= + - @`, экранируются | `httpapi/admin.go`, тест T-18 |
| Утечка ПД | IP не хранится (только хеш с солью); в Telegram не уходит e-mail; удаление по запросу; в журнале удаления нет ПД | `service/requests.go`, `notify`, тест T-19 |
| Секреты в репозитории | все секреты — переменные окружения, `.env` в `.gitignore`, есть `.env.example` | `config/config.go` |
| Кликджекинг | `X-Frame-Options: DENY`, `frame-ancestors 'none'` | `nginx.conf`, `middleware.go` |
