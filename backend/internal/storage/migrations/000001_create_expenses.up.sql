CREATE TABLE expenses (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    amount_minor INTEGER NOT NULL CHECK (amount_minor > 0),
    category     TEXT    NOT NULL CHECK (category <> ''),
    spent_on     TEXT    NOT NULL,
    note         TEXT    NOT NULL DEFAULT ''
) STRICT;

CREATE INDEX idx_expenses_spent_on ON expenses (spent_on DESC, id DESC);
