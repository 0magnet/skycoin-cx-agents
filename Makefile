.DEFAULT_GOAL := help
.PHONY: cx cx-wasm tools vet test-go test test-wasm test-tui replay check help

export GOWORK := off
BUILD := build/microagents
CX_PACKAGE := github.com/skycoin/skycoin-cx/t11-cx-command-cx

cx: ## Build cx at the skycoin-cx version go.mod pins into build/microagents/cx
	go build -o $(BUILD)/cx $(CX_PACKAGE)

cx-wasm: ## Build cx for js/wasm at the pinned version into build/microagents/cx.wasm
	GOOS=js GOARCH=wasm go build -o $(BUILD)/cx.wasm $(CX_PACKAGE)

tools: ## Build backendstore and codingbench (one program) into build/microagents
	go build -o $(BUILD)/backendstore ./microagents-cx.tools
	cp $(BUILD)/backendstore $(BUILD)/codingbench

vet: ## Run go vet on the module
	go vet ./...

test-go: cx ## Run the Go tests of backendstore and codingbench, with the pinned cx for the harness tests
	go test ./...

test: ## Run every agent test with run-tests.sh on native cx (CX= or SKYCOIN_CX_DIR= name another cx)
	sh microagents-cx.tools/run-tests.sh

test-wasm: cx-wasm ## Run every agent test on cx.wasm under Node
	CX=microagents-cx.tools/cx-wasm.sh CX_WASM=$(BUILD)/cx.wasm sh microagents-cx.tools/run-tests.sh

test-tui: ## Replay each agent through cx-tui and compare the output
	sh cxtui-cx.tools/run-tests.sh

replay: ## Replay the scripted stub runs of the coding benchmark only
	TESTS=codingbench/ sh microagents-cx.tools/run-tests.sh

check: vet test-go test test-wasm test-tui ## Everything CI runs on linux

help: ## Show this help
	@awk -F':.*## ' '/^[a-z-]+:.*## / { printf "%-10s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
