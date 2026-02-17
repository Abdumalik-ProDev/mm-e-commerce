APP_NAME=go-commerce

.PHONY: run build test migrate-up migrate-down lint swagger

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./...

migrate-up:
	./scripts/migrate-up.sh

migrate-down:
	./scripts/migrate-down.sh

lint:
	go test ./...

swagger:
	swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal
