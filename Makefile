# Nebula CLI Makefile

VERSION ?= 0.1.0
BUILD_TIME := $(shell date -u '+%Y-%m-%d_%H:%M:%S')
LDFLAGS := -ldflags "-X github.com/nebula-io/nebula-cli/cmd.Version=$(VERSION) -X github.com/nebula-io/nebula-cli/cmd.BuildTime=$(BUILD_TIME)"

.PHONY: build test clean release

# 默认目标
all: build

# 构建
build:
	go build $(LDFLAGS) -o nebula .

# 测试
test:
	go test ./...

# 清理
clean:
	rm -f nebula
	rm -rf dist/

# 跨平台编译
release: clean
	@mkdir -p dist
	GOOS=darwin GOARCH=amd64 go build $(LDFLAGS) -o dist/nebula-darwin-amd64 .
	GOOS=darwin GOARCH=arm64 go build $(LDFLAGS) -o dist/nebula-darwin-arm64 .
	GOOS=linux GOARCH=amd64 go build $(LDFLAGS) -o dist/nebula-linux-amd64 .
	GOOS=linux GOARCH=arm64 go build $(LDFLAGS) -o dist/nebula-linux-arm64 .
	GOOS=windows GOARCH=amd64 go build $(LDFLAGS) -o dist/nebula-windows-amd64.exe .
	@echo "Release binaries created in dist/"
	@ls -la dist/

# 安装到本地
install: build
	cp nebula /usr/local/bin/

# 帮助
help:
	@echo "Available targets:"
	@echo "  build   - Build the CLI"
	@echo "  test    - Run tests"
	@echo "  clean   - Clean build artifacts"
	@echo "  release - Cross-compile for all platforms"
	@echo "  install - Install to /usr/local/bin"
