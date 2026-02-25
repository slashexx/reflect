# Reflect Sample App — Full Demo Workflow
# Usage: make demo

REFLECT   ?= reflect
COMPOSE   := docker compose
SESSION   := demo

.PHONY: demo record replay up down clean help

## demo: Full end-to-end workflow (record → replay)
demo: record replay
	@echo ""
	@echo "========================================="
	@echo "  Demo complete!"
	@echo "========================================="

## up: Start app + PostgreSQL
up:
	$(COMPOSE) up -d --build --wait
	@echo "App ready at http://localhost:8080"

## down: Tear down everything (including volumes)
down:
	$(COMPOSE) down -v 2>/dev/null || true

## record: Record traffic with automatic port swap (starts + stops app)
record:
	$(REFLECT) record \
		--run "$(COMPOSE) up -d --build --wait" \
		--stop "$(COMPOSE) down -v" \
		--port 8080 \
		-s $(SESSION)

## replay: Replay recorded tests (auto-starts app using stored config)
replay:
	$(REFLECT) replay $(SESSION) --json

## clean: Remove all generated artifacts
clean:
	rm -rf reflect/

## help: Show available targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/^## //'
