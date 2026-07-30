# 定义变量，方便后续修改
APP_NAME = ssh-mcp-server
GO = go
GOFLAGS = -v
# 将所有可执行文件集中到仓库根目录下的 bin 目录
BIN_DIR = ../bin
BIN = $(BIN_DIR)/$(APP_NAME)

# 默认执行的目标（直接输入 make 时运行的命令）
.DEFAULT_GOAL := build

# 1. 编译代码
build:
	@echo "🔨 正在编译 $(APP_NAME)..."
	@mkdir -p $(BIN_DIR)
	$(GO) build $(GOFLAGS) -o $(BIN) main.go
	@echo "✅ 编译完成！可执行文件: $(BIN)"

# 2. 运行程序（带上默认的启动参数）
run: build
	@echo "🚀 正在启动 $(APP_NAME)..."
	$(BIN) --host 127.0.0.1 --username root --password "test123"

# 3. 代码格式化和静态检查
lint:
	@echo "🔍 正在检查代码格式..."
	gofmt -w .
	@echo "✅ 检查完成！"

# 4. 测试（如果你后续写了 _test.go 文件，这个命令会自动跑测试）
test:
	@echo "🧪 正在运行测试..."
	$(GO) test $(GOFLAGS) ./...

# 5. 清理编译生成的文件
clean:
	@echo "🧹 正在清理..."
	rm -f $(BIN)
	@echo "✅ 清理完成！"

# 声明这些是伪目标，防止和同名文件冲突
.PHONY: build run lint test clean