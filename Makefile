# Common tasks for aimcmp (make help)
.PHONY: help build test vet lint licenses clean

BIN := bin/aimcmp

help: ## Show the targets
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-10s %s\n", $$1, $$2}'

build: ## Build bin/aimcmp
	go build -o $(BIN) ./cmd/aimcmp

test: ## Run the unit tests
	go test ./...

vet: ## Run go vet
	go vet ./...

lint: ## Run golangci-lint
	golangci-lint run ./...

licenses: ## List dependency licenses (go-licenses)
	go-licenses report ./...

clean: ## Remove build output
	rm -rf bin
