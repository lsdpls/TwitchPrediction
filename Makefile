-include .env
export

CLIENT_ID ?=
LDFLAGS   := -X main.clientID=$(CLIENT_ID)
BUILD_DIR := build

.PHONY: all build build-win build-win-arm dev run clean test test-fuzz

all: build

build:
	@[ -n "$(CLIENT_ID)" ] || { echo "CLIENT_ID not set (add to .env)"; exit 1; }
	wails build -ldflags "$(LDFLAGS)"
	@echo "Built: $(BUILD_DIR)"

build-win:
	@[ -n "$(CLIENT_ID)" ] || { echo "CLIENT_ID not set (add to .env)"; exit 1; }
	wails build -platform windows/amd64 -ldflags "$(LDFLAGS)"
	@echo "Built: $(BUILD_DIR)"

build-win-arm:
	@[ -n "$(CLIENT_ID)" ] || { echo "CLIENT_ID not set (add to .env)"; exit 1; }
	wails build -platform windows/arm64 -ldflags "$(LDFLAGS)"
	@echo "Built: $(BUILD_DIR)"

dev:
	@[ -n "$(CLIENT_ID)" ] || { echo "CLIENT_ID not set (add to .env)"; exit 1; }
	wails dev -ldflags "$(LDFLAGS)"

test:
	go test -race -count=1 ./...

test-fuzz:
	@for func in $$(grep -rh '^func Fuzz' internal/ --include='*_test.go' | sed 's/func \(Fuzz[A-Za-z0-9_]*\).*/\1/'); do \
		pkg=$$(grep -rl "func $$func" internal/ --include='*_test.go' | head -1 | xargs dirname); \
		echo ">>> fuzzing $$func in $$pkg"; \
		go test -fuzz="^$$func$$" -fuzztime=30s ./$$pkg/ || exit 1; \
	done

clean:
	rm -rf $(BUILD_DIR)
