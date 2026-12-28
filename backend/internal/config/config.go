// Package config читает настройки приложения из переменных окружения.
package config

import (
	"cmp"
	"os"
)

// Config содержит настройки приложения.
type Config struct {
	// Addr — адрес HTTP-сервера в формате host:port.
	Addr string
	// DBPath — путь к файлу базы SQLite.
	DBPath string
}

// Load читает настройки, подставляя значения по умолчанию.
func Load() Config {
	return Config{
		Addr:   cmp.Or(os.Getenv("HTTP_ADDR"), "localhost:8080"),
		DBPath: cmp.Or(os.Getenv("DB_PATH"), "data/expenses.db"),
	}
}
