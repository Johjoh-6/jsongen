.PHONY: all install build test lint clean

all: build

install:
	mkdir -p ~/bin
	go build -o ~/bin/jsongen ./cmd/cli
	@echo "✅ jsongen installed to ~/bin"
	@echo "Add this to your shell config:"
	@echo "  export PATH=\$HOME/bin:\$PATH"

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
