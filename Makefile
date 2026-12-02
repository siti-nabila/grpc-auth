APP_NAME=grpc-auth-service
BIN_DIR=bin

.PHONY: all build run clean

all:
	@$(MAKE) clean
	@$(MAKE) run

build:
	@echo "🚧 Building $(APP_NAME)..."
	@mkdir -p "$(BIN_DIR)"
	go build -o "$(BIN_DIR)/$(APP_NAME)" ./cmd

run: build
	@echo "🚀 Running $(APP_NAME)..."
	"./$(BIN_DIR)/$(APP_NAME)"

clean:
	@echo "🧹 Cleaning build..."
	rm -f "$(BIN_DIR)/$(APP_NAME)"
