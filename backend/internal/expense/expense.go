// Package expense описывает расходы, их категории и правила проверки.
package expense

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxAmountMinor = 1_000_000_000_000
	maxNoteLength  = 500
)

var (
	// ErrInvalid означает, что данные расхода не прошли проверку.
	ErrInvalid = errors.New("invalid expense")
	// ErrNotFound означает, что расхода с таким ID нет.
	ErrNotFound = errors.New("expense not found")
)

// Draft содержит данные нового расхода, ещё не сохранённого в базе.
type Draft struct {
	// AmountMinor — сумма в сотых долях валюты: 12,50 хранится как 1250.
	// Целое число исключает ошибки округления.
	AmountMinor int64 `json:"amountMinor"`
	CategoryID  int64 `json:"categoryId"`
	// SpentOn — календарная дата расхода в формате YYYY-MM-DD.
	SpentOn string `json:"spentOn"`
	Note    string `json:"note"`
}

// Expense — сохранённый расход.
type Expense struct {
	ID int64 `json:"id"`
	Draft
}

// Normalize убирает лишние пробелы и проверяет данные.
// Ошибки проверки оборачивают ErrInvalid.
func (d Draft) Normalize() (Draft, error) {
	d.Note = strings.TrimSpace(d.Note)

	if d.AmountMinor <= 0 || d.AmountMinor > maxAmountMinor {
		return Draft{}, fmt.Errorf("%w: amountMinor must be between 1 and %d", ErrInvalid, maxAmountMinor)
	}
	if d.CategoryID <= 0 {
		return Draft{}, fmt.Errorf("%w: categoryId is required", ErrInvalid)
	}
	if _, err := time.Parse(time.DateOnly, d.SpentOn); err != nil {
		return Draft{}, fmt.Errorf("%w: spentOn must be a date in YYYY-MM-DD format", ErrInvalid)
	}
	if utf8.RuneCountInString(d.Note) > maxNoteLength {
		return Draft{}, fmt.Errorf("%w: note must not exceed %d characters", ErrInvalid, maxNoteLength)
	}
	return d, nil
}
