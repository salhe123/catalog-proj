.PHONY: all generate build run test test-unit test-e2e migrate emulator-up emulator-down clean

SPANNER_PROJECT ?= test-project
SPANNER_INSTANCE ?= test-instance
SPANNER_DATABASE ?= catalog

# Start Spanner emulator
emulator-up:
	docker-compose up -d

# Stop Spanner emulator
emulator-down:
	docker-compose down

# Create instance and database on emulator
migrate:
	@echo "Creating Spanner instance..."
	gcloud spanner instances create $(SPANNER_INSTANCE) \
		--config=emulator-config \
		--description="Test Instance" \
		--nodes=1 || true
	@echo "Creating Spanner database..."
	gcloud spanner databases create $(SPANNER_DATABASE) \
		--instance=$(SPANNER_INSTANCE) \
		--ddl-file=migrations/001_initial_schema.sql || true

# Generate protobuf code
generate:
	buf generate

# Build the server
build: generate
	go build -o bin/server ./cmd/server

# Run the server
run: build
	SPANNER_EMULATOR_HOST=localhost:9010 \
	SPANNER_PROJECT=$(SPANNER_PROJECT) \
	SPANNER_INSTANCE=$(SPANNER_INSTANCE) \
	SPANNER_DATABASE=$(SPANNER_DATABASE) \
	./bin/server

# Run all tests
test: test-unit test-e2e

# Run unit tests (domain layer)
test-unit:
	go test ./internal/app/product/domain/... -v

# Run E2E tests
test-e2e:
	SPANNER_EMULATOR_HOST=localhost:9010 \
	SPANNER_PROJECT=$(SPANNER_PROJECT) \
	SPANNER_INSTANCE=$(SPANNER_INSTANCE) \
	SPANNER_DATABASE=$(SPANNER_DATABASE) \
	go test ./tests/e2e/... -v -count=1

# Tidy up go modules
tidy:
	go mod tidy
	cd commitplan && go mod tidy

# Clean build artifacts
clean:
	rm -rf bin/ gen/

all: generate build test
