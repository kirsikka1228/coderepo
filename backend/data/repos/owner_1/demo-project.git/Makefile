.PHONY: dev build test clean

dev:
	go run main.go

build:
	go build -o bin/server main.go

test:
	go test ./... -v
	node test.js

clean:
	rm -rf bin/
