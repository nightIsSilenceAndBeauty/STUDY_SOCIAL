# Социальная сеть учебных групп

Веб-приложение для участников обучения: поиск друг друга по нику, профили с настройкой видимости, личные диалоги и групповые чаты.

## Стек

- Backend: Go, модульный монолит.
- Web: React, TypeScript, Vite.
- Хранилище: PostgreSQL.
- Обмен данными: HTTP/JSON для запросов и SSE для получения новых событий.

## Документация

- [Архитектура верхнего уровня](docs/architecture.md)
- [Сущности и ограничения целостности](docs/entities.md)
- [Контракты API v1](docs/api-contracts.md)
- [Архитектурные решения и допущения](docs/decisions-and-assumptions.md)
- [План тестирования](docs/testing.md)
- [Использование ИИ](docs/ai-usage.md)

## Структура backend

Код разделён по предметным областям и слоям:

```text
backend/
  cmd/server/                  # точка входа и сборка зависимостей
  internal/
    domain/                    # модели предметной области
    dto/                       # HTTP DTO по областям, отдельными файлами
    service/                   # прикладные сервисы по областям
      auth.go
      profiles.go
      chats.go
      messages.go
    transport/http/            # HTTP handlers и middleware
    realtime/                  # SSE hub
    repository/postgres/       # PostgreSQL repositories и миграции
  tests/integration/           # интеграционные проверки PostgreSQL
```

## Локальный запуск основы

1. Создать локальный файл окружения из примера: `Copy-Item .env.example .env` (PowerShell) или `cp .env.example .env`.
2. Запустить PostgreSQL: `docker compose up -d postgres`.
3. Запустить Go HTTP-сервер: `cd backend` и `go run ./cmd/server`.
4. Проверить сервер: открыть `http://localhost:8080/health`.
5. Запустить backend-проверки из `backend`: `go test ./...` (интеграционный пакет использует локальную PostgreSQL).

Backend применяет схему при старте и предоставляет начальные HTTP API для аккаунтов, профилей и чатов, а также SSE для новых сообщений. Пароль из `.env.example` предназначен только для локальной разработки.

Переменные приложения имеют префикс `STUDY_SOCIAL_`. Размер пула PostgreSQL настраивается через `STUDY_SOCIAL_DB_MAX_CONNS`, `STUDY_SOCIAL_DB_MIN_CONNS` и `STUDY_SOCIAL_DB_MAX_CONN_IDLE_TIME`. Значения по умолчанию подходят для локального запуска; для развёртывания их следует подбирать под лимиты PostgreSQL и число экземпляров приложения.

## Статус

Подготовлена начальная документация, пустой каркас frontend и начальная основа backend с локальной PostgreSQL.
