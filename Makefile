.PHONY: build run test clean deps

# Build the binary
build:
	go build -o bin/ai-security-layer ./cmd/server
	go build -o bin/jwt-gen ./cmd/jwt-gen

# Run the server
run:
	go run ./cmd/server

# Run tests
test:
	go test -v ./...

# Run tests with coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html
	rm -f audit.db

# Download dependencies
deps:
	go mod download
	go mod tidy

# Format code
fmt:
	go fmt ./...

# Run linter (requires golangci-lint)
lint:
	golangci-lint run

# Generate JWT token for testing
jwt:
	go run ./cmd/jwt-gen -user=developer -roles=developer -attrs=department=engineering

jwt-admin:
	go run ./cmd/jwt-gen -user=admin -roles=admin -attrs=department=platform

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build -o bin/ai-security-layer-linux-amd64 ./cmd/server
	GOOS=darwin GOARCH=amd64 go build -o bin/ai-security-layer-darwin-amd64 ./cmd/server
	GOOS=windows GOARCH=amd64 go build -o bin/ai-security-layer-windows-amd64.exe ./cmd/server

# Development server with auto-reload (requires air: go install github.com/cosmtrek/air@latest)
dev:
	air

# Initialize development environment
init:
	go mod download
	mkdir -p bin
	mkdir -p logs