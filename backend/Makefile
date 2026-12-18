.PHONY: run test sqlc migrate-up migrate-down lint

# Local run needs the infra from ../docker-compose.yml (postgres, redis) and a .env file.
run:
	set -a && . ./.env && set +a && go run ./cmd/api

test:
	go test ./...

sqlc:
	sqlc generate

# Migrations also run automatically on API start (MIGRATE_ON_START=true).
migrate-up:
	migrate -path db/migrations -database "$$DATABASE_URL" up

migrate-down:
	migrate -path db/migrations -database "$$DATABASE_URL" down 1

lint:
	go vet ./...
