.DEFAULT_GOAL := help

# renovate: datasource=github-releases depName=dominikh/go-tools
STATICCHECK_VERSION := 2026.2.2

# Gerrit version for the integration tests. Use another one with "GERRIT_VERSION=3.14.6 make gerrit-up".
# renovate: datasource=docker depName=gerritcodereview/gerrit
GERRIT_VERSION ?= 3.15.0
export GERRIT_VERSION

.PHONY: help
help: ## Outputs the help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

.PHONY: test
test: ## Runs all unit tests
	go test -v -race ./...

.PHONY: vet
vet: ## Runs go vet
	go vet ./...

.PHONY: staticcheck
staticcheck: ## Runs static code analyzer staticcheck
	go install honnef.co/go/tools/cmd/staticcheck@$(STATICCHECK_VERSION)
	staticcheck ./...

.PHONY: test-integration
test-integration: gerrit-up ## Runs all integration tests on a new local Gerrit server
	go test -tags integration -count=1 -v ./integration; \
		status=$$?; $(MAKE) gerrit-down; exit $$status

.PHONY: gerrit-up
gerrit-up: gerrit-down ## Starts a new local Gerrit server with test data
	docker compose --file integration/compose.yaml up --detach --wait || \
		{ docker compose --file integration/compose.yaml logs --tail 30; exit 1; }

.PHONY: gerrit-down
gerrit-down: ## Stops the local Gerrit server and removes its data
	docker compose --file integration/compose.yaml down --volumes

.PHONY: update-test-data
update-test-data: ## Replaces the imported reviews with the current state of the original project
	./integration/update-data.sh
