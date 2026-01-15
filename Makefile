.PHONY: build test clean install lint vet

# Build the wreckit binary
build:
	go build -o wreckit ./cmd/wreckit

# Install the wreckit binary to $GOPATH/bin
install:
	go install ./cmd/wreckit

# Run all tests
test:
	go test ./... -v

# Run tests with coverage
test-coverage:
	go test ./... -cover

# Clean build artifacts
clean:
	rm -f wreckit
	go clean ./...

# Run go vet
vet:
	go vet ./...

# Run linter (requires golangci-lint)
lint:
	golangci-lint run

# Format code
fmt:
	go fmt ./...

# Run all quality checks
check: fmt vet test

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build -o wreckit-linux-amd64 ./cmd/wreckit
	GOOS=darwin GOARCH=amd64 go build -o wreckit-darwin-amd64 ./cmd/wreckit
	GOOS=darwin GOARCH=arm64 go build -o wreckit-darwin-arm64 ./cmd/wreckit

# Run with example flags
run-example: build
	./wreckit --help
