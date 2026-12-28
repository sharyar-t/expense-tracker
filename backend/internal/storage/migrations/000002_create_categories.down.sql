CREATE TABLE expenses_old (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    amount_minor INTEGER NOT NULL CHECK (amount_minor > 0),
    category     TEXT    NOT NULL CHECK (category <> ''),
    spent_on     TEXT    NOT NULL,
    note         TEXT    NOT NULL DEFAULT ''
) STRICT;

INSERT INTO expenses_old (id, amount_minor, category, spent_on, note)
SELECT e.id, e.amount_minor, c.name, e.spent_on, e.note
FROM expenses e
JOIN categories c ON c.id = e.category_id;

DROP TABLE expenses;
DROP TABLE categories;
ALTER TABLE expenses_old RENAME TO expenses;

CREATE INDEX idx_expenses_spent_on ON expenses (spent_on DESC, id DESC);
