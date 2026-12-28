# Expense Tracker

- `backend/` — HTTP API на Go (стандартная библиотека)
- `frontend/` — приложение на Angular

## Запуск

Нужны Go и Node.js (версия указана в `.nvmrc`).

```bash
cd frontend && npm install && cd ..
make backend    # терминал 1: http://localhost:8080
make frontend   # терминал 2: http://localhost:4200
```

В режиме разработки Angular перенаправляет запросы `/api` на бэкенд
(`frontend/proxy.conf.json`). Проверка: http://localhost:4200/api/health

Адрес бэкенда задаёт переменная `HTTP_ADDR` (по умолчанию `localhost:8080`).
Если меняете его, обновите и `proxy.conf.json`.

## Проверки

```bash
make test
make build
```
