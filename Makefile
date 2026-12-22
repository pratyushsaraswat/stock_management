COMPOSE = docker compose -f deployer/docker-compose.yml

.PHONY: run build test db up down

run:
	go run .

build:
	go build -o bin/stocky .

test:
	go test ./...

db:
	$(COMPOSE) up -d postgres

up:
	$(COMPOSE) up -d --build

down:
	$(COMPOSE) down
