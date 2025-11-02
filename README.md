# Golang Telegram Bot Boilerplate

## О проекте

Это шаблон для создания телеграм-бота на Go с модульной архитектурой. Он включает:

* Чистую структуру проекта для удобного масштабирования.
* Подключение к PostgreSQL.
* Миграции базы данных с помощью **Goose**.
* Внедрение зависимостей через **Fx**.
* Легкость добавления новых сервисов и обработчиков.

---

## Стек технологий

* **Go 1.21+**
* **PostgreSQL**
* **Go Modules** (`go.mod`)
* **Goose** (миграции БД)
* **Fx** (dependency injection)

## Основные библиотеки

| Библиотека                               | Назначение                                         |
| ---------------------------------------- | -------------------------------------------------- |
| `github.com/go-telegram/bot`             | Работа с Telegram Bot API                          |
| `github.com/jackc/pgx/v5`                | PostgreSQL драйвер и пул соединений                |
| `github.com/pressly/goose/v3`            | Управление миграциями базы данных                  |
| `github.com/uptrace/bun`                 | ORM для работы с базой данных                      |
| `go.uber.org/fx`                         | Dependency Injection и управление жизненным циклом |
| `go.uber.org/zap`                        | Логирование                                        |
| `github.com/golang-jwt/jwt/v4`           | Работа с JWT                                       |
| `github.com/joho/godotenv`               | Поддержка .env файлов                              |
| `github.com/shopspring/decimal`          | Работа с точными числами (decimal)                 |
| `golang.org/x/crypto`                    | Криптографические функции                          |
| `google.golang.org/grpc`                 | GRPC-клиенты и серверы                             |
| `go.opentelemetry.io/otel`               | Трассировка и мониторинг                           |
| `github.com/ClickHouse/clickhouse-go/v2` | ClickHouse драйвер                                 |

> Полный список зависимостей можно найти в `go.mod`.


---

## Структура проекта

```
cmd/
  bot/
    main.go          # Точка входа
internal/
  bot/               # Логика бота, маршрутизация, обработчики
  db/                # Работа с базой, миграции
    migrations/      # SQL-файлы миграций
  service/           # Бизнес-логика
  repository/        # Доступ к данным
  domain/            # Определение сущностей
```

---

## Установка и запуск

1. Клонируйте репозиторий:

   ```bash
   git clone <repo-url>
   cd <repo-folder>
   ```

2. Установите зависимости:

   ```bash
   go mod tidy
   ```

3. Настройте подключение к базе данных в `.env` или в конфиге.

4. Запустите бота (миграции применятся автоматически):

   ```bash
   go run cmd/bot/main.go
   ```

---

## Работа с миграциями

Все миграции находятся в `internal/db/migrations`.

### Создание новой миграции

```bash
goose -dir internal/db/migrations create <migration_name> sql
```

* В файле миграции пропишите SQL-запросы для `Up` и `Down`.

### Применение миграций

При запуске приложения миграции выполняются автоматически.

---

## Добавление нового обработчика

1. Создайте новый файл в `internal/bot/handlers`.
2. Зарегистрируйте обработчик в маршрутизаторе бота.

---

## Лицензия

MIT


