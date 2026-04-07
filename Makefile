.PHONY: build test run clean help demo fmt lint docker-build docker-run

# Build the application
build:
	@echo "Building aggregator..."
	go build -o aggregator .
	@echo "Build successful"

# Run tests
test:
	@echo "Running tests..."
	go test -v -race
	@echo "Tests passed"

# Run with default data
run: build
	@echo "Running aggregator..."
	./aggregator --input ad_data.csv --output ./results
	@echo "Done"

# Clean build artifacts and results
clean:
	@echo "Cleaning up..."
	rm -f aggregator aggregator.exe
	rm -rf results/ demo_results/ demo_data.csv
	@echo "Cleaned"

# Generate demo data and run
demo: build
	@echo "Demo not available on this system"
	@echo "Please use: go run main.go --input your_data.csv --output ./results"

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	@echo "Formatted"

# Lint code
lint:
	@echo "Linting code..."
	go vet ./...
	@echo "Lint passed"

# Docker build
docker-build:
	@echo "Building Docker image..."
	docker build -t ad-aggregator:latest .
	@echo "Docker image built"

# Docker run
docker-run: docker-build
	@echo "Running in Docker..."
	docker run --rm -v $$(pwd):/data ad-aggregator:latest

# Help
help:
	@echo "Available commands:"
	@echo "  make build        - Build aggregator binary"
	@echo "  make test         - Run tests"
	@echo "  make run          - Run aggregator"
	@echo "  make clean        - Clean artifacts"
	@echo "  make fmt          - Format code"
	@echo "  make lint         - Lint code"
	@echo "  make docker-build - Build Docker image"
	@echo "  make docker-run   - Run in Docker"
	@echo "  make help         - Show this help"
