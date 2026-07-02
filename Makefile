# ABC Notification Platform — developer & demo entrypoints.
# Run `make help` for the list.

.DEFAULT_GOAL := help
.PHONY: help demo up down clean build vet fmt \
        test test-unit test-integration test-stress \
        seed publish web web-admin logs ps

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
	  awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-18s\033[0m %s\n",$$1,$$2}'

## ---------------------------------------------------------------- demo (one click)
demo: ## Build, start everything, migrate, register CDC, seed — the one-command demo
	@bash scripts/demo-up.sh

down: ## Stop all services (keeps data volumes)
	@docker compose --profile app down

clean: ## Stop everything and delete data volumes (full reset)
	@docker compose --profile app down -v
	@rm -rf data

logs: ## Tail logs from all application services
	@docker compose --profile app logs -f --tail=50

ps: ## Show running services
	@docker compose --profile app ps

## ---------------------------------------------------------------- build & quality
build: ## Compile all binaries
	@go build ./...

vet: ## Run go vet
	@go vet ./...

fmt: ## Format the codebase
	@gofmt -w .

## ---------------------------------------------------------------- tests (3 tiers)
test: test-unit ## Alias for the fast unit tier

test-unit: ## Unit tests only — pure, no infrastructure required (seconds)
	@go test ./...

test-integration: ## Integration tests — requires a running stack (`make demo` first)
	@go test -tags integration ./...

test-stress: ## Load tests — k6 against the running APIs (requires k6 + running stack)
	@k6 run test/k6/stress.js
	@k6 run test/k6/publish_stress.js
	@k6 run test/k6/events.js

## ---------------------------------------------------------------- demo helpers
seed: ## Seed N users into ClickHouse (make seed USERS=1000000)
	@docker compose run --rm --no-deps --entrypoint /usr/local/bin/seed iam-api --users $(or $(USERS),20000)

publish: ## Publish a demo broadcast campaign via the Push API
	@curl -s -X POST localhost:8081/v1/campaigns \
	  -H 'Content-Type: application/json' -H "Idempotency-Key: demo-$$RANDOM" \
	  -d '{"product":"iview","title":"New episode: Bluey S3","channels":["push","live","email"],"priority":"normal","segment":{"and":[{"field":"product","op":"has","value":"iview"},{"field":"country","op":"in","value":["AU"]},{"field":"app_version","op":"=","value":"4.3"}]}}' \
	  && echo

web: ## Serve the sign-up SPA at http://localhost:5173
	@cd web && python3 -m http.server 5173

web-admin: ## Serve the admin publisher at http://localhost:5174
	@cd web/admin && python3 -m http.server 5174

## ---------------------------------------------------------------- observability (dev)
OBS := docker compose -f docker-compose.yml -f docker-compose.observability.yml
PPROF_PORT ?= 6064   # default: orchestrator (see docs/OBSERVABILITY.md for the port map)

observe: ## Start the stack + cAdvisor/Prometheus/Grafana + pprof ports (dev profiling)
	@$(OBS) --profile app up -d --wait
	@echo "  Grafana   http://localhost:3000   (anonymous admin)"
	@echo "  Prometheus http://localhost:9090"
	@echo "  cAdvisor  http://localhost:8089"
	@echo "  pprof     http://localhost:60xx/debug/pprof/  (see docs/OBSERVABILITY.md)"

observe-down: ## Stop the observability overlay (and app stack)
	@$(OBS) --profile app down

heap: ## Interactive heap profile (make heap PPROF_PORT=6064)
	@go tool pprof -http=: "http://localhost:$(PPROF_PORT)/debug/pprof/heap"

cpu: ## 30s CPU profile (make cpu PPROF_PORT=6064)
	@go tool pprof -http=: "http://localhost:$(PPROF_PORT)/debug/pprof/profile?seconds=30"

goroutines: ## Dump goroutine stacks (make goroutines PPROF_PORT=6064)
	@curl -s "http://localhost:$(PPROF_PORT)/debug/pprof/goroutine?debug=2" | head -80
