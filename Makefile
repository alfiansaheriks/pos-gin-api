.PHONY: run build test clean migrate

run:
	go run cmd/server/main.go

build:
	go build -o bin/server cmd/server/main.go

test:
	go test -v ./...

clean:
	rm -rf bin/

tidy:
	go mod tidy

fmt:
	go fmt ./...

lint:
	golangci-lint run

dev:
	air
