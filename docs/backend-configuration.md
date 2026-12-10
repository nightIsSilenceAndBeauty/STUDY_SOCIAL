# Конфигурация backend

Пример локального окружения находится в корневом файле `.env.example`. Go backend читает прикладные переменные с префиксом `STUDY_SOCIAL_`. Конфигурация загружается в `config.Load`, затем используется при запуске HTTP-сервера, настройке cookie и создании пула PostgreSQL.

Полные имена переменных формируются из префикса `STUDY_SOCIAL_` и суффикса. Например, код читает `DB_MAX_CONNS` через `envInt32`; фактическое имя переменной окружения — `STUDY_SOCIAL_DB_MAX_CONNS`.

## Переменные Go backend

| Переменная | Значение по умолчанию | Использование |
|---|---|---|
| `STUDY_SOCIAL_HTTP_ADDR` | `:8080` | Адрес HTTP-сервера в `cmd/server/main.go`. |
| `STUDY_SOCIAL_DATABASE_URL` | `postgres://app:local_dev_password@localhost:5432/study_social?sslmode=disable` | DSN подключения, передаётся в `postgres.Open`. |
| `STUDY_SOCIAL_ALLOWED_ORIGIN` | `http://localhost:5173` | CORS и проверка Origin для изменяющих запросов в HTTP middleware. |
| `STUDY_SOCIAL_COOKIE_NAME` | `study_session` | Имя cookie сессии. |
| `STUDY_SOCIAL_COOKIE_DOMAIN` | пустое значение | Атрибут `Domain` cookie. Пустое значение оставляет cookie host-only. |
| `STUDY_SOCIAL_SECURE_COOKIE` | `true` | Атрибут `Secure` cookie. Допустимы `true` и `false`; в `.env.example` для локального HTTP задано `false`. |
| `STUDY_SOCIAL_DB_MAX_CONNS` | `20` | Максимум соединений пула: `pgxpool.Config.MaxConns`. |
| `STUDY_SOCIAL_DB_MIN_CONNS` | `1` | Минимум соединений пула: `pgxpool.Config.MinConns`. Допустимо от `0` до значения `STUDY_SOCIAL_DB_MAX_CONNS`. |
| `STUDY_SOCIAL_DB_MAX_CONN_IDLE_TIME` | `5m` | Максимальное время простоя соединения: `pgxpool.Config.MaxConnIdleTime`. Формат Go duration, например `30s` или `5m`. |

Переменные пула читаются в `config.Load`, передаются через `cmd/server/main.go` в `postgres.PoolSettings` и применяются в `postgres.Open`. Они не являются неиспользуемыми настройками.

## Переменные Docker Compose

Эти переменные Go backend напрямую не читает. Compose читает переменные с префиксом `STUDY_SOCIAL_POSTGRES_` из `.env` и передаёт их контейнеру PostgreSQL под стандартными именами `POSTGRES_*`, которые ожидает образ PostgreSQL. Backend получает DSN с именем сервиса `database`; PostgreSQL не публикует порт хоста и подключён к внутренней Docker-сети.

| Переменная | Значение по умолчанию | Использование |
|---|---|---|
| `STUDY_SOCIAL_POSTGRES_DB` | `study_social` | Имя базы, создаваемой образом PostgreSQL при первичной инициализации тома. |
| `STUDY_SOCIAL_POSTGRES_USER` | `app` | Пользователь контейнера PostgreSQL при первичной инициализации. |
| `STUDY_SOCIAL_POSTGRES_PASSWORD` | `local_dev_password` | Пароль пользователя PostgreSQL при первичной инициализации. Только для локальной разработки. |

В Compose DSN формируется из переменных `STUDY_SOCIAL_POSTGRES_*` и указывает на внутреннее имя сервиса `database`. При запуске backend вне Compose `STUDY_SOCIAL_DATABASE_URL` должен указывать на доступный ему сервер PostgreSQL. Изменения `STUDY_SOCIAL_POSTGRES_DB`, `STUDY_SOCIAL_POSTGRES_USER` и `STUDY_SOCIAL_POSTGRES_PASSWORD` не переинициализируют уже созданный Docker volume.

## Переменная интеграционных тестов

`STUDY_SOCIAL_TEST_DATABASE_URL` читается только интеграционными тестами из `backend/tests/integration`; приложение при запуске её не использует. Она должна указывать на тестовую PostgreSQL. Тесты создают в ней временную схему, применяют миграции и удаляют схему после выполнения. Команды запуска описаны в [плане тестирования](testing.md).
