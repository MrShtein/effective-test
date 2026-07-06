# Subscription Aggregation Service

REST-сервис для учета и агрегации онлайн-подписок пользователей.

- `cmd/api` собирает конфигурацию и зависимости приложения.
- `internal/app` управляет жизненным циклом HTTP-сервера.
- `internal/api` содержит маршруты, middleware, обработчики и helpers для HTTP-протокола.
- `internal/subscription` содержит бизнес-логику и работу с данными подписок.
- `pkg` содержит общие инфраструктурные пакеты.

Swagger-документация находится в `subscriptions-api.yml`.

## Локальный запуск

1. Создать `.env` на основе `.env.example`.
2. Установить локальные инструменты: `make install-deps`.
3. Запустить PostgreSQL и приложение: `docker compose up --build`.
4. Применить миграции: `make migration-up`.
5. Перед коммитом запустить все проверки: `make check`.

`make check` последовательно запускает:
- `make fix-check` - проверяет, что `go fix -diff ./...` не предлагает обновлений под актуальный Go;
- `make test` - запускает unit-тесты;
- `make lint` - запускает линтер.

Отдельно тесты и линтер можно запустить командами `make test` и `make lint`.

## Миграции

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
