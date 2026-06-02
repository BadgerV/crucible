.PHONY: dev test migrate seed lint build docker-up docker-down docker-build

# Backend
dev:
	cd backend && go run ./cmd/server

test:
	cd backend && go test ./... -v

migrate:
	cd backend && go run ./cmd/migrate

seed:
	cd backend && go run ./cmd/seed

lint:
	cd backend && go vet ./...
	cd frontend && npx tsc --noEmit

build:
	cd backend && go build -o server ./cmd/server
	cd frontend && npm run build

# Docker
docker-up:
	docker compose up --build -d

docker-down:
	docker compose down

docker-build:
	docker compose build

# Frontend
frontend-dev:
	cd frontend && npm run dev

frontend-build:
	cd frontend && npm run build

frontend-typecheck:
	cd frontend && npm run typecheck
