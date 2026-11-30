.DEFAULT_GOAL := build

PLATFORMS ?= linux/amd64 linux/arm64

.PHONY: build test frontend

build: frontend
	sh scripts/package.sh $(PLATFORMS)

frontend: node_modules/.vk-alerts-installed
	npm run build

test: node_modules/.vk-alerts-installed
	npm run typecheck
	go test -mod=readonly ./...

node_modules/.vk-alerts-installed: package.json package-lock.json
	npm ci --ignore-scripts --no-fund --no-audit
	touch $@
