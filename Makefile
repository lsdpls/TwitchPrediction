-include .env
export

CLIENT_ID     ?=
CLIENT_SECRET ?=
LDFLAGS       := -X main.clientID=$(CLIENT_ID) -X main.clientSecret=$(CLIENT_SECRET)
BUILD_DIR     := build

.PHONY: all build build-win build-win-arm dev run clean test test-fuzz

all: build

build:
	@[ -n "$(CLIENT_ID)" ]     || { echo "CLIENT_ID not set (add to .env)"; exit 1; }
	@[ -n "$(CLIENT_SECRET)" ] || { echo "CLIENT_SECRET not set (add to .env)"; exit 1; }
	wails build -ldflags "$(LDFLAGS)"
	@echo "Built: $(BUILD_DIR)"

build-win:
	@[ -n "$(CLIENT_ID)" ]     || { echo "CLIENT_ID not set (add to .env)"; exit 1; }
	@[ -n "$(CLIENT_SECRET)" ] || { echo "CLIENT_SECRET not set (add to .env)"; exit 1; }
	wails build -platform windows/amd64 -ldflags "$(LDFLAGS)"
	@echo "Built: $(BUILD_DIR)"

build-win-arm:
	@[ -n "$(CLIENT_ID)" ]     || { echo "CLIENT_ID not set (add to .env)"; exit 1; }
	@[ -n "$(CLIENT_SECRET)" ] || { echo "CLIENT_SECRET not set (add to .env)"; exit 1; }
	wails build -platform windows/arm64 -ldflags "$(LDFLAGS)"
	@echo "Built: $(BUILD_DIR)"

dev:
	@[ -n "$(CLIENT_ID)" ]     || { echo "CLIENT_ID not set (add to .env)"; exit 1; }
	@[ -n "$(CLIENT_SECRET)" ] || { echo "CLIENT_SECRET not set (add to .env)"; exit 1; }
	wails dev -ldflags "$(LDFLAGS)"

test:
	go test -race -count=1 ./...

test-fuzz:
	go test -fuzz=Fuzz -fuzztime=30s ./internal/server/
	go test -fuzz=Fuzz -fuzztime=30s ./internal/eventsub/

clean:
	rm -rf $(BUILD_DIR)
