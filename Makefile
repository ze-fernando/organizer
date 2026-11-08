.PHONY: build install test lint

build:
	go build -o organizer ./cmd/organizer

install:
	go install ./cmd/organizer

test:
	go test ./... -cover

lint:
	go vet ./...
