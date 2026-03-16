## Task Tracker (Go + HTML)

Простой pet-проект трекера задач с backend на Go (Gin + GORM + Postgres) и легким HTML/JS frontend без фреймворков.

Функционал:
- создание задач;
- просмотр списка с фильтрами и пагинацией;
- изменение названия задачи;
- отметка задачи как выполненной/невыполненной;
- удаление задач;
- health-check и отображение версии сервиса.

### Стек технологий

- **Язык**: Go
- **Web‑фреймворк**: `github.com/gin-gonic/gin`
- **ORM**: `gorm.io/gorm`, `gorm.io/driver/postgres`
- **БД**: PostgreSQL
- **Конфигурация**: переменные окружения (`PORT`, `DATABASE_URL`), пакет `github.com/joho/godotenv` для локальной разработки
- **Frontend**: чистый HTML + CSS + vanilla JS (`static/index.html`)

### Как запустить

1. **Подготовить окружение**
   - Установить Go (версия берётся из `go.mod`).
   - Установить PostgreSQL.

2. **Создать базу данных**

   В PostgreSQL создайте БД, например:

   ```sql
   CREATE DATABASE task_tracker;
   ```

3. **Настроить переменные окружения**

   Обязательные переменные:

   - `PORT` — порт HTTP‑сервера (например, `8080`);
   - `DATABASE_URL` — DSN Postgres, например:
     `postgres://user:password@localhost:5432/task_tracker?sslmode=disable`

   Для локальной разработки удобно создать файл `.env` в корне проекта:

   ```env
   PORT=8080
   DATABASE_URL=postgres://user:password@localhost:5432/task_tracker?sslmode=disable
   ```

4. **Собрать и запустить сервер**

   ```bash
   go build ./cmd/server
   ./server
   ```

   либо
    ...

  docker compose up --build

    ...

   При старте:
   - читается конфигурация;
   - устанавливается соединение с БД;
   - выполняется миграция (`AutoMigrate` для `User` и `Task`);
   - поднимается HTTP‑сервер Gin.

5. **Открыть frontend**

   После запуска бэкенда откройте в браузере:

   - `http://localhost:8080` — UI трекера задач.

   Frontend ходит на API по адресу `http://localhost:8080/api`.

### Структура проекта

- `cmd/server/main.go` — точка входа, инициализация конфигурации, БД, роутов и middleware.
- `internal/config` — чтение конфигурации из переменных окружения.
- `internal/connection/initialize` — инициализация подключения к Postgres через GORM.
- `internal/domain/types` — доменные модели (`Task`, `User`).
- `internal/domain/repository` — интерфейсы репозиториев и реализация `TaskRepository` на GORM.
- `internal/domain/service` — бизнес‑логика (`TaskService`, ошибки сервиса).
- `internal/api/rest/dto` — запросы/ответы REST API (DTO).
- `internal/api/rest/handlers` — HTTP‑обработчики (CRUD задач, версия сервиса).
- `internal/api/rest/response` — единый формат JSON‑ошибок.
- `internal/domain/middleware` — middleware для логирования запросов, ошибок и recovery.
- `static/index.html` — single‑page интерфейс трекера задач (HTML, CSS, JS).

### REST API

Базовый префикс: `/api`.

#### Healthcheck

- **GET** `/api/health`  
  - **200 OK** — `{ "status": "ok" }`, если БД доступна (через `TaskService.Health` и `TaskRepository.Ping`).  
  - **500 Internal Server Error** — `{ "status": "error" }`, если есть проблемы с хранилищем.

#### Версия

- **GET** `/api/version`  
  Ответ:

  ```json
  { "version": "0.1.0" }
  ```

#### Создать задачу

- **POST** `/api/tasks`
- Тело:

  ```json
  {
    "user_id": 3,
    "title": "Купить молоко"
  }
  ```

- Ответ **201 Created**:

  ```json
  {
    "id": 1,
    "user_id": 3,
    "title": "Купить молоко",
    "done": false,
    "created_at": "2026-03-02T12:34:56Z"
  }
  ```

#### Список задач

- **GET** `/api/tasks?limit=10&offset=0&done=true|false`

Параметры:
- `limit` — количество задач на странице (1..100, по умолчанию 20);
- `offset` — смещение (>= 0);
- `done` — фильтр по статусу (`true`/`false`, необязательный).

Ответ **200 OK**:

```json
[
  {
    "id": 1,
    "user_id": 3,
    "title": "Купить молоко",
    "done": false,
    "created_at": "2026-03-02T12:34:56Z"
  }
]
```

#### Получить задачу по ID

- **GET** `/api/tasks/{id}`

Ответы:
- **200 OK** — задача в формате `TaskResponse`;
- **400 Bad Request** — если `id` некорректен;
- **404 Not Found** — если задача не найдена.

#### Обновить задачу (частичный апдейт)

- **PATCH** `/api/tasks/{id}`

Тело (любой из полей, хотя бы одно обязательно):

```json
{
  "title": "Новое название",
  "done": true
}
```

Ответ:
- **200 OK** — обновлённая задача;
- **400 Bad Request** — ошибка валидации (например, пустой `title`);
- **404 Not Found** — задача не найдена.

#### Удалить задачу

- **DELETE** `/api/tasks/{id}`

Ответы:
- **204 No Content** — успешно удалено;
- **400 Bad Request** — некорректный `id`;
- **404 Not Found** — задача не найдена.

#### Формат ошибок

Во всех ручках ошибки возвращаются в формате:

```json
{
  "error": "validation_error | not_found | internal_error",
  "details": { "...": "..." } // может отсутствовать
}
```

### Интерфейс

Интерфейс — один HTML‑файл `static/index.html`:

- **Шапка**: статус backend (`/api/health`) и версия (`/api/version`), краткая статистика по задачам.
- **Форма создания**: ввод `User ID` и названия задачи, отправка на `/api/tasks` методом `POST`.
- **Фильтры и пагинация**:
  - фильтрация по статусу (все / активные / выполненные);
  - выбор размера страницы (`limit`);
  - пагинация вперёд/назад (через `offset`).
- **Список задач**:
  - чекбокс для отметки выполненности (`PATCH /api/tasks/{id}` с `done`);
  - inline‑редактирование названия задачи (`PATCH` с `title`);
  - кнопка удаления (`DELETE /api/tasks/{id}`).
- **Уведомления (toast)**: успешные операции и ошибки отображаются в углу экрана.

Все запросы с фронта идут на `http://localhost:8080/api/...`, CORS открыт (`Access-Control-Allow-Origin: *`).

### Возможные улучшения

- Авторизация и привязка задач к реальному пользователю (JWT / сессии).
- Более продвинутая фильтрация (по дате создания, поиску по тексту).
- Добавление приоритетов/статусов и доски (kanban‑вид).
- Поддержка сортировки (по дате, по статусу).
- Сохранение настроек фильтров и пагинации в `localStorage`.
- Тесты для сервисного и репозиторного слоёв.

Проект намеренно остаётся простым и читаемым, без DI‑фреймворков и сложных паттернов — как учебный task tracker.

