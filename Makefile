.PHONY: run build swag fmt lint

# Run the Go application
run:
	go run cmd/api/main.go

# Build the Go application into a binary
build:
	go build -o bin/api cmd/api/main.go

# Regenerate Swagger documentation
swag:
	~/go/bin/swag init -g cmd/api/main.go

# Format all Go code
fmt:
	go fmt ./...

# Run code linters (requires golangci-lint)
lint:
	golangci-lint run
