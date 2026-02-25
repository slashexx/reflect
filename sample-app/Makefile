# Reflect Sample App — Full Demo Workflow
# Usage: make demo

REFLECT   ?= reflect
COMPOSE   := docker compose
APP_URL   := http://localhost:8080
PROXY_URL := http://localhost:9090
SESSION   := demo

.PHONY: demo record generate replay up down up-fresh clean help

## demo: Full end-to-end workflow (record → generate → teardown → fresh replay)
demo: record generate down up-fresh replay down
	@echo ""
	@echo "========================================="
	@echo "  Demo complete!"
	@echo "========================================="

## up: Start app + PostgreSQL
up:
	$(COMPOSE) up -d --build --wait
	@echo "App ready at $(APP_URL)"

## down: Tear down everything (including volumes)
down:
	$(COMPOSE) down -v

## up-fresh: Clean start with fresh database
up-fresh: up

## record: Start app, record traffic through Reflect proxy, stop
record: up
	@echo "Starting Reflect recording..."
	@$(REFLECT) record -t $(APP_URL) -p 9090 -o . -s $(SESSION) </dev/null &>/dev/null & \
		REFLECT_PID=$$!; \
		echo "Reflect proxy PID: $$REFLECT_PID"; \
		echo "Waiting for proxy..."; \
		for i in $$(seq 1 30); do \
			if curl -s -o /dev/null $(PROXY_URL)/api/health 2>/dev/null; then \
				echo "Proxy ready."; \
				break; \
			fi; \
			sleep 0.5; \
		done; \
		echo "Sending seed traffic..."; \
		REFLECT_PROXY=$(PROXY_URL) bash ./seed-traffic.sh; \
		echo "Stopping recording..."; \
		kill -INT $$REFLECT_PID 2>/dev/null; \
		wait $$REFLECT_PID 2>/dev/null || true
	@echo "Recording saved to .reflect/sessions/$(SESSION)"

## generate: Generate .test.rf files from recorded session
generate:
	$(REFLECT) generate -i .reflect/sessions/$(SESSION) -o tests/
	@echo "Test files generated in tests/"

## replay: Execute generated tests against the running app
replay:
	$(REFLECT) replay -t tests/ --target $(APP_URL) --json

## clean: Remove all generated artifacts
clean:
	rm -rf .reflect/ tests/

## help: Show available targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/^## //'
