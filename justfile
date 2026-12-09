[private]
default:
    @just --list

run:
    go run ./cmd/specs/

lint:
    golang-ci-lint run

test:
    go test ./...