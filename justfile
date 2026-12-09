[private]
default:
    @just --list

run:
    go run ./cmd/specs/

build:
    go build -o bin/specs ./cmd/specs/

fmt:
    golangci-lint fmt

lint:
    golangci-lint run

test:
    go test ./...