APP_NAME=trends
CMD=./cmd/$(APP_NAME)
COMPOSE_FILE=deployments/docker-compose.yml
KAFKA_BROKERS?=localhost:29092
KAFKA_TOPIC?=search.events
PRODUCER_COUNT?=200
PRODUCER_INTERVAL?=20ms
BENCH_REGEX?=BenchmarkAggregatorAddParallel|BenchmarkAggregatorComputeTop|BenchmarkRefresherStoreSnapshot|BenchmarkTopHandler|BenchmarkConsumerHandleMessage

.PHONY: build run check up down seed bench load

up:
	docker compose -f $(COMPOSE_FILE) up -d --build

down:
	docker compose -f $(COMPOSE_FILE) down

check:
	gofmt -w .
	go clean -cache -testcache && go test ./...
	golangci-lint run --fix

seed:
	KAFKA_BROKERS=$(KAFKA_BROKERS) KAFKA_TOPIC=$(KAFKA_TOPIC) \
		go run ./scripts/producer -count $(PRODUCER_COUNT) -interval $(PRODUCER_INTERVAL)

bench:
	go test ./... -run=^$$ -bench="$(BENCH_REGEX)" -benchmem -count=1

load:
	go test ./internal/api -run=^$$ -bench=BenchmarkTopHandlerHTTP -benchmem -count=1
