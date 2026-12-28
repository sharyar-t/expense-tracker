.PHONY: backend frontend build test check-node

# Останавливает команды фронтенда, если версия Node.js не та, что в frontend/.nvmrc.
check-node:
	@want=$$(cat frontend/.nvmrc); have=$$(node --version 2>/dev/null || echo "не найдена"); \
	if [ "$$have" != "$$want" ]; then \
		echo "Нужна Node.js $$want, сейчас: $$have. Выполните: cd frontend && nvm install && cd .." >&2; \
		exit 1; \
	fi

backend: ## Запустить API на localhost:8080
	cd backend && go run ./cmd/api

frontend: check-node ## Запустить Angular на localhost:4200
	cd frontend && npm start

build: check-node
	cd backend && go build -o bin/api ./cmd/api
	cd frontend && npm run build

test: check-node
	cd backend && go vet ./... && go test -race ./...
	cd frontend && npm test -- --watch=false
