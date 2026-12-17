GO ?= go
PLATFORMS := linux-amd64 linux-arm64 darwin-arm64 windows-amd64

.PHONY: dev build package check

dev:
	$(GO) run . -dev

build:
	mkdir -p bin
	$(GO) build -trimpath -o bin/server .
	@if [ "$$($(GO) env GOOS)" = windows ]; then cp bin/server bin/server.exe; fi

package:
	@set -eu; \
	name=$$(jq -er .name plugin.json); \
	version=$$(jq -er .version plugin.json); \
	output="$(CURDIR)/dist"; \
	staging=$$(mktemp -d); \
	trap 'rm -rf "$$staging"' EXIT; \
	mkdir -p "$$output"; \
	for platform in $(PLATFORMS) any; do \
		bundle="$$staging/$$platform"; \
		mkdir -p "$$bundle"; \
		cp plugin.json mcp.json LICENSE "$$bundle/"; \
		cp -R skills "$$bundle/"; \
		if [ -d assets ]; then cp -R assets "$$bundle/"; fi; \
		if [ "$$platform" != any ]; then \
			os=${platform%-*}; arch=${platform#*-}; \
			mkdir "$$bundle/bin"; \
			CGO_ENABLED=0 GOOS="$$os" GOARCH="$$arch" $(GO) build -trimpath -o "$$bundle/bin/server" .; \
			if [ "$$os" = windows ]; then cp "$$bundle/bin/server" "$$bundle/bin/server.exe"; fi; \
		fi; \
		archive="$$staging/$$name-$$version-$$platform.zip"; \
		(cd "$$bundle" && zip -q -r "$$archive" .); \
		mv "$$archive" "$$output/"; \
	done

check:
	@set -eu; \
	name=$$(jq -er .name plugin.json); \
	version=$$(jq -er .version plugin.json); \
	for platform in $(PLATFORMS) any; do \
		entries=$$(unzip -Z -1 "dist/$$name-$$version-$$platform.zip"); \
		if printf '%s\n' "$$entries" | grep -Fxq assets/icon.svg; then \
			printf '%s\n' "$$entries" | grep -Fxq assets/icon.png; \
		fi; \
	done
