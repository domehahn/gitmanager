BINARY_NAME=gitmgr
MAIN_PATH=./cmd

help:
	@echo "Gitmgr - Git & Repository Management CLI"
	@echo ""
	@echo "Available commands:"
	@echo "  make build        Build gitmgr binary"
	@echo "  make install      Build and install to /usr/local/bin"
	@echo "  make dev-install  Build and install to current directory"
	@echo "  make test         Run tests"
	@echo "  make fmt          Format code"
	@echo "  make lint         Run linter"
	@echo "  make clean        Remove build artifacts"
	@echo "  make run          Build and show examples"

build:
	@echo "Building $(BINARY_NAME)..."
	@go build -o $(BINARY_NAME) $(MAIN_PATH)
	@echo "✅ Build complete: ./$(BINARY_NAME)"

install: build
	@echo "Installing to /usr/local/bin..."
	@sudo mkdir -p /usr/local/bin
	@sudo mv $(BINARY_NAME) /usr/local/bin/$(BINARY_NAME)
	@sudo chmod +x /usr/local/bin/$(BINARY_NAME)
	@echo "✅ Installed: /usr/local/bin/$(BINARY_NAME)"
	@which gitmgr

dev-install: build
	@echo "Installing to current directory..."
	@chmod +x $(BINARY_NAME)
	@echo "✅ Ready to use: ./$(BINARY_NAME)"

test:
	@echo "Running tests..."
	@go test -v ./...

fmt:
	@echo "Formatting code..."
	@go fmt ./...
	@echo "✅ Code formatted"

lint:
	@echo "Running linter..."
	@golangci-lint run ./...

clean:
	@echo "Cleaning up..."
	@rm -f $(BINARY_NAME)
	@go clean
	@echo "✅ Clean complete"

run: build
	@echo ""
	@echo "Gitmgr usage examples:"
	@echo ""
	@echo "📝 Sync (commit & push):"
	@echo "  ./$(BINARY_NAME) \"fix typo\""
	@echo "  ./$(BINARY_NAME) sync \"add feature\" my-feature"
	@echo "  ./$(BINARY_NAME) \"ready\" my-branch -pr"
	@echo "  ./$(BINARY_NAME) \"WIP\" my-branch -pr -draft"
	@echo ""
	@echo "🗑️  Delete:"
	@echo "  ./$(BINARY_NAME) delete -current"
	@echo "  ./$(BINARY_NAME) delete -current -local -confirm"
	@echo "  ./$(BINARY_NAME) delete -owner my-org -repo my-repo"

