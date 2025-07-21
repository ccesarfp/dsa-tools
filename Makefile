APP_NAME := dsa-tools
CMD_DIR := ./cmd/$(APP_NAME)
BUILD_NAME := $(APP_NAME)-build
BIN_DIR := bin

GOOS := $(shell go env GOOS)
GOARCH := $(shell go env GOARCH)
CGO_ENABLED := 0

.PHONY: all
all: build

.PHONY: build
build:
	@go build -o $(BIN_DIR)/$(APP_NAME) $(CMD_DIR)/*.go

.PHONY: build-docker
build-docker:
	@echo "Building for OS=$(GOOS), ARCH=$(GOARCH)"
	@docker build \
		--build-arg TARGETOS=$(GOOS) \
		--build-arg TARGETARCH=$(GOARCH) \
		--build-arg CGO_ENABLED=$(CGO_ENABLED) \
		-t $(BUILD_NAME) .

	@docker container create --name temp $(BUILD_NAME)
	@docker container cp temp:/app/bin ./bin
	@docker container rm temp
	@docker image rm $(BUILD_NAME)

.PHONY: clean
clean:
	@rm -rf $(BIN_DIR)

.PHONY: test
test:
	@go test ./...

.PHONY: help
help:
	@echo "Makefile commands:"
	@echo "  make             - Build the binary"
	@echo "  make build       - Compile the binary para host"
	@echo "  make build-docker- Build the binary using Dockerfile"
	@echo "  make clean       - Remove binary"
