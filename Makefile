-include .env
APP_NAME=goweb
DB_URL=postgres://$(DB_USER):$(DB_PASS)@localhost:$(DB_PORT)/$(DB_NAME)?sslmode=disable

.PHONY: build run up down restart swagger logs clean shell ps db air test fmt tidy migrate-create migrate-up migrate-down migrate-down-all migrate-version migrate-force

build:
	docker compose build

run:
	docker compose up

up:
	docker compose up -d

down:
	docker compose down

restart:
	docker compose down
	docker compose up -d

swagger:
	swag init -g cmd/api/main.go --parseDependency --parseInternal
	
logs:
	docker compose logs -f

clean:
	docker compose down -v

shell:
	docker compose exec app sh

ps:
	docker compose ps

db:
	docker compose exec postgres psql -U $(DB_USER) -d $(DB_NAME)

air:
	air

test:
	go test ./...

fmt:
	go fmt ./...

tidy:
	go mod tidy


# =========================
# Migrations
# =========================

migrate-create:
	migrate create -ext sql -dir migrations -seq $(name)

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down 1

migrate-down-all:
	migrate -path migrations -database "$(DB_URL)" down -all

migrate-version:
	migrate -path migrations -database "$(DB_URL)" version

migrate-force:
	migrate -path migrations -database "$(DB_URL)" force $(version)
