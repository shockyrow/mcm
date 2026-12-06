BINARY_NAME := mcm
COMPOSE_RUN := UID=$(shell id -u) GID=$(shell id -g) docker compose run --rm dev

.PHONY: build run test tidy shell clean

# Compile the mcm binary to your host directory.
build:
	$(COMPOSE_RUN) go build -trimpath -o $(BINARY_NAME) ./cmd/mcm

# Build and run the compiled binary locally on your host.
run: build
	./$(BINARY_NAME)

# Run all Go tests inside the container.
test:
	$(COMPOSE_RUN) go test -v ./...

# Download/clean up dependencies in go.mod and go.sum.
tidy:
	$(COMPOSE_RUN) go mod tidy

# Drop into an interactive bash shell inside the Go container.
shell:
	$(COMPOSE_RUN) bash

# Remove the compiled binary from your host.
clean:
	rm -f $(BINARY_NAME)
