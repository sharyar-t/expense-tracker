# Expense Tracker

- `backend/` — HTTP API на Go и база SQLite
- `frontend/` — приложение на Angular

## Запуск

Нужны Go и Node.js (версия указана в `frontend/.nvmrc`).

```bash
cd frontend && npm install && cd ..
make backend    # терминал 1: http://localhost:8080
make frontend   # терминал 2: http://localhost:4200
```

В режиме разработки Angular перенаправляет запросы `/api` на бэкенд
(`frontend/proxy.conf.json`). Проверка: http://localhost:4200/api/health

Адрес бэкенда задаёт переменная `HTTP_ADDR` (по умолчанию `localhost:8080`).
Если меняете его, обновите и `proxy.conf.json`.

Расходы хранятся в `backend/data/expenses.db`; другой путь можно задать в
`DB_PATH`. Файл создаётся при первом запуске, миграции применяются
автоматически. Они лежат в `backend/internal/storage/migrations/`.

## API

| Запрос | Действие |
| --- | --- |
| `GET /api/expenses` | список расходов, сначала новые |
| `POST /api/expenses` | добавить расход |
| `PUT /api/expenses/{id}` | изменить расход (передаются все поля) |
| `DELETE /api/expenses/{id}` | удалить расход |
| `GET /api/categories` | список категорий |
| `POST /api/categories` | добавить категорию |
| `PUT /api/categories/{id}` | переименовать категорию |
| `DELETE /api/categories/{id}` | удалить категорию без расходов |

Суммы передаются целым числом в сотых долях: 12,50 → `"amountMinor": 1250`.
Авторизации нет, поэтому API по умолчанию доступен только с этого компьютера.

## Проверки

```bash
make test
make build
```
