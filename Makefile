.PHONY: run build test test-v tidy

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./...

test-v:
	go test -v -race -cover ./...

tidy:
	go mod tidy
