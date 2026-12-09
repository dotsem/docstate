[private]
default:
    @just --list

run:
    go run ./cmd/specstate/

build:
    go build -o bin/specstate ./cmd/specstate/

fmt:
    golangci-lint fmt

lint:
    golangci-lint run

test:
    go test ./...