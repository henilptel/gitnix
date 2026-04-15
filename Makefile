APP_NAME := gitnix

.PHONY: help fmt vet test test-race build run tidy

help:
	@echo "Targets: fmt vet test test-race build run tidy"

fmt:
	gofmt -w .

vet:
	go vet ./...

test:
	go test ./... -coverprofile=coverage.out

test-race:
	go test ./... -race

build:
	go build -o bin/$(APP_NAME) ./cmd/gitnix

run:
	go run ./cmd/gitnix

tidy:
	go mod tidy
