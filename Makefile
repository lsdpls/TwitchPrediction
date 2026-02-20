-include .env
export

CLIENT_ID     ?=
CLIENT_SECRET ?=
BUILD_DIR     := build
BINARY        := $(BUILD_DIR)/twitchpredict

.PHONY: all build build-win build-win-arm run clean

all: build

build:
	@[ -n "$(CLIENT_ID)" ]     || { echo "CLIENT_ID not set (add to .env)"; exit 1; }
	@[ -n "$(CLIENT_SECRET)" ] || { echo "CLIENT_SECRET not set (add to .env)"; exit 1; }
	@mkdir -p $(BUILD_DIR)
	go build -ldflags="-X main.clientID=$(CLIENT_ID) -X main.clientSecret=$(CLIENT_SECRET)" -o $(BINARY) .
	@echo "Built: $(BINARY)"

build-win:
	@[ -n "$(CLIENT_ID)" ]     || { echo "CLIENT_ID not set (add to .env)"; exit 1; }
	@[ -n "$(CLIENT_SECRET)" ] || { echo "CLIENT_SECRET not set (add to .env)"; exit 1; }
	@mkdir -p $(BUILD_DIR)
	GOOS=windows GOARCH=amd64 go build -ldflags="-X main.clientID=$(CLIENT_ID) -X main.clientSecret=$(CLIENT_SECRET)" -o $(BUILD_DIR)/twitchpredict.exe .
	@echo "Built: $(BUILD_DIR)/twitchpredict.exe"

build-win-arm:
	@[ -n "$(CLIENT_ID)" ]     || { echo "CLIENT_ID not set (add to .env)"; exit 1; }
	@[ -n "$(CLIENT_SECRET)" ] || { echo "CLIENT_SECRET not set (add to .env)"; exit 1; }
	@mkdir -p $(BUILD_DIR)
	GOOS=windows GOARCH=arm64 go build -ldflags="-X main.clientID=$(CLIENT_ID) -X main.clientSecret=$(CLIENT_SECRET)" -o $(BUILD_DIR)/twitchpredict-arm64.exe .
	@echo "Built: $(BUILD_DIR)/twitchpredict-arm64.exe"

run: build
	@cd $(BUILD_DIR) && ./twitchpredict

clean:
	rm -rf $(BUILD_DIR)
