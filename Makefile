BIN_DIR := bin

.DEFAULT_GOAL := build

.PHONY: run-room run-user run-gateway \
        infra-up infra-down infra-logs \
        build test tidy clean

# ==============================
# Infrastructure
# ==============================

infra-up:
	docker compose --env-file .env \
		-f deploy/compose/mysql.yaml up -d

infra-down:
	docker compose --env-file .env \
		-f deploy/compose/mysql.yaml down

infra-logs:
	docker compose --env-file .env \
		-f deploy/compose/mysql.yaml logs -f

# ==============================
# Run Services
# ==============================

run-room:
	go run ./app/room

run-user:
	go run ./app/user

run-gateway:
	go run ./app/gateway

# ==============================
# Build & Test
# ==============================

build:
	mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/room ./app/room
	go build -o $(BIN_DIR)/user ./app/user
	go build -o $(BIN_DIR)/gateway ./app/gateway

test:
	go test ./...

tidy:
	go mod tidy

clean:
	rm -rf $(BIN_DIR)