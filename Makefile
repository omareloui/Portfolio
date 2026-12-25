# Portfolio: Go + templ + SQLite.
#
#   make env      create .env (temp admin password, random session key)
#   make dev      live reload with air
#   make run      build + run once
#   make test     tests (race detector on)
#   make docker   build the container image
#
# Local config lives in .env (gitignored). It is sourced by the shell, not
# included by make, because the argon2 hash contains `$`.

BIN        := bin/portfolio
IMAGE      ?= portfolio
ADMIN_PASS ?= 12345678
LDFLAGS    := -s -w

# Run a command with .env exported (when it exists).
WITH_ENV := set -a; [ -f .env ] && . ./.env; set +a;

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show targets
	@grep -hE '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

.PHONY: generate templ sqlc assets
generate: templ sqlc assets ## Regenerate templ, sqlc and front-end assets

templ: ## Compile .templ files
	templ generate

sqlc: ## Generate typed queries
	sqlc generate

assets: ## Bundle + minify CSS/TS, precompress static files
	go run ./tools/assets

.PHONY: logo
logo: ## Render the pixel logo into the nav, favicon and PWA icons
	go run ./tools/logo

.PHONY: og
og: templ assets ## Render the social preview image (needs Edge, Chromium or Chrome)
	go run ./tools/og
	go run ./tools/assets

.PHONY: build
build: generate ## Build the binary into bin/
	CGO_ENABLED=0 go build -trimpath -ldflags="$(LDFLAGS)" -o $(BIN) ./cmd/portfolio

.PHONY: run
run: build ## Build and run with .env
	$(WITH_ENV) ./$(BIN)

.PHONY: dev
dev: ## Live reload (air) with .env
	$(WITH_ENV) air

.PHONY: env
env: ## Create .env with ADMIN_PASS (default 12345678) and a random SESSION_KEY
	@if [ -f .env ]; then echo ".env already exists; delete it to regenerate"; exit 1; fi
	@hash=$$(printf '%s\n' '$(ADMIN_PASS)' | go run ./cmd/portfolio hashpw 2>/dev/null) && \
	key=$$(head -c 32 /dev/urandom | base64 | tr -d '\n') && \
	printf "%s\n" \
		"# Local dev config (gitignored). Sourced by \`make run\` / \`make dev\`." \
		"ADDR='127.0.0.1:8080'" \
		"DB_PATH='portfolio.db'" \
		"ADMIN_PASSWORD_HASH='$$hash'" \
		"SESSION_KEY='$$key'" \
		"LOG_LEVEL='debug'" > .env && \
	echo "wrote .env (admin password: $(ADMIN_PASS))"

.PHONY: hashpw
hashpw: ## Hash a password from stdin: echo 'pw' | make hashpw
	@go run ./cmd/portfolio hashpw

.PHONY: test
test: ## Run tests with the race detector
	go test -race ./...

.PHONY: vet
vet: ## go vet
	go vet ./...

.PHONY: fmt
fmt: ## Format Go and templ sources
	gofmt -w cmd internal tools
	templ fmt internal

.PHONY: check
check: vet test ## vet + test

.PHONY: docker
docker: ## Build the container image
	docker build -t $(IMAGE) .

.PHONY: clean
clean: ## Remove build output, generated assets and the local DB
	rm -rf bin tmp
	find internal/assets/dist -mindepth 1 ! -name .gitkeep -delete
	rm -f portfolio.db portfolio.db-shm portfolio.db-wal
