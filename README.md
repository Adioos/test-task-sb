# Subscription Service

REST API для учёта подписок пользователей на платные сервисы

## Стек

- Go 1.26, стандартный `net/http` (роутинг через `http.ServeMux`, без сторонних фреймворков)
- PostgreSQL 18
- [goose](https://github.com/pressly/goose) — миграции
- [swaggo/swag](https://github.com/swaggo/swag) + `http-swagger` — Swagger UI
- `log/slog` — структурированное логирование
- `golang.org/x/time/rate` — per-IP rate limiting (token bucket)
- Docker Compose (приложение, Postgres, Adminer), hot-reload через [air](https://github.com/air-verse/air)

## Структура проекта

```
app/main.go                       точка входа: конфиг, БД, роутер, HTTP-сервер
internal/
  config/                         чтение конфигурации из окружения
  models/                         доменная модель Subscription, тип MonthYear (MM-YYYY)
  repository/                     доступ к БД (SubscriptionRepository, Postgres-реализация)
  handler/                        HTTP-хендлеры, валидация, единый формат ответа
  middleware/                     HTTP-middleware: rate limiting
  router/                         регистрация маршрутов, логирующий middleware
  storage/
    migrations/                   goose-миграции схемы (накатываются всегда)
    seeds/                        опциональные сид-данные (накатываются вручную)
  tests/                          unit-тесты (models, repository, handler)
docs/                             сгенерированная Swagger-спека (swag init)
```

## Быстрый старт

```bash
make buildupup   # deps + .env из example.env + docker-compose up -d
make migrate-up  # применить миграции схемы
make seed        # (опционально) накатить 3 тестовые подписки
```

Приложение слушает `http://localhost:${APP_PORT}` (по умолчанию `8080`).

- Swagger UI: `http://localhost:8080/swagger/index.html`
- `GET /` редиректит на Swagger UI
- Adminer (просмотр БД): `http://localhost:${ADMINER_PORT}` (по умолчанию `8081`)

## Конфигурация

Переменные окружения (`example.env` → `.env`, копируется автоматически через `make env`/`make up`):

| Переменная | Назначение |
|---|---|
| `APP_PORT` | порт, на котором слушает приложение (и внутри контейнера, и снаружи) |
| `ADMINER_PORT` | порт Adminer на хосте |
| `DB_URL` | строка подключения к Postgres, которую использует само приложение |
| `DB_NAME`, `DB_USERNAME`, `DB_PASSWORD`, `DB_PORT` | параметры контейнера Postgres |
| `GOOSE_DRIVER`, `GOOSE_DBSTRING`, `GOOSE_MIGRATION_DIR` | параметры для CLI `goose` (миграции) |

## Makefile

| Команда | Что делает |
|---|---|
| `make up` | собрать зависимости, создать `.env`, поднять стек в Docker |
| `make down` | остановить стек |
| `make dev` | запустить приложение локально с hot-reload (`air`) |
| `make run` / `make build` | запустить/собрать бинарь локально без Docker |
| `make migrate-up` / `make migrate-down` | накатить/откатить миграции схемы |
| `make seed` / `make seed-down` | накатить/откатить тестовые данные (3 подписки), без версионирования goose |
| `make swagger` | перегенерировать `docs/` из аннотаций в коде |
| `make tests` | `go test ./...` |
| `make fmt` | `go fmt ./...` |

## API

Базовый путь: `/api`. Полная интерактивная спека — в Swagger UI.

| Метод | Путь | Описание |
|---|---|---|
| `POST` | `/api/subscriptions` | создать подписку |
| `GET` | `/api/subscriptions` | список подписок (фильтр `user_id`, пагинация `limit`/`offset`) |
| `GET` | `/api/subscriptions/{id}` | получить подписку по id |
| `PUT` | `/api/subscriptions/{id}` | обновить подписку |
| `DELETE` | `/api/subscriptions/{id}` | удалить подписку |
| `GET` | `/api/subscriptions/total` | суммарная стоимость подписок за период (`from`, `to` — обязательные, `MM-YYYY`; фильтры `user_id`, `service_name`) |

### Формат ответа

Единый конверт для всех ручек: успех — под ключом `data`, ошибка — под ключом `error`. Исключение — `204 No Content` у `DELETE`, где тела нет по HTTP-спеке.

Успех:

```json
{
  "data": {
    "id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }
}
```

Ошибка валидации (400) — `fields` содержит причину по каждому невалидному полю/параметру:

```json
{
  "error": {
    "message": "validation failed",
    "fields": {
      "user_id": "невалидный UUID: invalid UUID length: 6",
      "start_date": "невалидное значение \"string\", ожидается формат MM-YYYY: ..."
    }
  }
}
```

Прочие ошибки (404/500) — только `message`, без `fields`.

При превышении лимита запросов — `429 Too Many Requests`:

```json
{
  "error": { "message": "слишком много запросов" }
}
```

### Пример: создание подписки

```bash
curl -X POST http://localhost:8080/api/subscriptions \
  -H 'Content-Type: application/json' \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

`start_date`/`end_date` — формат `MM-YYYY` (месяц и год, день всегда 1-е число); `end_date` опционален; `price` — целое число рублей; существование `user_id` не проверяется — управление пользователями вне зоны ответственности сервиса.

## Данные

Таблица `subscriptions` (Postgres): `id UUID`, `service_name`, `price` (целое, рубли), `user_id UUID`, `start_date`, `end_date` (опционально) — все поля и таблица снабжены `COMMENT ON` в миграции.

## Тесты

```bash
make tests
```

`internal/tests` — unit-тесты без БД: сериализация `MonthYear`, расчёт месяцев для `Total`, HTTP-хендлеры через фейковую реализацию `SubscriptionRepository`.

`internal/middleware` — unit-тесты rate limiting middleware: пропуск запросов в рамках лимита, блокировка при превышении burst, изоляция лимитов по IP.
