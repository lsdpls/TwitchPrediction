-include .env
export

CLIENT_ID     ?=
CLIENT_SECRET ?=
LDFLAGS       := -X main.clientID=$(CLIENT_ID) -X main.clientSecret=$(CLIENT_SECRET)
BUILD_DIR     := build

.PHONY: all build build-win build-win-arm dev run clean

all: build

build:
	@[ -n "$(CLIENT_ID)" ]     || { echo "CLIENT_ID not set (add to .env)"; exit 1; }
	@[ -n "$(CLIENT_SECRET)" ] || { echo "CLIENT_SECRET not set (add to .env)"; exit 1; }
	wails build -skipbindings -ldflags "$(LDFLAGS)"
	@echo "Built: $(BUILD_DIR)"

build-win:
	@[ -n "$(CLIENT_ID)" ]     || { echo "CLIENT_ID not set (add to .env)"; exit 1; }
	@[ -n "$(CLIENT_SECRET)" ] || { echo "CLIENT_SECRET not set (add to .env)"; exit 1; }
	wails build -skipbindings -platform windows/amd64 -ldflags "$(LDFLAGS)"
	@echo "Built: $(BUILD_DIR)"

build-win-arm:
	@[ -n "$(CLIENT_ID)" ]     || { echo "CLIENT_ID not set (add to .env)"; exit 1; }
	@[ -n "$(CLIENT_SECRET)" ] || { echo "CLIENT_SECRET not set (add to .env)"; exit 1; }
	wails build -skipbindings -platform windows/arm64 -ldflags "$(LDFLAGS)"
	@echo "Built: $(BUILD_DIR)"

dev:
	@[ -n "$(CLIENT_ID)" ]     || { echo "CLIENT_ID not set (add to .env)"; exit 1; }
	@[ -n "$(CLIENT_SECRET)" ] || { echo "CLIENT_SECRET not set (add to .env)"; exit 1; }
	wails dev -skipbindings -ldflags "$(LDFLAGS)"

clean:
	rm -rf $(BUILD_DIR)
