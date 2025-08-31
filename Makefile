.PHONY: build test lint clean benchmark install-tools

# Build targets
build:
	go build -o bin/dhi-nlp ./cmd/dhi-nlp
	go build -o bin/api-server ./cmd/api-server
	go build -o bin/grpc-server ./cmd/grpc-server

# Development targets
test:
	go test -v ./...

test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

benchmark:
	go test -bench=. -benchmem ./...

lint:
	golangci-lint run

# Database targets
migrate-db:
	go run ./cmd/migrate

# Clean targets
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# Install development tools
install-tools:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Quick development setup
dev-setup: install-tools
	go mod download
	go mod verify