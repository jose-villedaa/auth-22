include .env
export

.PHONY: sqlc migrate-up migrate-down migrate-status migrate-create db-reset swagger up down wait-db dev

up:
	docker compose up -d

down:
	docker compose down

wait-db:
	@until docker compose exec -T postgres pg_isready -U postgres > /dev/null 2>&1; do sleep 1; done

dev: up wait-db migrate-up
	go run ./cmd/server

sqlc:
	sqlc generate -f config/sqlc.yaml

migrate-up:
	goose -dir migrations postgres "$(DATABASE_URL)" up

migrate-down:
	goose -dir migrations postgres "$(DATABASE_URL)" down

migrate-status:
	goose -dir migrations postgres "$(DATABASE_URL)" status

migrate-create:
	@test -n "$(name)" || (echo "usage: make migrate-create name=create_foo"; exit 1)
	goose -dir migrations create $(name) sql

db-reset: migrate-down migrate-up sqlc

swagger:
	swag init -g cmd/server/main.go -o internal/adapter/http/docs
