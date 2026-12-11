SHELL := /bin/bash
.SHELLFLAGS := -euo pipefail -c

GO ?= go

.PHONY: test build go-test fmt-check web web-install web-test e2e fixtures notices snapshot site site-check site-assets

test: web-test go-test

build: web
	$(GO) build -trimpath -o bin/tfviz ./cmd/tfviz

go-test: web fmt-check
	$(GO) vet ./...
	$(GO) test ./...

fmt-check:
	@unformatted=$$(gofmt -l $$($(GO) list -f '{{.Dir}}' ./... 2>/dev/null) </dev/null); \
	if [ -n "$$unformatted" ]; then echo "gofmt needed:"; echo "$$unformatted"; exit 1; fi

# Builds the interface bundle and places it where the Go renderer embeds it.
web: web-install
	cd web && pnpm run build
	mkdir -p internal/report/html/dist
	cp web/dist/tfviz.js web/dist/tfviz.css web/dist/THIRD_PARTY_NOTICES.txt internal/report/html/dist/

web-install:
	cd web && pnpm install --frozen-lockfile

web-test: web-install
	cd web && pnpm run schema:check
	cd web && pnpm run typecheck
	cd web && pnpm run lint
	cd web && pnpm run test

# Regenerates THIRD_PARTY_NOTICES.md for the binary and embedded web bundle.
notices: web
	$(GO) run ./scripts/notices

# Builds release archives locally without publishing anything.
snapshot: web
	goreleaser release --snapshot --clean --skip=sbom

# Opens generated reports over file:// in Chromium, Firefox and WebKit.
# First run: (cd web && pnpm exec playwright install chromium firefox webkit)
e2e: web
	cd web && pnpm run e2e

# Regenerates producer JSON for the synthetic stack. Needs terraform and tofu.
# Only `init` touches the network (provider download); no AWS calls are made.
fixtures:
	$(GO) run ./scripts/fixturegen -tool terraform -out testdata/producer/terraform-1.16
	$(GO) run ./scripts/fixturegen -tool tofu -out testdata/producer/opentofu-1.13
	$(GO) run ./scripts/fixturegen -tool terraform -stack testdata/stacks/aws-platform -out testdata/producer/terraform-1.16-platform
	$(GO) run ./scripts/fixturegen -tool tofu -stack testdata/stacks/aws-platform -out testdata/producer/opentofu-1.13-platform

# Renders the website (site/) into site/public and the host configuration.
site:
	$(GO) run ./scripts/site

# Fails if the committed site output is out of date.
site-check:
	$(GO) run ./scripts/site -check

# Regenerates the site's demo reports and screenshots, then the site.
# Needs the unzipped AWS Architecture Icons pack: make site-assets ICONS=~/aws-icons
site-assets: web
	cd web && pnpm exec node scripts/site-assets.mjs --icons "$(ICONS)"
	$(GO) run ./scripts/site
