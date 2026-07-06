# Сервис агрегации подписок

REST-сервис для учета онлайн-подписок пользователей и расчета суммарной стоимости подписок за выбранный период.

## Возможности

- создание, получение, обновление, удаление и получение списка подписок;
- расчет суммарной стоимости подписок за период;
- фильтрация расчета по `user_id` и `service_name`;
- хранение данных в PostgreSQL;
- миграции базы данных через `goose`;
- конфигурация через `.env`;
- запуск приложения и PostgreSQL через Docker Compose;
- Swagger-документация в файле `subscriptions-api.yml`;
- unit-тесты и проверка линтером.

## Структура проекта

- `cmd/api` - точка входа приложения и загрузка конфигурации.
- `internal/app` - сборка и запуск HTTP-сервера.
- `internal/api` - маршруты, middleware, обработчики и HTTP-ответы.
- `internal/subscription` - бизнес-логика, DTO, entity, repository и SQL-запросы подписок.
- `pkg` - общие инфраструктурные пакеты.
- `migrations` - SQL-миграции PostgreSQL.
- `subscriptions-api.yml` - Swagger-документация API.

## Конфигурация

Перед запуском нужен файл `.env`. В репозитории есть `.env.example`, а локальный `.env` заполнен тестовыми значениями.

Основные переменные:

```env
DB_USER=postgres
DB_PASSWORD=postgres
DB_DATABASE=subscriptions
DB_HOST=localhost
DB_PORT=5432
DB_EXTERNAL_PORT=5555
DB_SSL_MODE=disable

HTTP_HOST=localhost
HTTP_PORT=8080

LOG_LEVEL=info
LOG_ENV=dev
```

В Docker Compose для приложения `DB_HOST` переопределяется на `postgres`, а `DB_PORT` на `5432`,
чтобы сервис подключался к PostgreSQL внутри compose-сети.
`DB_EXTERNAL_PORT` нужен для проброса PostgreSQL на хост и используется локальными командами миграций.
Если локальный порт `5432` занят, достаточно изменить `DB_EXTERNAL_PORT`.

## Запуск

Установить локальные инструменты:

```sh
make install-deps
```

Запустить PostgreSQL и приложение:

```sh
docker compose up --build
```

Применить миграции:

```sh
make migration-up
```

После запуска API доступно по адресу:

```text
http://localhost:8080
```

Healthcheck:

```sh
curl http://localhost:8080/api/v1/subscriptions/health
```

## Миграции

Миграции запускаются вручную через Makefile. Отдельный migration-сервис в `docker-compose.yml` не используется.

Создать новую миграцию:

```sh
make migration-create name=add_table_name
```

Применить миграции:

```sh
make migration-up
```

Откатить последнюю миграцию:

```sh
make migration-down
```

Посмотреть статус миграций:

```sh
make migration-status
```

## API

Базовый префикс:

```text
/api/v1/subscriptions
```

Реализованные ручки:

- `GET /api/v1/subscriptions/health` - проверка доступности сервиса;
- `POST /api/v1/subscriptions` - создание подписки;
- `GET /api/v1/subscriptions` - получение списка подписок;
- `GET /api/v1/subscriptions/{id}` - получение подписки по ID;
- `PUT /api/v1/subscriptions/{id}` - обновление подписки;
- `DELETE /api/v1/subscriptions/{id}` - удаление подписки;
- `GET /api/v1/subscriptions/total-cost` - расчет суммарной стоимости подписок.

Пример создания подписки:

```json
{
  "service_name": "Yandex Plus",
  "price": 400,
  "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
  "start_date": "07-2025"
}
```

Пример расчета стоимости:

```sh
curl "http://localhost:8080/api/v1/subscriptions/total-cost?start_date=07-2025&end_date=09-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&service_name=Yandex%20Plus"
```

Формат дат подписки и периода - `MM-YYYY`.

Если `end_date` у подписки не указан, подписка считается бессрочной.

## Проверки

Перед коммитом:

```sh
make check
```

Команда последовательно запускает:

- `make fix-check` - проверяет, что `go fix -diff ./...` не предлагает обновлений;
- `make test` - запускает unit-тесты;
- `make lint` - запускает `golangci-lint`.

Отдельные команды:

```sh
make test
make lint
make build
```
