# cmdfinder Makefile

.PHONY: help build run test vet fmt tidy clean all

# 默认目标：显示帮助
help:
	@echo "cmdfinder - Binary Command Finder"
	@echo ""
	@echo "Usage: make <target>"
	@echo ""
	@echo "Targets:"
	@echo "  build        构建二进制到 bin/cmdfinder"
	@echo "  run          直接运行应用"
	@echo "  test         运行所有测试"
	@echo "  test-v       运行测试（详细输出）"
	@echo "  vet          静态分析"
	@echo "  fmt          代码格式化"
	@echo "  tidy         依赖管理"
	@echo "  clean        清除缓存和构建产物"
	@echo "  all          执行 fmt, tidy, vet, test, build"
	@echo "  help         显示此帮助信息"

# 构建
build:
	go build -o bin/cmdfinder

# 运行
run:
	go run .

# 测试
test:
	go test ./...

test-v:
	go test -v ./...

# 静态分析
vet:
	go vet ./...

# 代码格式化
fmt:
	go fmt ./...

# 依赖管理
tidy:
	go mod tidy

# 清除
clean:
	rm -f bin/cmdfinder
	rm -f coverage.out
	@echo "构建产物已清除"

# 全部执行
all: fmt tidy vet test build
	@echo ""
	@echo "完成！二进制文件: bin/cmdfinder"
