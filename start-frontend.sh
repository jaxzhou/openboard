#!/bin/bash

# 前端服务启动脚本
echo "============================================="
echo "          前端服务启动脚本                   "
echo "============================================="

# 进入前端目录
cd "$(dirname "$0")/frontend" || {
    echo "错误: 无法进入前端目录"
    exit 1
}

# 检查Node.js版本
echo "检查Node.js版本..."
if ! command -v node &> /dev/null; then
    echo "错误: Node.js未安装，请先安装Node.js"
    exit 1
fi

NODE_VERSION=$(node -v)
echo "Node.js版本: $NODE_VERSION"

# 检查npm版本
echo "检查npm版本..."
if ! command -v npm &> /dev/null; then
    echo "错误: npm未安装，请先安装npm"
    exit 1
fi

NPM_VERSION=$(npm -v)
echo "npm版本: $NPM_VERSION"

# 安装依赖
echo "安装前端依赖..."
npm install
if [ $? -ne 0 ]; then
    echo "错误: 依赖安装失败"
    exit 1
fi

# 启动前端服务
echo "启动前端服务..."
echo "前端服务将运行在 http://localhost:3000"
echo "按 Ctrl+C 停止服务"
echo "============================================="
npm run dev
