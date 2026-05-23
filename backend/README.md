# Nebesa backend API (Go)

Соответствует `docs/BackendAPISpecification.md`, расширен эндпоинтами для фронтенда: потолки, блог, галерея, загрузка файлов.

## Требования

- Go 1.22+
- PostgreSQL 16, Redis (опционально для rate-limit в будущем)

## Локально (Windows)

1. Запуск инфраструктуры:

```powershell
docker compose up -d postgres redis adminer migrate
```

Порты на хосте: **Postgres 5433**, **Redis 6380** (чтобы не мешать другим проектам на 5432/6379).  
В `backend/.env` должно быть: `DATABASE_URL=...@localhost:5433/...`

Миграции применятся через сервис `migrate`.

2. Конфиг: скопируйте `.env.example` в `.env` и задайте `JWT_SECRET` (минимум 16 символов).

3. После миграций применится сид из `20260115100001_seed.up.sql` (демо-каталог + администратор):

- **Email:** `admin@nebesa.ru`
- **Пароль:** `ChangeMeInProduction!`

Перезапись пароля:

```powershell
$env:DATABASE_URL="postgres://nebesa:nebesa@localhost:5432/nebesa?sslmode=disable"
go run ./cmd/seed -email admin@nebesa.ru -password NewSecurePass
```

4. Запуск API:

```powershell
go run ./cmd/server
```

Базовый URL: `http://localhost:8080/api/v1`. Краткая схема — `docs/openapi/overview.md`.

**CORS:** для витрины и Vite, десктопа **Tauri** (включая origin `https://tauri.localhost`) разрешённые источники задаются в коде. Свой список можно дополнить переменной **`CORS_ALLOWED_ORIGINS`** (через запятую, без пробелов вокруг значения не обязательно — обрезаются).

Файлы сохраняются в `STORAGE_PATH` (по умолчанию `./storage`). Публично: префикс `/files/uploads/...`.

## Docker (полный стек из корня репозитория)

```powershell
docker compose up -d --build
```

После сборки: API `:8080`, Adminer `:8081`.

## Хеш пароля для SQL (утилита)

```powershell
go run ./cmd/genhash/main.go "YourPassword"
```

## Тесты

```powershell
go test ./...
```
