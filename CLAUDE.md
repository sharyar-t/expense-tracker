# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Личный учёт расходов: HTTP API на Go с SQLite (`backend/`) и приложение на Angular 22 (`frontend/`). Интерфейс, комментарии в коде и README — на русском; сообщения об ошибках API, логи, имена тестов и коммиты — на английском.

Правила для Angular-кода лежат в `frontend/CLAUDE.md`.

## Команды

Из корня:

```bash
make backend    # API на localhost:8080
make frontend   # Angular на localhost:4200, /api проксируется на бэкенд
make test       # go vet, go test -race и тесты Angular
make build
```

Перед первым запуском фронтенда: `cd frontend && npm install`. Версия Node.js указана в `.nvmrc`.

Один тест:

```bash
cd backend && go test ./internal/httpapi -run 'TestHandler/create$' -v
cd frontend && npm test -- --watch=false --include='**/expenses.spec.ts' --filter='adds an expense'
```

Форматирование: `gofmt -w .` в `backend/`, `npx prettier --write src` в `frontend/`. Линтеры не настроены.

Настройки бэкенда — переменные окружения `HTTP_ADDR` (по умолчанию `localhost:8080`) и `DB_PATH` (`data/expenses.db` относительно рабочей папки процесса). При смене адреса обновите `frontend/proxy.conf.json`. Для ручных проверок задавайте временный `DB_PATH`, чтобы не трогать данные пользователя.

## Архитектура

Поток данных: `ExpenseForm` / `Expenses` → `ExpensesData` → `/api/expenses` → `httpapi` → `expense.Draft.Normalize` → `storage.Store` → SQLite.

**Бэкенд.** `internal/expense` содержит модель, правила проверки и ошибки `ErrInvalid` / `ErrNotFound` и не зависит от других пакетов. `httpapi` объявляет нужный ему интерфейс `Store`, `storage` его реализует, а `cmd/api` связывает их вручную, без DI-библиотек. Тесты `httpapi` используют поддельное хранилище, тесты `storage` — настоящую SQLite во временной папке.

**Фронтенд.** Экраны лежат в `src/app/features/<имя>/` и подключаются лениво в `app.routes.ts`. `ExpensesData` владеет состоянием: список загружает `httpResource`, а после каждого изменения он перезапрашивается с сервера.

## Важные договорённости

- **Суммы** везде — целое число в сотых долях (`amountMinor`, `amount_minor`): 12,50 → 1250. В десятичный вид они переводятся только в `expense-format.ts`. Валюта в приложении одна и нигде не хранится.
- **Дата расхода** — календарная строка `YYYY-MM-DD` без времени и часового пояса. Не пропускайте её через местное время.
- **Проверки продублированы** в `internal/expense/expense.go` и в форме `expense-form.ts`: меняйте их вместе. То же касается типов `Expense` / `Draft` и `expense.model.ts`.
- **Категории** — отдельная таблица, расход хранит `categoryId`. API расходов не отдаёт название: его подставляет `Expenses` из `CategoriesData`. Удалить категорию с расходами нельзя (409), уникальность названий без учёта регистра проверяется в Go, потому что SQLite не знает регистра кириллицы.
- **JSON API строгий:** неизвестные поля в `POST` и `PUT` отклоняются, поэтому новое поле сначала нужно добавить на бэкенде.
- **Миграции** (`internal/storage/migrations/`, golang-migrate) встроены в бинарник и применяются при запуске. Уже применённые файлы не меняйте, добавляйте следующую пару `NNNNNN_*.up.sql` / `.down.sql`.
- **SQLite работает через одно соединение** (`SetMaxOpenConns(1)`): запрос к базе, сделанный при незакрытых `rows` или открытой транзакции в обход неё, зависнет.
- **Авторизации нет.** Защита — адрес `localhost` по умолчанию и `CrossOriginProtection`, которая отклоняет изменяющие запросы с чужих сайтов.

## Скиллы

Скиллы для Go и Angular лежат в `.claude/skills/` и зафиксированы в `skills-lock.json`. Добавляйте новые с флагом `-a claude-code`, иначе CLI положит файлы в `.agents/` и создаст ссылки.
