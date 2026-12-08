GO ?= go
PNPM ?= pnpm

.PHONY: all build web backend run test dev-web dev-backend clean

all: build

# Frontend bauen und ins Go-Embed-Verzeichnis kopieren
web:
	cd web && $(PNPM) install --frozen-lockfile && $(PNPM) run build
	mkdir -p internal/server/webdist
	cp -r web/dist/. internal/server/webdist/

backend:
	$(GO) build -o bin/aiui ./cmd/aiui

build: web backend

run: build
	./bin/aiui

test:
	$(GO) test ./cmd/... ./internal/...
	cd web && $(PNPM) exec tsc --noEmit

dev-web:
	cd web && $(PNPM) run dev

dev-backend:
	AIUI_DATA_DIR=data $(GO) run ./cmd/aiui

clean:
	rm -rf bin internal/server/webdist/assets internal/server/webdist/index.html web/dist