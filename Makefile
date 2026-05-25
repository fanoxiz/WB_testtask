APP_NAME=trends
CMD=./cmd/$(APP_NAME)

.PHONY: build run test fmt lint check

build:
	go build $(CMD)

run:
	go run $(CMD)

check: 
	gofmt -w .
	go clean -cache -testcache && go test ./...
	golangci-lint run --fix
