# DrawExact Observe build and verification tooling.
#
# Developer entry points:
#   make test               Quick, frontend-independent Go tests.
#   make verify             Full frontend build plus whole-module Go checks.
#   make run                Stage the UI and serve locally (Functions Framework).
#   make cloud-build-check  Validate the repository-owned Cloud Build config.
#   make smoke-preflight    Non-mutating HTTP smoke against BASE_URL (remote ok).
#   make smoke-local        Stage, serve locally, run full smoke (POST + persistence).
#   make smoke-preflight-local  Stage, serve locally, run smoke-preflight.
#
# Frontend build pipeline:
#   install-ui-deps -> build-ui -> stage-ui-assets -> verify / run / Cloud Build
#
# Frontend commands use the Node.js major version specified in ui/.nvmrc.
# Generated frontend assets are embedded into the Go application at build time.
# Cloud Build invokes `make stage-ui-assets` before the Go buildpack runs.
#
# Local make run leaves OBSERVE_EVENTS_BUCKET unset so storage is MemoryStore.
# Production Cloud Run sets OBSERVE_EVENTS_BUCKET=drawexact-telemetry-events.

# nvm must be sourced under bash; the default /bin/sh (dash on Ubuntu) cannot
# select the Node version pinned in ui/.nvmrc.
SHELL := /bin/bash

# Everyday backend tests for internal packages only. Does not need Node.js,
# Vite, or a staged static/ frontend tree.
.PHONY: test
test:
	go test -count=1 ./internal/...

# Full build and test verification.
# Installs UI dependencies, builds the Svelte app, and stages the contents
# of ui/dist/ into static/.
# Runs uncached Go tests across the entire module and checks that the root
# package builds successfully with its embedded static/ assets.
# The compiled executable is discarded.
# Frontend unit tests (model, queries, Svelte components). Uses shared Phase 1
# fixtures under testdata/phase1-fixtures/.
.PHONY: test-ui
test-ui: install-ui-deps
	@$(call with-required-node,cd ui && npm test)

.PHONY: verify
verify: stage-ui-assets test-ui
	go test -count=1 ./...
	go build -o /dev/null .

# Local Functions Framework server for the Observe HTTP function.
# Stages the frontend first so //go:embed static can compile.
# Listens on 127.0.0.1:8080 by default (override with PORT).
# FUNCTION_TARGET must match the name registered in function.go.
.PHONY: run
run: stage-ui-assets
	FUNCTION_TARGET=Observe LOCAL_ONLY=true go run ./cmd

# Helper macro for executing frontend commands with the Node.js major version
# specified in ui/.nvmrc.
# Uses the active Node installation if its major version matches; otherwise
# attempts to select the required version through nvm.
# Fails if the required version is unavailable; does not install Node.js.
# Any version switching is local to the recipe's shell.
define with-required-node
	expected=$$(tr -d '[:space:]' < ui/.nvmrc); \
	if command -v node >/dev/null 2>&1; then \
		major=$$(node -p "process.versions.node.split('.')[0]"); \
		if [ "$$major" = "$$expected" ]; then \
			$(1); exit $$?; \
		fi; \
	fi; \
	if [ -s "$${NVM_DIR:-$$HOME/.nvm}/nvm.sh" ]; then \
		. "$${NVM_DIR:-$$HOME/.nvm}/nvm.sh" && nvm use "$$expected" && $(1); \
	else \
		echo "need Node $$expected (see ui/.nvmrc)"; exit 1; \
	fi
endef

# Install frontend dependencies from the lockfile when present.
# Replaces any existing node_modules/ directory with a clean installation.
# Uses the Node.js version specified in ui/.nvmrc.
.PHONY: install-ui-deps
install-ui-deps:
	@$(call with-required-node,cd ui && npm ci)

# Produce a production build of the Svelte/Vite frontend in ui/dist/.
# Performs a clean installation of frontend dependencies before building.
# The resulting assets are ready for staging into the Go application.
.PHONY: build-ui
build-ui: install-ui-deps
	@$(call with-required-node,cd ui && npm run build)

# Prepare the production frontend assets for embedding in the Go application
# via //go:embed.
# Builds the frontend, then completely replaces static/ with the contents
# of ui/dist/, ensuring no obsolete assets remain.
# static/ contains generated assets and is gitignored.
.PHONY: stage-ui-assets
stage-ui-assets: build-ui
	rm -rf static
	mkdir -p static
	cp -a ui/dist/. static/

# Confirm the repository-owned Cloud Build config names the intended
# connected branch, service, region, and Functions Framework target.
# Does not submit a build or change Google Cloud resources.
.PHONY: cloud-build-check
cloud-build-check:
	@test -f cloudbuild.yaml
	@test -f project.toml
	@grep -q 'make stage-ui-assets' cloudbuild.yaml
	@grep -q '_SERVICE_NAME: dxact-observe-git' cloudbuild.yaml
	@grep -q '_DEPLOY_REGION: europe-west1' cloudbuild.yaml
	@grep -q 'OBSERVE_EVENTS_BUCKET=drawexact-telemetry-events' cloudbuild.yaml
	@grep -q 'OBSERVE_INGEST_ORIGINS=https://drawexact.click' cloudbuild.yaml
	@grep -q 'https://www.drawexact.click' cloudbuild.yaml
	@grep -q 'https://app.drawexact.click' cloudbuild.yaml
	@grep -q 'name = "GOOGLE_FUNCTION_TARGET"' project.toml
	@grep -q 'value = "Observe"' project.toml
	@grep -q 'GOOGLE_FUNCTION_SIGNATURE_TYPE' project.toml
	@echo "cloud-build-check ok:"
	@echo "  branch main (Developer Connect trigger)"
	@echo "  service dxact-observe-git"
	@echo "  region europe-west1"
	@echo "  Functions Framework target Observe"
	@echo "  frontend staging via make stage-ui-assets"
	@echo "  OBSERVE_EVENTS_BUCKET=drawexact-telemetry-events"
	@echo "  OBSERVE_INGEST_ORIGINS=DrawExact production origins only"

# Non-mutating smoke against an already-running service.
# Requires BASE_URL, for example: make smoke-preflight BASE_URL=http://127.0.0.1:8080
.PHONY: smoke-preflight
smoke-preflight:
	@test -n "$(BASE_URL)" || (echo "BASE_URL is required"; exit 1)
	python3 scripts/smoke_observe.py --preflight --base-url "$(BASE_URL)"

# Stage the UI, start a local Functions Framework process, run full smoke
# (including POST ingest), then stop the process.
.PHONY: smoke-local
smoke-local: stage-ui-assets
	@$(call run-local-smoke,)

# Stage the UI, start a local Functions Framework process, run non-mutating
# smoke against it, then stop the process. Used by the Phase 5 exit gate.
.PHONY: smoke-preflight-local
smoke-preflight-local: stage-ui-assets
	@$(call run-local-smoke,--preflight)

define run-local-smoke
set -euo pipefail; \
port=$${PORT:-8080}; \
FUNCTION_TARGET=Observe LOCAL_ONLY=true PORT=$$port go run ./cmd & \
pid=$$!; \
cleanup() { kill $$pid >/dev/null 2>&1 || true; wait $$pid >/dev/null 2>&1 || true; }; \
trap cleanup EXIT; \
for i in $$(seq 1 60); do \
	if curl -fsS "http://127.0.0.1:$$port/" >/dev/null 2>&1; then \
		break; \
	fi; \
	if ! kill -0 $$pid >/dev/null 2>&1; then \
		echo "local Observe process exited before becoming ready"; \
		exit 1; \
	fi; \
	sleep 0.5; \
done; \
curl -fsS "http://127.0.0.1:$$port/" >/dev/null; \
python3 scripts/smoke_observe.py $(1) --base-url "http://127.0.0.1:$$port"
endef

# Installs golines and rewrites Go sources to an 80-character line length.
# Run locally when you want formatting; not invoked by test or verify.
.PHONY: golines
golines:
	go install github.com/segmentio/golines@latest
	golines -w -m80 .

