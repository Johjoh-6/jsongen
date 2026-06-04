.PHONY: all build test lint clean

all: build

build:
	go build -o bin/jsongen ./cmd/cli

test:
	go test -v -race ./...

lint:
	go fmt ./...
	staticcheck ./...

sec:
	gosec ./...

clean:
	rm -rf bin/
