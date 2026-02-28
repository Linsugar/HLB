.PHONY: run build test clean

# 运行开发服务器
run:
	go run cmd/main.go

# 编译
build:
	go build -o bin/server cmd/main.go

# 运行测试
test:
	go test -v ./...

# 清理
clean:
	rm -rf bin/

# 安装依赖
deps:
	go mod download
	go mod tidy

# 格式化代码
fmt:
	go fmt ./...

# 代码检查
lint:
	golangci-lint run

# 生成swagger文档
swagger:
	swag init -g cmd/main.go
