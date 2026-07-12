# TeenTechEd — внутренняя платформа сопровождения. План реализации

Монорепо: `/frontend` (Vue 3 + TS + Vite + Pinia + Tailwind), `/backend` (Go + Echo + pgx + gorilla/websocket), PostgreSQL (+pgcrypto), Redis (pub/sub чатов), docker-compose.

## 1. Архитектура

```
┌──────────────┐   REST /api/*    ┌──────────────┐        ┌────────────┐
│  Vue 3 SPA   │ ───────────────► │  Go (Echo)   │ ─────► │ PostgreSQL │
│  Vite/nginx  │ ◄─────────────── │  JWT + RBAC  │        │  pgcrypto  │
│              │   WS /ws         │  WS-hub      │ ─────► │   Redis    │
└──────────────┘                  └──────┬───────┘  pub/sub└────────────┘
                                         │
                                  Storage-абстракция:
                                  dev → локальный диск, prod → S3
```

- **Аутентификация:** JWT (HS256), логин по email+паролю (bcrypt). Роли: `super_admin`, `admin`, `mentor`, `applicant`. RBAC — middleware на группах маршрутов + проверка «своих» данных (студент видит только своё, ментор — только назначенных студентов).
- **Realtime:** WebSocket `/ws?token=…`. Hub держит соединения по user_id; события `message.new`, `notification.new`. Fan-out через Redis pub/sub (готовность к горизонтальному масштабированию); при недоступном Redis — деградация до внутрипроцессного hub.
- **Учётные данные вузов:** шифрование в БД `pgp_sym_encrypt` (pgcrypto), ключ из env `CRED_SECRET`. Пароль отдаётся только по явному запросу `/reveal` студенту-владельцу или назначенному ментору.
- **Telegram (задел):** поле `telegram_chat_id` у пользователя + интерфейс `Notifier`; в MVP — заглушка, логирующая отправку. Webhook-бот — отдельная фаза.
- **Файлы:** интерфейс `Storage` (`Put/Get/Delete`), реализация `LocalStorage` (dev, том в compose), заготовка `S3Storage`.

## 2. Схема БД (связи)

```
users 1─* mentor_assignments *─1 users        (mentor ↔ applicant, кто назначил)
users 1─* roadmaps (applicant_id)             roadmaps *─1 users (mentor_id)
countries 1─* universities
countries 1─* roadmap_templates 1─* template_stages 1─* template_tasks 1─* template_subtasks
roadmap_templates 1─* roadmaps               (копирование структуры при назначении)
roadmaps 1─* stages 1─* tasks 1─* subtasks   (tasks.assignee_id → users)
users 1─* meetings (applicant_id, mentor_id) (ссылка на запись/транскрипт)
users 1─* attachments (owner_id)             (kind: file|link, category)
users 1─* credentials *─1 universities       (login_enc/password_enc BYTEA, pgcrypto)
conversations 1─* conversation_members *─1 users (last_read_at → unread count)
conversations 1─* messages *─1 users
users 1─* notifications
```

Таблицы: `users`, `mentor_assignments`, `countries`, `universities`, `roadmap_templates`,
`template_stages`, `template_tasks`, `template_subtasks`, `roadmaps`, `stages`, `tasks`,
`subtasks`, `meetings`, `attachments`, `credentials`, `conversations`,
`conversation_members`, `messages`, `notifications`.

Ключевые enum'ы:
- роль: `super_admin | admin | mentor | applicant`
- приоритет задачи: `required | recommended | optional`
- статус задачи/этапа: `planned | in_progress | done`
- аудитория задачи: `applicant | coordinator` (задачи студента / задачи МЗК)
- степень: `bachelors | masters`

## 3. REST API (все под `/api`, JWT кроме login)

| Метод и путь | Кто | Что |
|---|---|---|
| POST `/auth/login` | все | вход, выдаёт `{token, user}` |
| GET `/auth/me` | все | текущий пользователь |
| PATCH `/profile` | все | своё ФИО/телефон/дата рождения/адрес |
| GET `/dashboard` | все | метрики под роль |
| GET `/users?role=&q=&active=` | admin+ | список с фильтрами/поиском |
| POST `/users` | admin+ | приглашение/создание |
| PATCH `/users/:id` | admin+ (роль — только super_admin) | правка, деактивация |
| POST `/users/:id/assign-mentor` | admin+ | назначить ментора студенту |
| GET `/mentor/students` | mentor | мои студенты + прогресс |
| GET `/countries`, GET `/universities?country_id=&q=&grants=` | все | каталог |
| GET/POST `/templates`, GET/PATCH/DELETE `/templates/:id` | admin+ | roadmap-шаблоны (со стадиями и задачами) |
| PUT `/templates/:id/structure` | admin+ | полная замена этапов/задач шаблона |
| POST `/templates/:id/assign` | admin+ | создать roadmap студенту из шаблона |
| GET `/roadmaps`, GET `/roadmaps/:id` | по роли | список / детальный (этапы+задачи+подзадачи) |
| PATCH `/stages/:id` | mentor/admin | статус этапа |
| GET `/tasks?roadmap_id=&audience=&assignee=me` | по роли | задачи |
| POST `/tasks`, PATCH `/tasks/:id`, DELETE | mentor/admin; статус — исполнитель | CRUD |
| POST `/tasks/:id/subtasks`, PATCH `/subtasks/:id`, DELETE | как задачи | чек-листы |
| GET `/meetings?from=&to=`, POST, PATCH, DELETE | mentor/admin создаёт | встречи + ссылка на запись/транскрипт |
| GET `/attachments?owner_id=`, POST (multipart/link), GET `/:id/download`, DELETE | владелец/ментор/админ | файлы и ссылки |
| GET `/credentials?applicant_id=`, POST, PATCH, DELETE, GET `/:id/reveal` | владелец + назначенный ментор | учётные данные вузов |
| GET `/conversations`, POST | участники | диалоги 1-на-1 и группы, unread |
| GET `/conversations/:id/messages`, POST, POST `/:id/read` | участники | история, отправка, прочитано |
| GET `/notifications`, POST `/read-all` | все | уведомления |
| WS `/ws?token=` | все | `message.new`, `notification.new` |

## 4. Структура фронтенда

```
src/
  api/          http.ts (fetch+JWT), types.ts (все модели), index.ts (типизированные вызовы)
  stores/       auth.ts, chat.ts (WS + диалоги), notifications.ts
  composables/  useWs.ts (единый сокет)
  layouts/      AppLayout.vue (сайдбар по роли, топбар — как в prototype.html)
  components/
    ui/         StatCard, StatusPill, PriorityPill, Avatar, Modal, EmptyState,
                SegmentedTabs, AppButton, AppInput, AppSelect
    roadmap/    RoadmapCard (флаг страны фоном), RoadmapTimeline (визуальный
                кликабельный горизонтальный таймлайн), StageDetail, TaskRow, TaskModal
    calendar/   MonthCalendar
    chat/       ConversationList, MessageThread
  pages/
    LoginPage
    DashboardPage            (контент по роли)
    RoadmapPage              (студент: свой roadmap + таймлайн; ментор/админ: выбор студента)
    TasksPage                (scrum-группировка по этапам; вкладки «Студент»/«МЗК»)
    MeetingsPage             (список + месяц)
    AttachmentsPage          (вкладки «Файлы и ссылки» / «Учётные данные вузов»)
    ChatPage
    UniversitiesPage         (каталог по странам, фильтры)
    ProfilePage
    admin/UsersPage          (фильтр по роли, поиск, деактивация, приглашение, назначение ментора)
    admin/TemplatesPage      (список шаблонов + редактор структуры)
    mentor/StudentsPage      (мои студенты → карточка студента: roadmap/задачи/вложения)
```

Дизайн — строго по prototype.html: фон `#0A0A0A`, панели `#141414`, акцент `#FFD400`,
Archivo (дисплей) + Manrope (текст), флаги стран фоном карточек, жёлтые пиллы,
радиусы 16px, видимый focus-visible, prefers-reduced-motion.

## 5. Фазы этого прогона

1. **Скелет:** compose (postgres, redis, backend, frontend), миграции, Dockerfile'ы.
2. **Ядро:** auth+роли → roadmap с кликабельным таймлайном → задачи/подзадачи → вложения (+pgcrypto учётки) → чат по WebSocket → встречи+календарь.
3. **Второй контур:** университеты, пользователи (админ), уведомления (+Telegram-заглушка).
4. **Третий контур:** дашборды по ролям, профиль.
5. **Сид:** 2 админа, 3 ментора, 6 студентов, 3 шаблона (Китай/Германия/Юж. Корея), демо-аккаунты `admin@ / mentor@ / applicant@teenteched.test`, задачи в разных статусах, документы, учётки, активные чаты, встречи.
6. **Проверка:** `docker-compose up`, логин всеми тремя аккаунтами, README.
