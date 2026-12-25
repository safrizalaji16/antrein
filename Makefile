COMPOSE := docker compose --file deploy/compose.yaml
DEV := docker compose --file deploy/compose.dev.yaml
export GOTOOLCHAIN := auto

.PHONY: help setup up seed down reset logs trust dev dev-down check backend frontend docs audit e2e load drill

help: ## Show this list
	@grep -hE '^[a-z0-9-]+:.*## ' $(MAKEFILE_LIST) | awk -F ':.*## ' '{ printf "  %-10s %s\n", $$1, $$2 }'

setup: ## Create deploy/.env and install the frontend packages
	scripts/setup-env.sh
	cd frontend && pnpm install --frozen-lockfile

up: ## Build and start the full stack at https://antrein.localhost
	$(COMPOSE) up --build --detach --wait

seed: ## Fill an empty database with synthetic data
	$(COMPOSE) run --rm ctl seed

down: ## Stop the full stack and keep its data
	$(COMPOSE) down

reset: ## Stop the full stack and DELETE its data
	$(COMPOSE) down --volumes

logs: ## Follow the logs of the full stack
	$(COMPOSE) logs --follow

trust: ## Save the local certificate authority so a browser can trust it
	$(COMPOSE) cp proxy:/data/caddy/pki/authorities/local/root.crt deploy/local-ca.crt
	@echo "Import deploy/local-ca.crt as a certificate authority in your browser (see deploy/README.md)."

dev: ## Run the processes on the host with fast reloads
	scripts/dev.sh

dev-down: ## Stop the PostgreSQL and proxy of "make dev" and keep the data
	$(DEV) down

check: docs backend frontend ## Run every check except the end-to-end tests

backend: ## Format check, vet, build and all Go tests (starts its own PostgreSQL)
	cd backend && test -z "$$(gofmt -l .)" && go vet ./... && go build ./... && go test -race ./...

frontend: ## Dependency pins, lint, types, unit tests and production build
	python3 scripts/validate-setup-010.py

docs: ## Validate decisions, policies, boundaries and bootstrap
	scripts/validate-all.sh

audit: ## Fail on known vulnerabilities in called Go code and frontend packages
	cd backend && go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
	cd frontend && pnpm audit --audit-level high

e2e: ## Browser tests against the running, seeded full stack
	cd frontend && pnpm test:e2e

load: ## Measure the PRD performance floors on this machine
	cd backend && LOAD_TEST=1 go test ./test/load -count=1 -v

drill: ## Rehearse backup and restore on the running full stack
	scripts/backup-restore-drill.sh
