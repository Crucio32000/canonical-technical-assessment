

DEFAULT_GOAL = help
.PHONY: build-cli clean test test-coverage help


build-cli: shredder-cli
	@echo "Building shred CLI tool..."
	go build -buildvcs=false -o shredder-cli ./cmd/shredder
	@echo "Build completed. Executable: shredder-cli"

clean:
	@echo "Cleaning up..."
	-rm -f shredder-cli
	@echo "Clean completed."

test:
	@echo "Running tests..."
	go test -v
	@echo "Tests completed."

test-coverage:
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out
	go tool cover -html=coverage.out
	rm coverage.out
	@echo "Tests completed. Coverage information saved to coverage.out"

help:
	@echo "Available targets:"
	@echo "  build-cli: Build the shred CLI tool"
	@echo "  clean: Clean up build artifacts"
	@echo "  test: Run all tests"
	@echo "  test-coverage: Run tests with coverage and generate HTML report"