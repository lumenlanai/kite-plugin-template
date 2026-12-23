GO ?= go
PLATFORMS := linux-amd64 linux-arm64 darwin-arm64 windows-amd64

PNPM ?= pnpm
VIEW := com.lumenlan.kite/ui/main.html

.PHONY: dev ui build package check

# 把 ui/ 里的示例视图构建成单个 HTML：com.lumenlan.kite/ui/main.html。
ui:
	$(PNPM) --dir ui install --frozen-lockfile
	$(PNPM) --dir ui build

# 打开 http://127.0.0.1:18792/app/ 预览应用。
dev: ui
	$(GO) run . -dev

build:
	mkdir -p bin
	$(GO) build -trimpath -o bin/server .
	mkdir -p examples/connect/bin
	$(GO) build -trimpath -o examples/connect/bin/server ./examples/connect
	@if [ "$$($(GO) env GOOS)" = windows ]; then cp bin/server bin/server.exe; fi

package: ui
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
		cp -R com.lumenlan.kite "$$bundle/"; \
		if [ -d assets ]; then cp -R assets "$$bundle/"; fi; \
		if [ "$$platform" != any ]; then \
			os=$${platform%-*}; arch=$${platform#*-}; \
			mkdir "$$bundle/bin"; \
			CGO_ENABLED=0 GOOS="$$os" GOARCH="$$arch" $(GO) build -trimpath -o "$$bundle/bin/server" .; \
			if [ "$$os" = windows ]; then cp "$$bundle/bin/server" "$$bundle/bin/server.exe"; fi; \
		fi; \
		archive="$$staging/$$name-$$version-$$platform.zip"; \
		(cd "$$bundle" && zip -q -r "$$archive" .); \
		mv "$$archive" "$$output/"; \
	done

check:
	@test -f $(VIEW) || { echo "$(VIEW) is missing: run make ui first" >&2; exit 1; }
	@grep -Eq '<html[^>]*[[:space:]]data-kite-ui=' $(VIEW) || { echo "$(VIEW): the root element must carry data-kite-ui" >&2; exit 1; }
	$(GO) test -count=1 -run '^TestContract$$' .
	@set -eu; \
	name=$$(jq -er .name plugin.json); \
	version=$$(jq -er .version plugin.json); \
	for platform in $(PLATFORMS) any; do \
		set -- "$$@" "dist/$$name-$$version-$$platform.zip"; \
	done; \
	$(GO) run ./cmd/checkicon "$$@"
