[private]
default:
    @just --list

run:
    go run ./cmd/specs/

lint:
    golangci-lint run

test:
    go test ./...