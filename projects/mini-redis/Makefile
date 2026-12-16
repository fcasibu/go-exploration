.PHONY: vet fmt build

vet:
	go vet ./...

fmt:
	go tool gofumpt -w -l .

build:
	go build -o ./bin/mini-redis-server ./cmd/server
