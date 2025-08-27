APP=go-monitor-multidb-starter
BIN=./bin/$(APP)


.PHONY: tidy build run test


tidy:
go mod tidy


build: tidy
mkdir -p bin
go build -o $(BIN) ./cmd/server


run:
ENVIRONMENT=dev go run ./cmd/server


test:
go test ./...