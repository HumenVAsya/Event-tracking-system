LINTER          := golangci-lint
LINTER_TIMEOUT  := 5m
GOCMD           := go
GOTEST_FLAGS    := -v ./...
BINARY_NAME     := event-tracking-system
BUILD_DIR       := bin

ifeq ($(OS),Windows_NT)
  MKDIR := if not exist $(BUILD_DIR) mkdir $(BUILD_DIR)
  RM    := if exist $(BUILD_DIR) rmdir /S /Q $(BUILD_DIR)
else
  MKDIR := mkdir -p $(BUILD_DIR)
  RM    := rm -rf $(BUILD_DIR)
endif

.PHONY: all lint test fmt build clean

all: lint test build

lint:
	@echo "Running linter..."
	@$(LINTER) run --timeout $(LINTER_TIMEOUT)

test:
	@echo "Running tests..."
	@$(GOCMD) mod download
	@$(GOCMD) test $(GOTEST_FLAGS)

fmt:
	@echo "Formatting code..."
	@$(GOCMD) fmt ./...

build:
	@echo "Building binary..."
	@$(MKDIR)
	@go build -o  $(BUILD_DIR)/$(BINARY_NAME) ./cmd/

clean:
	@echo "Cleaning up..."
	@$(RM)

