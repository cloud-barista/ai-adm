# Common tasks for aimcmp (make help)
.PHONY: help build build-linux test vet lint licenses clean

BIN := bin/aimcmp

help: ## Show the targets
	@grep -E '^[a-z-]+:.*##' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-10s %s\n", $$1, $$2}'

build: ## Build bin/aimcmp
	go build -o $(BIN) ./cmd/aimcmp

ARCH ?= amd64
build-linux: ## Build a static Linux binary for another host (ARCH=amd64|arm64)
	GOOS=linux GOARCH=$(ARCH) CGO_ENABLED=0 go build -o bin/aimcmp-linux-$(ARCH) ./cmd/aimcmp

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
