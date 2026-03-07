# Makefile for Riven Extractor
# Automatically mounts Riven.iso before running tests

# OS Detection
UNAME_S := $(shell uname -s 2>/dev/null || echo "Unknown")
ifeq ($(UNAME_S),Linux)
	IS_LINUX := 1
	IS_MACOS := 0
else ifeq ($(UNAME_S),Darwin)
	IS_LINUX := 0
	IS_MACOS := 1
else
	IS_LINUX := 0
	IS_MACOS := 0
endif

# Configuration
MOUNT_POINT := /tmp/riven_mount
ifeq ($(IS_LINUX),1)
	MOUNT_CMD := sudo mount -o loop,ro "$(RIVEN_ISO_PATH)" "$(MOUNT_POINT)"
	UNMOUNT_CMD := sudo umount "$(MOUNT_POINT)"
	CHECK_MOUNT_CMD := mount | grep -q "$(MOUNT_POINT)"
	MKDIR_CMD := mkdir -p $(MOUNT_POINT)
	RMDIR_CMD := rmdir "$(MOUNT_POINT)" 2>/dev/null || true
else ifeq ($(IS_MACOS),1)
	MOUNT_CMD := hdiutil attach "$(RIVEN_ISO_PATH)" -mountpoint "$(MOUNT_POINT)" -readonly
	UNMOUNT_CMD := hdiutil detach "$(MOUNT_POINT)"
	CHECK_MOUNT_CMD := mount | grep -q "$(MOUNT_POINT)"
	MKDIR_CMD := mkdir -p $(MOUNT_POINT)
	RMDIR_CMD := rmdir "$(MOUNT_POINT)" 2>/dev/null || true
else
	MOUNT_CMD := echo "Please mount Riven.iso manually"
	UNMOUNT_CMD := echo "Please unmount Riven.iso manually"
	CHECK_MOUNT_CMD := echo "Please check mount manually"
	MKDIR_CMD := mkdir -p $(MOUNT_POINT)
	RMDIR_CMD := rmdir "$(MOUNT_POINT)" 2>/dev/null || true
endif

# Default target
.PHONY: all
all: test

# Show help
.PHONY: help
help:
	@echo "=== Riven Extractor Makefile Help ==="
	@echo "Available targets:"
	@echo "  check-deps  - Check required tools are installed (auto-installs if missing)"
	@echo "  test        - Run full tests (may take 30+ minutes)"
	@echo "  clean       - Clean build artifacts and test files"
	@echo "  diffs       - Generate diffs (extracts assets/cards/HTML if needed)"
	@echo "  cyclo       - Show top cyclomatic complexity functions"
	@echo ""
	@echo "Navigator Commands:"
	@echo "  navigator        - Run navigator locally"
	@echo "  stop-navigator   - Stop navigator"
	@echo ""
	@echo "Diff Extractor Commands:"
	@echo "  diff-extractor      - Extract diff files and original image pairs"
	@echo ""
	@echo "Examples:"
	@echo "  make diffs       # Extract and generate diffs (prompts for ISO path)"
	@echo "  make navigator   # Start navigator locally"
	@echo ""
	@echo "========================"

# Clean build artifacts
.PHONY: clean
clean:
	rm -f bin/mohawkextractor
	rm -rf output
	rm -rf logs
	find . -name "*.NAME" -delete
	find . -name "*.CARD" -delete
	find . -name "*.bin" -delete

# Run tests with automatic mounting/unmounting
.PHONY: test
test:
	@if [ -z "$(RIVEN_ISO_PATH)" ]; then \
		echo "Error: RIVEN_ISO_PATH is required"; \
		echo "Usage: make test RIVEN_ISO_PATH=/path/to/Riven.iso"; \
		exit 1; \
	fi
	@if [ ! -f "$(RIVEN_ISO_PATH)" ]; then \
		echo "Error: Riven.iso not found at $(RIVEN_ISO_PATH)"; \
		exit 1; \
	fi
	@echo "Checking for mounted Riven.iso..."
	@$(MKDIR_CMD)
	@if ! $(CHECK_MOUNT_CMD); then \
		$(MOUNT_CMD); \
		echo "Riven.iso mounted at $(MOUNT_POINT)"; \
	else \
		echo "Riven.iso already mounted at $(MOUNT_POINT)"; \
	fi
	@echo "Cleaning test files..."
	@rm -rf ./output
	@find . -name "*.NAME" -delete
	@find . -name "*.CARD" -delete
	@find . -name "*.bin" -delete
	@echo "Cleaning Go cache..."
	@go clean -cache
	@echo "Running tests with mounted Riven.iso..."
	@echo "Note: This may take several minutes. Progress will be shown below..."
ifeq ($(IS_LINUX),1)
	@MHK_FILES_DIR="$(MOUNT_POINT)/Data" go test -v -timeout 30m ./cmd/mohawkextractor/... || (echo "Test failure" && exit 1)
else ifeq ($(IS_MACOS),1)
	@MHK_FILES_DIR="$(MOUNT_POINT)/Data" go test -v -timeout 30m ./cmd/mohawkextractor/... || (echo "Test failure" && exit 1)
else
	@echo "Unsupported operating system"
	@exit 1
endif
	@echo "Generating HTML and Markdown card mapping tables..."
	@go run cmd/htmltablegenerator/main.go .
	@echo "HTML cards are automatically generated during CARD extraction"
# Navigator Commands
# Run navigator locally
.PHONY: navigator
navigator: check-deps
	@set -e; \
	if [ ! -d "output" ]; then \
		echo "Error: ./output is missing. Run 'make diffs' first."; \
		exit 1; \
	fi; \
	if [ -z "$$(find output/html -type f -name '*.html' 2>/dev/null | head -n 1)" ]; then \
		echo "Error: ./output/html is missing HTML files. Run 'make diffs' first."; \
		exit 1; \
	fi; \
	if [ -z "$$(find output/images -type f -name '*.png' 2>/dev/null | head -n 1)" ]; then \
		echo "Error: ./output/images is missing PNG files. Run 'make diffs' first."; \
		exit 1; \
	fi
	@echo "Building navigator..."
	@go build -o bin/navigator ./cmd/navigator
	@echo "Starting navigator locally..."
	@./bin/navigator & \
	NAV_PID=$$!; \
	trap 'kill -INT $$NAV_PID 2>/dev/null || true' INT TERM; \
	if [ "$(IS_MACOS)" = "1" ]; then \
		open "http://localhost:8080"; \
	elif [ "$(IS_LINUX)" = "1" ]; then \
		xdg-open "http://localhost:8080" >/dev/null 2>&1 || true; \
	else \
		echo "Open http://localhost:8080 in your browser"; \
	fi; \
	wait $$NAV_PID

# Stop navigator
.PHONY: stop-navigator
stop-navigator:
	@echo "Stopping navigator..."
	@pkill -f navigator 2>/dev/null || true
	@lsof -ti:8080 | xargs kill -9 2>/dev/null || true
	@echo "Navigator stopped"

# Diff extractor commands
.PHONY: diff-extractor
diff-extractor:
	@echo "Running diff extractor..."
	@echo "Extracting diff files and original image pairs..."
	@go run ./cmd/diffextractor output/html
	@echo "Diff extraction completed!"
	@echo "Diff files and original pairs saved to: output/diffs"

# Cyclomatic complexity report
.PHONY: cyclo
cyclo:
	@echo "Analyzing cyclomatic complexity (top 25)..."
	@go run github.com/fzipp/gocyclo/cmd/gocyclo@latest -top 25 .

# Dependency check
.PHONY: check-deps
check-deps:
	@bash scripts/check-deps.sh

# Full diff pipeline
.PHONY: diffs
diffs: check-deps
	@mkdir -p bin
	@go build -o bin/extractall ./cmd/extractall
	@bin/extractall --full

