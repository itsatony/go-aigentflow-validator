GOLANGCI_VERSION ?= v2.12.2

# The PINNED linter, run through `go run` so a locally installed (newer or older)
# golangci-lint can never change what the gate checks. Built once, then cached.
GOLANGCI := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION)

# The sibling JavaScript implementation, needed by the cross-language parity check.
JS_VALIDATOR_REPO ?= $(HOME)/code/aigentflow-flow-validator-js

.PHONY: help
help: ## Show this help.
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) \
	  | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-16s\033[0m %s\n", $$1, $$2}'

.PHONY: test
test: ## Run the test suite with the race detector (both modules).
	go test -race -count=1 ./...
	cd exonsinspect && go test -race -count=1 ./...

.PHONY: lint
lint: ## Run the pinned golangci-lint (both modules).
	$(GOLANGCI) run ./...
	cd exonsinspect && $(GOLANGCI) run --config ../.golangci.yml ./...

.PHONY: fmt
fmt: ## Format all Go files (rewrites them; the gate uses fmt-check).
	gofmt -w .

.PHONY: fmt-check
fmt-check: ## Fail on any unformatted file, naming it (never rewrites).
	@unformatted="$$(gofmt -l .)"; \
	if [ -n "$$unformatted" ]; then echo "these files are not gofmt-clean:"; echo "$$unformatted"; exit 1; fi

.PHONY: vet
vet: ## Run go vet (both modules).
	go vet ./...
	cd exonsinspect && go vet ./...

.PHONY: wasm-check
wasm-check: ## Verify the library compiles for GOOS=js GOARCH=wasm.
	@# The consumers include a browser WASM terminal, so a stray os/net import
	@# must fail here rather than at the consumer's build.
	GOOS=js GOARCH=wasm go build ./...

.PHONY: tidy-check
tidy-check: ## Fail when go.mod/go.sum are not tidy (both modules; never rewrites).
	go mod tidy -diff
	cd exonsinspect && go mod tidy -diff

.PHONY: parity-check
parity-check: ## Diff this implementation against the sibling JS one (needs JS_VALIDATOR_REPO); a skipped comparison fails.
	@# Requires a FRESH JS build: the harness reads the built CLI's own tracked
	@# spec version and skips when it trails this library's, because a stale
	@# dist/ would otherwise report as parity drift. A SKIP fails this target: a
	@# parity check that did not compare anything has checked nothing.
	@if [ ! -d "$(JS_VALIDATOR_REPO)" ]; then \
	  echo "parity-check: $(JS_VALIDATOR_REPO) not found; set JS_VALIDATOR_REPO=/path/to/aigentflow-flow-validator-js"; \
	  exit 1; \
	fi
	@echo "parity-check: building the JS validator so the comparison is against current source"
	cd "$(JS_VALIDATOR_REPO)" && npm run build
	@out="$$(AIF_JS_VALIDATOR_REPO="$(JS_VALIDATOR_REPO)" go test -count=1 -v -run Parity ./... 2>&1)"; status=$$?; \
	echo "$$out" | grep -E '^(ok|FAIL|---|PASS)' | grep -v -- '--- PASS' ; \
	if [ $$status -ne 0 ]; then echo "parity-check: FAILED"; exit 1; fi; \
	if echo "$$out" | grep -q -- '--- SKIP'; then echo "$$out" | grep -A2 -- '--- SKIP'; echo "parity-check: a parity test SKIPPED, so nothing was compared"; exit 1; fi; \
	echo "parity-check: $$(echo "$$out" | grep -c -- '--- PASS') comparisons passed, 0 skipped"

.PHONY: differential
differential: ## Compare verdicts with the reference's (needs AIF_REFERENCE_VERDICTS; see PARITY.md).
	@if [ -z "$(AIF_REFERENCE_VERDICTS)" ]; then \
	  echo "differential: set AIF_REFERENCE_VERDICTS=/path/to/verdicts.json (PARITY.md, 'The differential')"; \
	  exit 1; \
	fi
	cd exonsinspect && AIF_REFERENCE_VERDICTS="$(AIF_REFERENCE_VERDICTS)" go test -count=1 -v -run Differential ./...

.PHONY: tools
tools: ## Install the pinned golangci-lint (optional: lint runs the pin itself).
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION)

# THE gate. GitHub Actions is off for this repository (see
# .github/workflows-disabled/README.md): this target replaces the hosted workflow
# step for step (fmt, vet, lint, race tests, wasm build, tidy) and adds the
# cross-language parity check, which a hosted runner never had the sibling repo
# for. It never rewrites a file. SKIP_PARITY=1 only when the JS sibling is
# genuinely absent, and never for a run that a release tag rests on.
.PHONY: ci-local
ci-local: fmt-check vet lint test wasm-check tidy-check ## The full gate: run before every push (the pre-push hook does).
ifeq ($(SKIP_PARITY),1)
	@echo "ci-local: parity-check SKIPPED (SKIP_PARITY=1): do not tag a release on this run"
else
	$(MAKE) parity-check
endif
	@echo "ci-local: green"

.PHONY: ci
ci: ci-local ## Alias of ci-local.

.PHONY: hooks
hooks: ## Install the repo's git hooks (pre-push runs ci-local).
	git config core.hooksPath .githooks
