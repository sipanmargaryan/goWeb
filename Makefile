APP_NAME=goweb

.PHONY: build run down logs restart clean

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
	swag init -g cmd/api/main.go
	
logs:
	docker compose logs -f

clean:
	docker compose down -v

shell:
	docker compose exec app sh

ps:
	docker compose ps

db:
	docker compose exec postgres psql -U postgres -d mydb

air:
	air

test:
	go test ./...

fmt:
	go fmt ./...

tidy:
	go mod tidy