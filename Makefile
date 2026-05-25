APP_NAME=trends
CMD=./cmd/$(APP_NAME)
COMPOSE_FILE=deployments/docker-compose.yml
KAFKA_BROKERS?=localhost:29092
KAFKA_TOPIC?=search.events
PRODUCER_COUNT?=200
PRODUCER_INTERVAL?=20ms

.PHONY: build run fmt test lint check up down seed

build:
	go build $(CMD)

run:
	go run $(CMD)

fmt:
	gofmt -w .

test:
	go clean -cache -testcache && go test ./...

lint:
	golangci-lint run --fix

check: fmt test lint

up:
	docker compose -f $(COMPOSE_FILE) up -d --build

down:
	docker compose -f $(COMPOSE_FILE) down

seed:
	KAFKA_BROKERS=$(KAFKA_BROKERS) KAFKA_TOPIC=$(KAFKA_TOPIC) \
		go run ./scripts/producer -count $(PRODUCER_COUNT) -interval $(PRODUCER_INTERVAL)
