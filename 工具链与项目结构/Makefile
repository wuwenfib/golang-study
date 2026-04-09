# Makefile：把常用命令串起来
# 对应文章第七节
#
# 使用方法：
#   make build    构建 03_build 示例
#   make test     运行所有测试
#   make vet      静态检查
#   make fmt      格式化代码
#   make ci       完整 CI 流程

GO := "/c/Program Files/Go/bin/go"
GOFLAGS := -ldflags "-X main.version=1.0.0 -X main.buildTime=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)"

.PHONY: build test vet fmt generate clean ci

build:
	$(GO) build $(GOFLAGS) -o bin/server ./03_build

test:
	$(GO) test -race -cover ./...

vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

generate:
	$(GO) generate ./...

clean:
	rm -rf bin/

# 一键 CI：格式检查 → vet → 测试 → 构建
ci: fmt vet test build
	@echo "✅ CI 全部通过"
