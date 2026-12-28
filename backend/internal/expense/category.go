package expense

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const maxCategoryNameLength = 50

var (
	// ErrCategoryNotFound означает, что категории с таким ID нет.
	ErrCategoryNotFound = errors.New("category not found")
	// ErrCategoryExists означает, что категория с таким названием уже есть.
	ErrCategoryExists = errors.New("category already exists")
	// ErrCategoryInUse означает, что к категории относятся расходы.
	ErrCategoryInUse = errors.New("category is used by expenses")
)

// Category — категория расходов.
type Category struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// NormalizeCategoryName убирает лишние пробелы и проверяет название.
// Ошибки проверки оборачивают ErrInvalid.
func NormalizeCategoryName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > maxCategoryNameLength {
		return "", fmt.Errorf("%w: category name must contain 1 to %d characters", ErrInvalid, maxCategoryNameLength)
	}
	return name, nil
}
