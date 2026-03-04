.PHONY: generate build run clean docker-up docker-down migrate-up migrate-down

# Generate code from OpenAPI spec
generate:
	@echo "Generating code from OpenAPI specification..."
	@mkdir -p internal/generated
	@go install github.com/deepmap/oapi-codegen/cmd/oapi-codegen@latest
	@oapi-codegen -package generated -generate types,chi-server,spec src/main/resources/openapi/marketplace-api.yaml > internal/generated/api.gen.go
	@echo "Code generation completed!"

# Build the application
build: generate
	@echo "Building application..."
	@go build -o bin/marketplace cmd/server/main.go
	@echo "Build completed!"

# Run the application
run: build
	@echo "Starting application..."
	@./bin/marketplace

# Clean generated files and build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf internal/generated bin
	@echo "Clean completed!"

# Start Docker containers
docker-up:
	@echo "Starting Docker containers..."
	@docker-compose up -d
	@echo "Docker containers started!"

# Stop Docker containers
docker-down:
	@echo "Stopping Docker containers..."
	@docker-compose down
	@echo "Docker containers stopped!"

# Run migrations up
migrate-up:
	@echo "Running migrations..."
	@goose -dir migrations postgres "postgresql://marketplace:marketplace@localhost:5432/marketplace?sslmode=disable" up
	@echo "Migrations completed!"

# Run migrations down
migrate-down:
	@echo "Rolling back migrations..."
	@goose -dir migrations postgres "postgresql://marketplace:marketplace@localhost:5432/marketplace?sslmode=disable" down
	@echo "Rollback completed!"

# Full setup: start docker, generate code, run migrations, build
setup: docker-up
	@sleep 3
	@$(MAKE) generate
	@$(MAKE) migrate-up
	@$(MAKE) build
	@echo "Setup completed! Run 'make run' to start the application."
