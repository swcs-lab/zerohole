.PHONY: all build run dev test vet

all:
	cd web && npm install && npm run build
	CGO_ENABLED=0 go build -o bin/server .

build: all

run: build
	CGO_ENABLED=0 ./bin/server

dev:
	.agents/scripts/dev.sh

test:
	go test ./...
	cd web && npm test

vet:
	test -z "$$(gofmt -l .)" && go vet ./...
