GOOSE_DBSTRING ?= "root:root_password@tcp(127.0.0.1:3306)/myapp_db"
GOOSE_MIGRATION_DIR=sql/schema
GOOSE_DRIVER ?= mysql

APP_NAME := server

docker_build:
	docker compose up -d --build
	docker compose ps

docker_stop:
	docker compose

run:
	go run ./cmd/${APP_NAME}/

kill:
	docker compose kill

migrate:
	@GOOSE_DRIVER=$(GOOSE_DRIVER) GOOSE_DBSTRING=${GOOSE_DBSTRING} goose -dir=${GOOSE_MIGRATION_DIR} up-by-one

create_migration:
	@goose -dir=$(GOOSE_MIGRATION_DIR) create $(name) sql

db-up:
	@GOOSE_DRIVER=$(GOOSE_DRIVER) GOOSE_DBSTRING=${GOOSE_DBSTRING} goose -dir=${GOOSE_MIGRATION_DIR} up
db-down:
	@GOOSE_DRIVER=$(GOOSE_DRIVER) GOOSE_DBSTRING=${GOOSE_DBSTRING} goose -dir=${GOOSE_MIGRATION_DIR} down
db-reset:
	@GOOSE_DRIVER=$(GOOSE_DRIVER) GOOSE_DBSTRING=${GOOSE_DBSTRING} goose -dir=${GOOSE_MIGRATION_DIR} reset

sqlgen:
	sqlc generate

swag:
	swag init -g ./cmd/server/main.go -o ./docs/swag


.PHONY: run db-up db-down db-reset docker_build docker_stop kill create_migration swag

.PHONY: air