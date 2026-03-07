BINARY_NAME=swoosh

build:
	go build -o bin/$(BINARY_NAME) ./cmd/swoosh

run:
	go run ./cmd/swoosh

compile-all:
	GOOS=linux GOARCH=amd64 go build -o bin/$(BINARY_NAME)-linux-amd64 ./cmd/swoosh
	GOOS=darwin GOARCH=amd64 go build -o bin/$(BINARY_NAME)-darwin-amd64 ./cmd/swoosh
	GOOS=darwin GOARCH=arm64 go build -o bin/$(BINARY_NAME)-darwin-arm64 ./cmd/swoosh

clean:
	go clean
	rm -rf bin/
