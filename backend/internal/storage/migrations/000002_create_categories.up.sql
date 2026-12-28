CREATE TABLE categories (
    id   INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE CHECK (name <> '')
) STRICT;

INSERT INTO categories (name)
VALUES ('Продукты'), ('Кафе'), ('Транспорт'), ('Жильё'), ('Здоровье'), ('Развлечения');

-- Категории, которые пользователь вводил вручную.
INSERT OR IGNORE INTO categories (name)
SELECT DISTINCT category FROM expenses ORDER BY category;

-- SQLite не умеет добавлять обязательную ссылку в существующую таблицу, поэтому пересоздаём её.
CREATE TABLE expenses_new (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    amount_minor INTEGER NOT NULL CHECK (amount_minor > 0),
    category_id  INTEGER NOT NULL REFERENCES categories (id),
    spent_on     TEXT    NOT NULL,
    note         TEXT    NOT NULL DEFAULT ''
) STRICT;

INSERT INTO expenses_new (id, amount_minor, category_id, spent_on, note)
SELECT e.id, e.amount_minor, c.id, e.spent_on, e.note
FROM expenses e
JOIN categories c ON c.name = e.category;

DROP TABLE expenses;
ALTER TABLE expenses_new RENAME TO expenses;

CREATE INDEX idx_expenses_spent_on ON expenses (spent_on DESC, id DESC);
CREATE INDEX idx_expenses_category_id ON expenses (category_id);
