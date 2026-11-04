# quaquaquiz — command contract (specs/13 §0)
# One binary at the end: `make build` produces bin/quaquaquiz with the frontend embedded.

GO      ?= go
PNPM    ?= pnpm
BIN     := bin/quaquaquiz
VERSION ?= 0.1.0-dev
LDFLAGS := -s -w -X main.version=$(VERSION)
PORT    ?= 8000

.PHONY: all dev build run test test-e2e lint typecheck verify fmt clean frontend fmt-check

all: verify

## frontend: install deps and build the SPA into web/dist
frontend:
	# --allow-build: esbuild/vue-demi need their postinstall (pnpm 12 blocks it by default)
	cd web && $(PNPM) install --prefer-offline --allow-build=esbuild --allow-build=vue-demi
	cd web && $(PNPM) build

## build: SPA + single binary
build: frontend
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/qq
	@echo "binário: $(BIN) ($$(du -h $(BIN) | cut -f1))"

## run: execute the binary (auto port, or PORT=... to force one)
run:
	@if [ -n "$(PORT)" ]; then ./$(BIN) -p $(PORT); else ./$(BIN); fi

## dev: Vite proxying to the Go process (run in two terminals)
dev:
	@echo "terminal 1: make run   (ou: go run ./cmd/qq)"
	cd web && QQ_PORT=$(PORT) $(PNPM) dev

## test: Go + frontend
test:
	$(GO) test ./...
	cd web && $(PNPM) test

## test-e2e: Playwright against the real binary (specs/13 M7)
E2E_PORT ?= 18080
E2E_DIR := .e2e-run

test-e2e: build
	@rm -rf $(E2E_DIR) && mkdir -p $(E2E_DIR) && cp bin/quaquaquiz $(E2E_DIR)/
	@cd $(E2E_DIR) && (./quaquaquiz -p $(E2E_PORT) > boot.log 2>&1 & echo $$! > server.pid)
	@for i in $$(seq 1 50); do curl -sf http://127.0.0.1:$(E2E_PORT)/healthz >/dev/null && break; sleep 0.2; done
	@TOKEN=$$(grep -o 'admin?token=[A-Za-z0-9_-]*' $(E2E_DIR)/boot.log | head -1 | cut -d= -f2); \
		if [ -z "$$TOKEN" ]; then echo "e2e: token não encontrado no boot.log"; kill $$(cat $(E2E_DIR)/server.pid); exit 1; fi; \
		echo "e2e: binário em :$(E2E_PORT) (token de boot oculto)"; \
		QQ_BASE_URL=http://127.0.0.1:$(E2E_PORT) QQ_TOKEN=$$TOKEN $(PNPM) -C e2e test; \
		STATUS=$$?; \
		kill $$(cat $(E2E_DIR)/server.pid) 2>/dev/null || true; \
		exit $$STATUS

## lint: golangci-lint when available, otherwise gofmt + go vet
lint:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint ausente: usando gofmt + go vet"; \
		out=$$(gofmt -l cmd internal test 2>/dev/null); \
		if [ -n "$$out" ]; then echo "arquivos não formatados:"; echo "$$out"; exit 1; fi; \
		$(GO) vet ./...; \
	fi
	cd web && $(PNPM) lint

## typecheck: go vet + vue-tsc (AFTER build — specs/02 §4 F-01)
typecheck:
	$(GO) vet ./...
	cd web && $(PNPM) typecheck

## verify: the gate
verify: lint typecheck test build

## fmt
fmt:
	gofmt -l -w cmd internal
	cd web && $(PNPM) format

clean:
	rm -rf bin web/dist web/node_modules
