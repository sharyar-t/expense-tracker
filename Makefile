.PHONY: backend frontend build test

backend: ## Запустить API на localhost:8080
	cd backend && go run ./cmd/api

frontend: ## Запустить Angular на localhost:4200
	cd frontend && npm start

build:
	cd backend && go build -o bin/api ./cmd/api
	cd frontend && npm run build

test:
	cd backend && go vet ./... && go test -race ./...
	cd frontend && npm test -- --watch=false
