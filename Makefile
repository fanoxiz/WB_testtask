APP_NAME=trends
CMD=./cmd/$(APP_NAME)

.PHONY: build run test fmt

build:
	go build $(CMD)

run:
	go run $(CMD)

test:
	go test ./...

fmt:
	gofmt -w .
