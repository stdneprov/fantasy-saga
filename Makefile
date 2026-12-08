.PHONY: build run test clean

build:
	mkdir -p bin
	go build -o bin/fantasy-saga ./cmd/fantasy-saga

run:
	go run ./cmd/fantasy-saga

test:
	go test ./... -v

clean:
	rm -rf bin/