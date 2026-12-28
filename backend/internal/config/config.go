// Package config читает настройки приложения из переменных окружения.
package config

import "os"

const defaultAddr = "localhost:8080"

// Config содержит настройки приложения.
type Config struct {
	// Addr — адрес HTTP-сервера в формате host:port.
	Addr string
}

// Load читает настройки, подставляя значения по умолчанию.
func Load() Config {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = defaultAddr
	}
	return Config{Addr: addr}
}
