# go-musthave-diploma-tpl

Шаблон репозитория для индивидуального дипломного проекта курса «Go-разработчик»

# Начало работы

1. Склонируйте репозиторий в любую подходящую директорию на вашем компьютере.
2. В корне репозитория выполните команду `go mod init <name>` (где `<name>` — адрес вашего репозитория на GitHub без
   префикса `https://`) для создания модуля

# Обновление шаблона

Чтобы иметь возможность получать обновления автотестов и других частей шаблона, выполните команду:

```
git remote add -m master template https://github.com/yandex-praktikum/go-musthave-diploma-tpl.git
```

Для обновления кода автотестов выполните команду:

```
git fetch template && git checkout template/master .github
```

Затем добавьте полученные изменения в свой репозиторий.


# Гофермарт — накопительная система лояльности

HTTP API сервис системы лояльности для интернет-магазина.

## Запуск

### Переменные окружения

| Переменная               | Флаг | Описание              | По умолчанию |
|--------------------------|------|-----------------------|--------------|
| `RUN_ADDRESS`            | `-a` | Адрес и порт сервера  | `:8080`      |
| `DATABASE_URI`           | `-d` | PostgreSQL DSN        | —            |
| `ACCRUAL_SYSTEM_ADDRESS` | `-r` | Адрес системы расчёта | —            |
| `SECRET_KEY`             | `-s` | Ключ для JWT          | `secret-key` |

### Команда

\`\`\`bash
go build -o gophermart ./cmd/gophermart/

RUN_ADDRESS=:8080 \
DATABASE_URI="postgres://postgres:pass@localhost:5432/gophermart?sslmode=disable" \
ACCRUAL_SYSTEM_ADDRESS=http://localhost:8081 \
./gophermart
\`\`\`

База данных создаётся автоматически при первом запуске.

## HTTP API

### Публичные эндпоинты

| Метод| Путь                 | Описание       |
|------|----------------------|----------------|
| POST | `/api/user/register` | Регистрация    | 
| POST | `/api/user/login`    | Аутентификация |

### Защищённые эндпоинты (требуют JWT)

| Метод| Путь                         | Описание                    |
|------|------------------------------|-----------------------------|
| POST | `/api/user/orders`           | Загрузить номер заказа      |
| GET  | `/api/user/orders`           | Список заказов пользователя |
| GET  | `/api/user/balance`          | Текущий баланс              |
| POST | `/api/user/balance/withdraw` | Списать баллы               |
| GET  | `/api/user/withdrawals`      | История списаний            |

### Авторизация

JWT токен возвращается после регистрации/логина в заголовке `Authorization: Bearer <token>` и в cookie `Authorization`. Защищённые эндпоинты принимают токен из любого источника.

## Архитектура

\`\`\`
cmd/gophermart/        — точка входа, конфигурация
internal/gophermart/
    models/            — модели предметной области
    storage/           — слой хранилища (PostgreSQL)
    service/           — бизнес-логика
    handlers/          — HTTP-обработчики
    middleware/        — JWT, gzip, логирование
    accrual/           — клиент и воркер для accrual системы
\`\`\`

## Тестирование

\`\`\`bash
# Запуск тестов
go test ./internal/gophermart/...

# Покрытие
go test -coverpkg=./internal/gophermart/... -coverprofile=cover.out ./internal/gophermart/...
go tool cover -func=cover.out
\`\`\`

Текущее покрытие: **62.5%**

## Стек

- Go 1.25
- PostgreSQL (pgx/v5)
- chi/v5 — HTTP роутер
- jwt-go — JWT токены
- bcrypt — хеширование паролей
- zerolog — структурированное логирование
- gomock, sqlmock — для тестов
