.PHONY: build
build: ## Build the hammock binary into bin/.
	go build -o bin/hammock ./cmd/hammock

.PHONY: test
test: ## Run the minimal test battery.
	go test ./...

# renovate: datasource=github-releases depName=golangci/golangci-lint
GOLANGCI_LINT_VERSION ?= v2.15.0
GOLANGCI_LINT ?= go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

.PHONY: lint
lint: ## Run golangci-lint.
	$(GOLANGCI_LINT) run

.PHONY: lint-fix
lint-fix: ## Run golangci-lint and apply fixes.
	$(GOLANGCI_LINT) run --fix

.PHONY: docs
docs: ## Build the mdbook documentation into docs/book/.
	mdbook build docs

.PHONY: docs-serve
docs-serve: ## Serve the mdbook documentation and rebuild it on changes.
	mdbook serve docs
