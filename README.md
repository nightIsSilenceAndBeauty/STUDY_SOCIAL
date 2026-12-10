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
- [Конфигурация backend](docs/backend-configuration.md)
- [План тестирования](docs/testing.md)
- [Использование ИИ](docs/ai-usage.md)
- [Frontend](docs/frontend.md)
- [Запуск frontend в Docker Compose](docs/frontend-deployment.md)

## Запуск проекта

1. Создать локальный файл окружения из примера: `Copy-Item .env.example .env` (PowerShell) или `cp .env.example .env`.
2. Из корня проекта собрать и запустить Compose-проект: `docker compose up --build -d`.
3. Compose запускает frontend, backend и PostgreSQL. Frontend доступен по адресу `http://127.0.0.1:5173`, backend можно проверить по адресу `http://127.0.0.1:8080/health`.

Данные PostgreSQL сохраняются в volume `postgres_data`. Остановить Compose-проект можно командой `docker compose down`.

Backend-тесты запускаются из `backend` командой `go test ./...`. Интеграционные тесты требуют PostgreSQL, доступной хосту через `STUDY_SOCIAL_TEST_DATABASE_URL`; база из Compose наружу не опубликована.

Backend применяет схему при старте и предоставляет начальные HTTP API для аккаунтов, профилей и чатов, а также SSE для новых сообщений. Пароль из `.env.example` предназначен только для локальной разработки.

## Статус

Реализован основной frontend регистрации, профиля и чатов, а также backend на Go с PostgreSQL и unit- и интеграционными тестами.
