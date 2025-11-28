#!/bin/bash

echo "=== OpenBoard 项目启动脚本 ==="

# 检查是否安装了必要的工具
check_command() {
    if ! command -v $1 &> /dev/null; then
        echo "错误: 未安装 $1，请先安装 $1"
        exit 1
    fi
}

echo "检查依赖..."
check_command "node"
check_command "npm"
check_command "go"
check_command "mysql"

# 启动后端
echo "启动后端服务..."
cd backend
go mod tidy
go run main.go &
BACKEND_PID=$!

# 等待后端启动
sleep 3

# 启动前端
echo "启动前端服务..."
cd ../frontend
npm install
npm run dev &
FRONTEND_PID=$!

echo ""
echo "=== 启动完成 ==="
echo "前端地址: http://localhost:3000"
echo "后端地址: http://localhost:8080"
echo ""
echo "按 Ctrl+C 停止所有服务"

# 等待中断信号
trap 'kill $BACKEND_PID $FRONTEND_PID; exit' INT
wait