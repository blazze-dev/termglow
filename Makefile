EXE := $(shell go env GOEXE)

.PHONY: build install test deps

build: deps
	go build -o bin/termglow$(EXE) ./cmd/termglow

install: deps
	go install ./cmd/termglow

test: deps
	go test ./...

deps:
	go mod tidy
