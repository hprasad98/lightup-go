# Lightup Go SDK Development
.PHONY: build test test-coverage lint fmt vet clean deps examples build-all build-cross docs help hooks pre-commit vuln

# Verify library builds
build:
	go build ./...

# Test
test:
	go test -v ./...

# Test with coverage
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Lint
lint:
	golangci-lint run

# Format code (gofmt + goimports, configured in .golangci.yml)
fmt:
	golangci-lint fmt

# Install git hooks (pre-commit, commit-msg, pre-push)
hooks:
	pre-commit install

# Run every pre-commit hook on all files
pre-commit:
	pre-commit run --all-files

# Check dependencies and the standard library for known vulnerabilities
vuln:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

# Vet code
vet:
	go vet ./...

# Generate documentation
docs:
	@echo "Starting documentation server..."
	@echo "Visit http://localhost:6060/pkg/github.com/hprasad98/lightup-go/"
	godoc -http=:6060

# Clean build artifacts (platform-specific)
clean:
ifeq ($(OS),Windows_NT)
	-@if exist bin rmdir /s /q bin >nul 2>&1
	-@if exist coverage.out del /q coverage.out >nul 2>&1
	-@if exist coverage.html del /q coverage.html >nul 2>&1
	-@for /r . %%i in (*.exe) do @del "%%i" >nul 2>&1
	-@for /r examples %%i in (*.exe) do @del "%%i" >nul 2>&1
else
	-@rm -rf bin/ 2>/dev/null || true
	-@rm -f coverage.out coverage.html 2>/dev/null || true
	-@find . -name "*.exe" -delete 2>/dev/null || true
	-@find . -name "*.so" -delete 2>/dev/null || true
	-@find . -name "*.dylib" -delete 2>/dev/null || true
	-@find . -name "*.dll" -delete 2>/dev/null || true
	-@find . -maxdepth 1 -name "basic_usage" -type f -executable -delete 2>/dev/null || true
	-@find . -maxdepth 1 -name "complete_usage" -type f -executable -delete 2>/dev/null || true
	-@find . -maxdepth 1 -name "datasources" -type f -executable -delete 2>/dev/null || true
	-@find . -maxdepth 1 -name "workspace_crud" -type f -executable -delete 2>/dev/null || true
	-@find examples/ -name "main" -type f -executable -delete 2>/dev/null || true
endif

# Install dependencies
deps:
	go mod download
	go mod tidy

# Build examples to verify they compile
examples:
	@echo "Building examples..."
ifeq ($(OS),Windows_NT)
	-@if exist examples\app_users go build ./examples/app_users
	-@if exist examples\column_profiling go build ./examples/column_profiling
	-@if exist examples\trigger_status go build ./examples/trigger_status
	-@if exist examples\basic_usage go build ./examples/basic_usage
	-@if exist examples\complete_usage go build ./examples/complete_usage
	-@if exist examples\datasources go build ./examples/datasources
	-@if exist examples\metrics go build ./examples/metrics
	-@if exist examples\workspace_crud go build ./examples/workspace_crud
else
	-@if [ -d "examples/app_users" ]; then go build ./examples/app_users; fi
	-@if [ -d "examples/column_profiling" ]; then go build ./examples/column_profiling; fi
	-@if [ -d "examples/trigger_status" ]; then go build ./examples/trigger_status; fi
	-@if [ -d "examples/basic_usage" ]; then go build ./examples/basic_usage; fi
	-@if [ -d "examples/complete_usage" ]; then go build ./examples/complete_usage; fi
	-@if [ -d "examples/datasources" ]; then go build ./examples/datasources; fi
	-@if [ -d "examples/metrics" ]; then go build ./examples/metrics; fi
	-@if [ -d "examples/workspace_crud" ]; then go build ./examples/workspace_crud; fi
endif
	@echo "All available examples built successfully!"

# Cross-platform builds using build scripts
build-all: clean build-cross

build-cross:
	@echo "Building for all platforms..."
ifeq ($(OS),Windows_NT)
	@powershell -ExecutionPolicy Bypass -File scripts/build.ps1
else
	@bash scripts/build.sh
endif

# Show available targets
help:
	@echo "Available targets:"
	@echo "  build        - Verify library builds"
	@echo "  test         - Run tests"
	@echo "  test-coverage - Run tests with coverage"
	@echo "  lint         - Run linter"
	@echo "  fmt          - Format code"
	@echo "  hooks        - Install git hooks"
	@echo "  pre-commit   - Run all pre-commit hooks"
	@echo "  vet          - Run go vet"
	@echo "  vuln         - Check for known vulnerabilities (govulncheck)"
	@echo "  examples     - Build examples"
	@echo "  deps         - Download dependencies"
	@echo "  docs         - Start documentation server"
	@echo "  clean        - Clean build artifacts"
	@echo "  help         - Show this help"
	@echo "  build-all    - Build for all platforms"
	@echo "  build-cross  - Cross-platform builds"
