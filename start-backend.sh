#!/bin/bash

# 后端服务启动脚本
echo "============================================="
echo "          后端服务启动脚本                   "
echo "============================================="

# 进入后端目录
cd "$(dirname "$0")/backend" || {
    echo "错误: 无法进入后端目录"
    exit 1
}

# 检查Go版本
echo "检查Go版本..."
if ! command -v go &> /dev/null; then
    echo "错误: Go未安装，请先安装Go"
    exit 1
fi

GO_VERSION=$(go version)
echo "Go版本: $GO_VERSION"

# 检查Go版本是否满足要求
GO_MAJOR_MINOR=$(go version | awk '{print $3}' | sed 's/go//')
REQUIRED_VERSION="1.20"

if [ "$(printf '%s\n' "$REQUIRED_VERSION" "$GO_MAJOR_MINOR" | sort -V | head -n1)" != "$REQUIRED_VERSION" ]; then
    echo "警告: Go版本 $GO_MAJOR_MINOR 可能低于推荐版本 $REQUIRED_VERSION"
    echo "建议安装 Go $REQUIRED_VERSION 或更高版本"
fi

# 配置Go代理以避免proxy.golang.org超时
echo "配置Go代理..."
export GOPROXY=https://goproxy.cn,direct
export GOPROXY_TIMEOUT=30s

# 下载Go依赖
echo "下载Go依赖..."
echo "使用代理: $GOPROXY"
go mod tidy || {
    echo "警告: go mod tidy 失败，尝试使用 -e 参数忽略错误"
    go mod tidy -e
}
go mod download || {
    echo "错误: 依赖下载失败，尝试以下解决方案:"
    echo "1. 检查网络连接"
    echo "2. 尝试其他Go代理: export GOPROXY=https://mirrors.aliyun.com/goproxy/"
    echo "3. 或使用: export GOPROXY=direct 直接从源下载"
    exit 1
}

# 检查环境变量文件
if [ ! -f ".env" ]; then
    if [ -f ".env.example" ]; then
        echo "警告: .env文件不存在，从.env.example复制创建"
        cp .env.example .env
        echo "请根据需要修改 .env 文件中的配置"
    else
        echo "警告: .env和.env.example文件都不存在"
        echo "请确保数据库等配置正确"
    fi
fi

# 启动后端服务
echo "启动后端服务..."
echo "后端服务将运行在 http://localhost:8000"
echo "按 Ctrl+C 停止服务"
echo "============================================="
# 直接在当前backend目录运行go命令
GO111MODULE=on go run main.go
