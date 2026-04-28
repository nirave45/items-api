.PHONY: run build test lint docker-up docker-down migrate

## run: start the server locally (requires .env)
run:
	go run ./cmd/server

## build: compile the binary
build:
	CGO_ENABLED=0 go build -ldflags="-w -s" -o bin/items-api ./cmd/server

## test: run all unit tests with coverage
test:
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

## lint: run golangci-lint (install separately)
lint:
	golangci-lint run ./...

## docker-up: start all services with docker-compose
docker-up:
	docker-compose up --build -d

## docker-down: stop all services
docker-down:
	docker-compose down -v

## migrate: run SQL migration against local Postgres
migrate:
	psql "postgresql://postgres:postgres@localhost:5432/itemsdb?sslmode=disable" \
		-f migrations/001_create_items_table.sql

## swagger: regenerate Swagger docs (requires swag CLI)
swagger:
	swag init -g cmd/server/main.go -o docs
