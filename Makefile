VERSION ?= 0.1
REGISTRY ?= rudderlabs
IMAGE_NAME ?= rudder-cli
TELEMETRY_WRITE_KEY ?= ""
TELEMETRY_DATAPLANE_URL ?= ""
GO=go
GOLANGCI=github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.9.0

.PHONY: all
all: build

.PHONY: help
help: ## Show the available commands
	@grep -E '^[0-9a-zA-Z_-]+:.*?## .*$$' ./Makefile | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

.PHONY: lint
lint: ## Run linters on all go files
	$(GO) run $(GOLANGCI) run -v

.PHONY: build
build:
	go build \
		-ldflags "\
			-s -w \
			-X 'main.version=$(VERSION)' \
			-X 'github.com/rudderlabs/rudder-iac/cli/internal/config.TelemetryWriteKey=$(TELEMETRY_WRITE_KEY)' \
			-X 'github.com/rudderlabs/rudder-iac/cli/internal/config.TelemetryDataplaneURL=$(TELEMETRY_DATAPLANE_URL)' \
		" \
		-o bin/rudder-cli \
		./cli/cmd/rudder-cli

.PHONY: clean
clean:
	rm -rf bin

RULE_DOCS_OUTPUT_DIR ?= docs/generated

.PHONY: gen-rule-docs
# The catalog documents the complete rule set, so generation turns on the
# experimental features whose rules ship with authored fragments; without them
# those fragments read as stale. Defaulted rather than pinned so CI, which sets
# it explicitly, still wins.
gen-rule-docs: ## Generate the validation rule documentation artifact
	RUDDERSTACK_CLI_EXPERIMENTAL=$${RUDDERSTACK_CLI_EXPERIMENTAL:-true} \
	$(GO) run ./cli/cmd/gen-rule-docs --output-dir $(RULE_DOCS_OUTPUT_DIR)

.PHONY: test
test: ## Run all unit tests (excluding e2e)
	@go test --race --covermode=atomic --coverprofile=coverage-unit.out $(shell go list ./... | grep -v '/cli/tests$$')

.PHONY: test-e2e
# RUDDER_E2E_ALLOW_DESTRUCTIVE: the suite destroys every managed resource in the
# workspace its token reaches, so cli/tests refuses to run without it. Naming it
# here keeps `go test ./...` and an IDE's run-package button harmless, while this
# target, whose whole job is the live suite, needs no extra ceremony. The gate
# refuses a production workspace whatever this is set to.
test-e2e: ## Run end-to-end tests (destroys everything in the target workspace)
	@RUDDER_E2E_ALLOW_DESTRUCTIVE=1 go test --race --covermode=atomic --coverprofile=coverage-e2e.out -timeout 20m ./cli/tests/...  -v

.PHONY: test-e2e-ui
test-e2e-ui: build ## Run the browser tests of the sources listen review page (needs Node 20+)
	cd cli/tests/e2e-ui && npm ci && npx playwright install chromium && \
		RUDDER_CLI_BIN=$(CURDIR)/bin/rudder-cli npx playwright test

.PHONY: test-it
test-it: ## Run all test, including integration tests
	go test -tags integrationtest ./...

.PHONY: docker-build
docker-build: ## Build Docker image
	docker build \
		--build-arg VERSION=$(VERSION) \
		--build-arg TELEMETRY_WRITE_KEY=$(TELEMETRY_WRITE_KEY) \
		--build-arg TELEMETRY_DATAPLANE_URL=$(TELEMETRY_DATAPLANE_URL) \
		-t $(REGISTRY)/$(IMAGE_NAME):$(VERSION) \
		-f cli/Dockerfile .

.PHONY: test-all
test-all: test test-e2e ## Run all unit and end-to-end tests

##@ Demos

# Matches api/client/client.go's BASE_URL — the host the CLI silently falls
# back to (with whatever real token ~/.rudder/config.json holds) whenever
# RUDDERSTACK_API_URL is unset. The e2e suite's first act is a workspace-
# wiping `destroy --confirm=false`, so demo-record refuses rather than risk
# aiming that at production.
PROD_API_HOST := api.rudderstack.com

DEMO_TEST ?= TestAccountsApply
DEMO_PROFILE ?= mini
DEMO_OUT ?= demos
DEMO_JOURNAL ?= $(DEMO_OUT)/$(DEMO_TEST).jsonl
DEMO_EVENTS ?= $(DEMO_OUT)/$(DEMO_TEST).events.json

.PHONY: demo-record
demo-record: ## Run one e2e test with journaling on (TEST=..., PROFILE=mini|cloud)
	@test -f ./demos/profiles/$(DEMO_PROFILE).env || \
		{ echo "refusing: no such profile ./demos/profiles/$(DEMO_PROFILE).env"; exit 1; }
	@set -a; . ./demos/profiles/$(DEMO_PROFILE).env; set +a; \
	if [ -z "$$RUDDERSTACK_API_URL" ]; then \
		echo "refusing: RUDDERSTACK_API_URL is unset, so the CLI would target $(PROD_API_HOST)."; \
		echo "  The e2e suite runs 'destroy --confirm=false' first — it wipes the target workspace."; \
		echo "  Source a profile: . ./demos/profiles/mini.env"; \
		exit 1; \
	fi; \
	case "$$RUDDERSTACK_API_URL" in \
		*$(PROD_API_HOST)*) \
			echo "refusing: RUDDERSTACK_API_URL points at production, and this target wipes its workspace."; \
			exit 1 ;; \
	esac; \
	mkdir -p $(DEMO_OUT); \
	rm -f $(DEMO_JOURNAL); \
	RUDDER_DEMO_JOURNAL=$(abspath $(DEMO_JOURNAL)) \
	$(GO) test -json -count=1 -timeout 20m ./cli/tests -run '^$(DEMO_TEST)$$' -v > $(DEMO_EVENTS) || \
		{ echo "e2e run failed — see $(DEMO_EVENTS)"; exit 1; }
	@echo "journal: $(DEMO_JOURNAL)"
	@echo "events:  $(DEMO_EVENTS)"

.PHONY: demo-generate
demo-generate: ## Generate demos/<Test>/ from the last demo-record
	@set -a; . ./demos/profiles/$(DEMO_PROFILE).env; set +a; \
	bin="$$(./scripts/demo-find-binary.sh $(DEMO_JOURNAL))" || { \
		echo "refusing: no rudder-cli invocation found in $(DEMO_JOURNAL) to discover the CLI binary from"; \
		exit 1; \
	}; \
	$(GO) run ./cli/tests/demo/cmd/demogen \
		-journal $(DEMO_JOURNAL) \
		-events $(DEMO_EVENTS) \
		-out $(DEMO_OUT) \
		-repo-root . \
		-bin "$$bin" \
		-profile "$$RUDDER_DEMO_PROFILE" \
		-backend-kind "$$RUDDER_DEMO_BACKEND_KIND" \
		-api-url "$$RUDDERSTACK_API_URL"

.PHONY: demo
demo: demo-record demo-generate ## Record and generate one demo end to end

.PHONY: demo-check
demo-check: ## Regenerate demos/<TEST>/ from its committed journal and fail on drift (TEST=...)
	@DEMO_PROFILE=$(DEMO_PROFILE) ./scripts/demo-check.sh $(DEMO_TEST)

CASTS_OUT ?= casts

.PHONY: demo-cast
demo-cast: ## Record demos/<TEST>/demo.sh to casts/<TEST>.cast with provenance (TEST=...)
	@./scripts/demo-cast.sh $(DEMO_TEST) $(CASTS_OUT)

# Runs demo-check for every committed demo, not a hardcoded list, so a demo
# added later is covered automatically. Needs no backend: demo_cast_test.py
# exercises scripts/demo_cast.py's own PTY recorder against a throwaway
# shell script, and demo-check only reads what's already on disk (see its
# own header) — safe to run on every PR.
.PHONY: demo-test
demo-test: ## Run the demo framework's own tests: demo_cast_test.py + demo-check for every committed demo
	python3 scripts/demo_cast_test.py
	@for dir in demos/*/; do \
		test="$$(basename "$$dir")"; \
		[ "$$test" = "profiles" ] && continue; \
		echo "== demo-check: $$test =="; \
		$(MAKE) demo-check DEMO_TEST="$$test" DEMO_PROFILE=$(DEMO_PROFILE) || exit 1; \
	done

.PHONY: typer-kotlin-validate
typer-kotlin-validate: ## Validate generated Kotlin code inside a Kotlin project
	cd typer/generator/platforms/kotlin/testdata/validator && make run

.PHONY: typer-kotlin-update-testdata
typer-kotlin-update-testdata: ## Update test data for Kotlin code generation
	go run typer/generator/platforms/kotlin/testutils/generate_reference_plan.go

.PHONY: typer-go-update-testdata
typer-go-update-testdata: ## Update test data for Go code generation
	go run ./typer/generator/platforms/golang/testutils/generate_reference_plan

.PHONY: typer-swift-update-testdata
typer-swift-update-testdata: ## Update test data for Swift code generation
	go run typer/generator/platforms/swift/testutils/generate_reference_plan.go \
	  > typer/generator/platforms/swift/testdata/RudderTyper.swift
	go run ./typer/generator/platforms/swift/testutils/multi_variant \
	  > typer/generator/platforms/swift/testdata/MultiVariant.swift

.PHONY: typer-typescript-update-testdata
typer-typescript-update-testdata: ## Update test data for TypeScript code generation
	go run typer/generator/platforms/typescript/testutils/generate_reference_plan.go \
	  > typer/generator/platforms/typescript/testdata/RudderTyper.ts
	go run ./typer/generator/platforms/typescript/testutils/identity_sections \
	  > typer/generator/platforms/typescript/testdata/IdentitySections.ts
	go run ./typer/generator/platforms/typescript/testutils/empty_identity \
	  > typer/generator/platforms/typescript/testdata/EmptyIdentity.ts
	go run ./typer/generator/platforms/typescript/testutils/multi_variant \
	  > typer/generator/platforms/typescript/testdata/MultiVariant.ts

# gofmt's output is assigned before it is tested, so a gofmt that cannot run
# or cannot parse a file fails the target instead of printing nothing. The
# wire tests flush only on Close, so a short timeout fails a hung Close fast
# instead of after go test's 10-minute default.
.PHONY: typer-go-validate
typer-go-validate: ## Validate generated Go code against the RudderStack Go SDK
	cd typer/generator/platforms/golang/testdata/validator && \
	  go vet ./... && \
	  unformatted="$$("$$(go env GOROOT)/bin/gofmt" -l .)" && \
	  { test -z "$$unformatted" || { echo "$$unformatted" >&2; false; }; } && \
	  go test -race -timeout 30s ./...

.PHONY: typer-swift-validate
typer-swift-validate: ## Validate generated Swift code against the RudderStack Swift SDK
	mkdir -p typer/generator/platforms/swift/testdata/validator/Sources/RudderTyper
	cp typer/generator/platforms/swift/testdata/RudderTyper.swift \
	   typer/generator/platforms/swift/testdata/validator/Sources/RudderTyper/RudderTyper.swift
	mkdir -p typer/generator/platforms/swift/testdata/validator/Sources/MultiVariantTyper
	cp typer/generator/platforms/swift/testdata/MultiVariant.swift \
	   typer/generator/platforms/swift/testdata/validator/Sources/MultiVariantTyper/RudderTyper.swift
	cd typer/generator/platforms/swift/testdata/validator && swift test --disable-swift-testing

.PHONY: typer-typescript-validate
typer-typescript-validate: ## Validate generated TypeScript code against the RudderStack JS SDK
	mkdir -p typer/generator/platforms/typescript/testdata/validator/src/RudderTyper
	cp typer/generator/platforms/typescript/testdata/RudderTyper.ts \
	   typer/generator/platforms/typescript/testdata/validator/src/RudderTyper/RudderTyper.ts
	cp typer/generator/platforms/typescript/testdata/IdentitySections.ts \
	   typer/generator/platforms/typescript/testdata/validator/src/RudderTyper/IdentitySections.ts
	cp typer/generator/platforms/typescript/testdata/EmptyIdentity.ts \
	   typer/generator/platforms/typescript/testdata/validator/src/RudderTyper/EmptyIdentity.ts
	cp typer/generator/platforms/typescript/testdata/MultiVariant.ts \
	   typer/generator/platforms/typescript/testdata/validator/src/RudderTyper/MultiVariant.ts
	cd typer/generator/platforms/typescript/testdata/validator && docker compose run --rm -T validator
