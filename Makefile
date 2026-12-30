.PHONY: run build test vet fmt-check lint vuln ci help
.DEFAULT_GOAL := help

run: # Start the server locally.
	set -a; [ -f .env ] && . ./.env; set +a; go run ./cmd/server

build: # Build the server binary.
	mkdir -p bin
	go build -o bin/server ./cmd/server

test: # Run Go tests.
	go test -race ./...

vet: # Check Go code for suspicious constructs.
	go vet ./...

fmt-check: # Fail if Go files need formatting.
	@files="$$(gofmt -l .)"; \
	if [ -n "$$files" ]; then \
		printf 'Go files need formatting:\n%s\n' "$$files"; \
		exit 1; \
	fi

lint: # Run golangci-lint.
	go tool golangci-lint run

vuln: # Check for reachable Go dependency vulnerabilities.
	go tool govulncheck ./...

ci: fmt-check vet lint test vuln # Run all local CI checks.

help: # List available targets and their descriptions.
	@awk -F ':.*# ' '/^[[:alnum:]_-]+:.*# / { printf "%-14s %s\n", $$1, $$2 }' $(MAKEFILE_LIST) | sort
