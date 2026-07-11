include .env
export

APP_NAME := go-gin-auth-api
MIGRATIONS_PATH := migrations
DB_URL := $(DB_DSN)

.PHONY: run build test swag migrate-up migrate-down migrate-create docker-build docker-run lint

run: swag
	go run ./cmd/api

build:
	go build -o bin/$(APP_NAME) ./cmd/api

test:
	go test -v -cover ./...

swag:
	swag init -g cmd/api/main.go -o docs

migrate-up:
	migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" up

migrate-down:
	migrate -path $(MIGRATIONS_PATH) -database "$(DB_URL)" down

migrate-create:
	migrate create -ext sql -dir $(MIGRATIONS_PATH) -seq $(name)

docker-build:
	docker build -t $(APP_NAME):latest .

docker-run:
	docker compose up --build

lint:
	golangci-lint run ./...