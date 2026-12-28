# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Личный учёт расходов: HTTP API на Go с SQLite (`backend/`) и приложение на Angular 22 (`frontend/`).

Здесь только общие правила. Перед работой с одной из частей прочитайте её файл:

- `backend/CLAUDE.md` — команды, пакеты, база данных и миграции;
- `frontend/CLAUDE.md` — команды, структура приложения и правила Angular.

## Язык

Интерфейс, комментарии в коде и README — на русском; сообщения об ошибках API, логи, имена тестов и коммиты — на английском.

## Команды

Из корня:

```bash
make backend    # API на localhost:8080
make frontend   # Angular на localhost:4200, /api проксируется на бэкенд
make test       # go vet, go test -race и тесты Angular
make build
```

## Поток данных

`ExpenseForm` / `Expenses` → `ExpensesData` → `/api/expenses` → `httpapi` → `expense.Draft.Normalize` → `storage.Store` → SQLite.

## Договорённости между частями

- **Суммы** везде — целое число в сотых долях (`amountMinor`, `amount_minor`): 12,50 → 1250. Валюта в приложении одна и нигде не хранится.
- **Дата расхода** — календарная строка `YYYY-MM-DD` без времени и часового пояса. Не пропускайте её через местное время.
- **Типы и проверки продублированы**, меняйте их вместе:
  - расходы: `backend/internal/expense/expense.go` ↔ `expense.model.ts` и `expense-form.ts`;
  - категории: `backend/internal/expense/category.go` ↔ `category.model.ts` и `category-form.ts`.
- **JSON API строгий:** неизвестные поля в `POST` и `PUT` отклоняются, поэтому новое поле сначала нужно добавить на бэкенде.
- **Категории** — отдельная сущность, расход хранит только `categoryId`. API расходов не отдаёт название: его подставляет фронтенд. Удалить категорию с расходами или создать дубликат названия нельзя (409).
- **Адрес бэкенда** задан в двух местах: при смене `HTTP_ADDR` обновите `frontend/proxy.conf.json`.
- **Авторизации нет**, поэтому API по умолчанию слушает только `localhost`.

## Скиллы

Скиллы для Go и Angular лежат в `.claude/skills/` и зафиксированы в `skills-lock.json`. Добавляйте новые с флагом `-a claude-code`, иначе CLI положит файлы в `.agents/` и создаст ссылки.
