# Frontend в Docker Compose

## Сборка и запуск

Frontend запускается сервисом `frontend` из корневого `docker-compose.yml`. Dockerfile собирает React-приложение на Node.js с pnpm, затем помещает статические файлы в Nginx. Готовый контейнер не запускает Node.js-сервер приложения.

Из корня проекта собрать образы и запустить Compose-сервисы:

```sh
docker compose up --build -d
```

Открыть frontend можно по адресу `http://127.0.0.1:5173`. Остановить сервисы можно командой `docker compose down`.

Чтобы пересобрать frontend после изменения его исходников:

```sh
docker compose up --build -d frontend
```

Frontend запускается после того, как backend прошёл healthcheck. При указании `frontend` Compose также запускает необходимые ему сервисы.

## Маршрутизация запросов

Браузер загружает статические файлы с `127.0.0.1:5173`. Nginx внутри frontend-контейнера:

- отдаёт frontend-файлы и перенаправляет неизвестные пути на `index.html`, чтобы работали маршруты React Router;
- проксирует `/api/` к Compose-сервису `backend:8080` по внутренней сети `app`;
- отключает буферизацию для API-прокси и держит соединение открытым для SSE.

Из-за прокси браузер обращается к API на том же origin, что и frontend. PostgreSQL доступна backend через внутреннюю сеть `database`; порт базы данных наружу не публикуется.

## Переменная адреса API

`VITE_API_BASE_URL` используется при сборке frontend. Для Compose значение по умолчанию пустое: браузер отправляет запросы на текущий origin, а Nginx передаёт их backend. Для отдельного адреса API значение можно передать как build argument при сборке frontend. Локальная настройка переменной описана в [документации frontend](frontend.md).

Docker build context настроен в `frontend/.dockerignore`: локальные `node_modules`, собранный `dist`, coverage-отчёты и файлы окружения не копируются в build context.
