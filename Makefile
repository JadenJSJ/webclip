.PHONY: build check clean web

VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || printf unknown)
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS = -s -w \
	-X github.com/JadenJSJ/webclip/internal/buildinfo.Version=$(VERSION) \
	-X github.com/JadenJSJ/webclip/internal/buildinfo.Commit=$(COMMIT) \
	-X github.com/JadenJSJ/webclip/internal/buildinfo.BuildDate=$(BUILD_DATE) \
	-X github.com/JadenJSJ/webclip/internal/buildinfo.Repository=JadenJSJ/webclip

build: web
	go build -trimpath -ldflags "$(LDFLAGS)" -o dist/webclip ./cmd/webclip

web:
	cd web && pnpm install --frozen-lockfile && pnpm build

check:
	go test ./...
	cd web && pnpm install --frozen-lockfile && pnpm check

clean:
	rm -rf dist
