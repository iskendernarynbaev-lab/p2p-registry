GOOSE ?= goose
MIGRATIONS_DIR ?= ./migrations
SWAG ?= swag
COMPOSE ?= docker-compose
COMPOSE_FILE ?= build/docker-compose.yml

.PHONY: migrate-up migrate-down migrate-status swagger-gen docker-up docker-down docker-logs

migrate-up:
	@test -n "$(DATABASE_URL)" || (echo "DATABASE_URL is required" && exit 1)
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" up

migrate-down:
	@test -n "$(DATABASE_URL)" || (echo "DATABASE_URL is required" && exit 1)
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" down

migrate-status:
	@test -n "$(DATABASE_URL)" || (echo "DATABASE_URL is required" && exit 1)
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" status

swagger-gen:
	@command -v $(SWAG) >/dev/null 2>&1 || (echo "swag is not installed. Run: go install github.com/swaggo/swag/cmd/swag@latest" && exit 1)
	$(SWAG) init -g ./cmd/p2p-registry/main.go -o ./docs --parseInternal

docker-up:
	$(COMPOSE) -f $(COMPOSE_FILE) up --build

docker-down:
	$(COMPOSE) -f $(COMPOSE_FILE) down

docker-logs:
	$(COMPOSE) -f $(COMPOSE_FILE) logs -f
