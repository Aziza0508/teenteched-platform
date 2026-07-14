# TeenTechEd — внутренняя платформа сопровождения

Рабочее пространство для студентов, менторов и координаторов TeenTechEd: roadmap
поступления с визуальным кликабельным таймлайном, scrum-задачи, встречи с календарём,
вложения и учётные данные вузов (шифрование pgcrypto), мгновенные чаты (WebSocket)
и уведомления. Дизайн — фирменная чёрно-жёлтая гамма с флагами стран.

## Быстрый старт

Нужен Docker (с Compose v2). Из корня репозитория:

```bash
docker compose up -d --build
```

Поднимаются 4 контейнера: PostgreSQL (+pgcrypto), Redis, backend (Go), frontend (nginx).
При первом старте применяются миграции и автоматически засеваются демо-данные.

- **Приложение:** http://localhost:5173
- API backend: http://localhost:8080 (health: `/healthz`)

Остановить: `docker compose down` (с очисткой данных: `docker compose down -v`).

## Демо на Fly.io

Живой демо-стенд: **https://teenteched-demo.fly.dev** (аккаунты — те же, что ниже).

Единое приложение: Go-бэкенд отдаёт API, WebSocket и собранный SPA с одного origin
(конфиг — [`Dockerfile.fly`](Dockerfile.fly) + [`fly.toml`](fly.toml)). База —
управляемый отдельно Postgres, файлы вложений — на постоянном томе, Redis не нужен
(WebSocket-hub работает внутрипроцессно на одной машине). Передеплой:

```bash
fly deploy --local-only --app teenteched-demo
```

## Демо-аккаунты

| Роль | Email | Пароль |
|---|---|---|
| **Super Admin** | `admin@teenteched.test` | `Admin1234!` |
| **Ментор** | `mentor@teenteched.test` | `Mentor1234!` |
| **Студент** | `applicant@teenteched.test` | `Applicant1234!` |

Что посмотреть:
- **Студент (Тина):** roadmap «Китай · Бакалавриат · 2026» с таймлайном 5 этапов
  и задачами в разных статусах, подзадачи-чеклисты, загруженные документы,
  зашифрованные учётные данные Tsinghua/CSC (кнопка-глаз показывает пароль),
  живой чат с ментором и группа «Китай 2026», встреча с ментором в календаре.
- **Ментор (Алия):** 3 назначенных студента (Китай ×2, Германия) с прогрессом,
  карточка студента (таймлайн, задачи, вложения, учётки), создание задач и встреч,
  поля «ссылка на запись/транскрипт» у прошедших встреч.
- **Админ (Дария):** 13 пользователей с фильтрами/поиском/деактивацией, назначение
  менторов, 3 roadmap-шаблона по странам с редактором структуры и назначением студенту.

Всего в сиде: 2 админа, 3 ментора, 6 студентов, 3 шаблона (Китай, Германия,
Южная Корея), 10 университетов, задачи по этапам, чаты, встречи, уведомления.

## Локальная разработка (без Docker для кода)

```bash
# БД и Redis — в Docker:
docker compose up -d postgres redis

# Backend (Go 1.25+), порт 8080:
cd backend && go run ./cmd/server        # env см. .env.example

# Frontend (Node 20+), порт 5173 с прокси /api и /ws:
cd frontend && npm install && npm run dev
```

Сборка/проверки: `cd backend && go build ./... && go vet ./...`,
`cd frontend && npm run build` (строгий vue-tsc + vite).

## Стек и структура

- **frontend/** — Vue 3 (Composition API, TypeScript) + Vite + Pinia + Vue Router +
  TailwindCSS (фирменная тема в `tailwind.config.js`). Контракт API:
  `src/api/types.ts` + `src/api/index.ts`. Единый WebSocket-клиент: `src/composables/useWs.ts`.
- **backend/** — Go + Echo + pgx/v5. JWT (7 дней) + RBAC по 4 ролям
  (`super_admin`, `admin`, `mentor`, `applicant`), WebSocket-hub с fan-out через
  Redis pub/sub (деградирует до внутрипроцессного без Redis), файловое хранилище
  через интерфейс `Storage` (dev — локальный диск, прод — S3), миграции — embed
  SQL в `internal/db/migrations/`, сид — `internal/seed/`.
- **Учётные данные вузов** шифруются в БД `pgp_sym_encrypt` (pgcrypto), ключ —
  env `CRED_SECRET`; пароль отдаётся только по явному `GET /credentials/:id/reveal`
  владельцу, назначенному ментору или админу.
- **Telegram:** поле `telegram_chat_id` у пользователя и точка расширения в
  `handlers.Notify` — дублирование уведомлений/сообщений в бота подключается
  следующей фазой (см. PLAN.md).

Переменные окружения backend — в `.env.example`; в проде обязательно заменить
`JWT_SECRET` и `CRED_SECRET`.

## Деплой на AWS (план)

Образы уже собираются Dockerfile'ами: backend — статический бинарь на alpine,
frontend — nginx со сборкой Vite. Целевая схема: ECS/Fargate (backend + frontend),
RDS PostgreSQL, ElastiCache Redis, S3 (реализация `S3Storage`), CloudFront перед
frontend. Подробности и фазы — в [PLAN.md](PLAN.md).

## Документы и материалы

- [PLAN.md](PLAN.md) — investigation, архитектура, схема БД, список эндпоинтов, фазы.
- [prototype.html](prototype.html) — эталонный дизайн-прототип (чёрно-жёлтая тема,
  кликабельный roadmap-таймлайн, чаты, переключение ролей внизу слева) — просто
  откройте файл в браузере, сборка не нужна.
- [presentation.html](presentation.html) — презентация для клиентского созвона,
  13 слайдов в фирменном стиле; открывается в браузере, листается стрелками ← →.
- [speech.md](speech.md) / [scenario.md](scenario.md) / [qa.md](qa.md) — спич
  докладчика, сценарий живой демонстрации прототипа и подготовка к вопросам.
