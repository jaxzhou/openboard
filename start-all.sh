#!/bin/bash

# 全栈服务启动脚本 - 同时启动前端和后端
echo "============================================="
echo "           全栈服务启动脚本                   "
echo "============================================="

sCRIPT_DIR="$(dirname "$0")"
FRONTEND_SCRIPT="$sCRIPT_DIR/start-frontend.sh"
BACKEND_SCRIPT="$sCRIPT_DIR/start-backend.sh"

# 检查子脚本是否存在
if [ ! -f "$FRONTEND_SCRIPT" ]; then
    echo "错误: 前端启动脚本 $FRONTEND_SCRIPT 不存在"
    exit 1
fi

if [ ! -f "$BACKEND_SCRIPT" ]; then
    echo "错误: 后端启动脚本 $BACKEND_SCRIPT 不存在"
    exit 1
fi

# 检查子脚本是否有执行权限
if [ ! -x "$FRONTEND_SCRIPT" ]; then
    echo "警告: 前端启动脚本没有执行权限，正在添加..."
    chmod +x "$FRONTEND_SCRIPT"
fi

if [ ! -x "$BACKEND_SCRIPT" ]; then
    echo "警告: 后端启动脚本没有执行权限，正在添加..."
    chmod +x "$BACKEND_SCRIPT"
fi

# 显示启动信息
echo "准备同时启动前端和后端服务..."
echo "前端服务将运行在 http://localhost:3000"
echo "后端服务将运行在 http://localhost:8000"
echo "============================================="
echo "提示: 按 Ctrl+C 停止所有服务"
echo "============================================="

# 创建临时文件用于存储PID
FRONTEND_PID_FILE=$(mktemp)
BACKEND_PID_FILE=$(mktemp)

# 清理函数
cleanup() {
    echo "\n正在停止所有服务..."
    
    # 停止前端服务
    if [ -f "$FRONTEND_PID_FILE" ]; then
        FRONTEND_PID=$(cat "$FRONTEND_PID_FILE")
        if ps -p "$FRONTEND_PID" > /dev/null; then
            echo "停止前端服务..."
            kill -INT "$FRONTEND_PID" 2>/dev/null
        fi
        rm -f "$FRONTEND_PID_FILE"
    fi
    
    # 停止后端服务
    if [ -f "$BACKEND_PID_FILE" ]; then
        BACKEND_PID=$(cat "$BACKEND_PID_FILE")
        if ps -p "$BACKEND_PID" > /dev/null; then
            echo "停止后端服务..."
            kill -INT "$BACKEND_PID" 2>/dev/null
        fi
        rm -f "$BACKEND_PID_FILE"
    fi
    
    echo "所有服务已停止"
    exit 0
}

# 捕获信号
trap cleanup SIGINT SIGTERM

# 配置Go代理环境变量以避免timeout问题
export GOPROXY=https://goproxy.cn,direct
export GOPROXY_TIMEOUT=30s

# 启动后端服务并记录PID
echo "启动后端服务..."
echo "使用Go代理: $GOPROXY"
("$BACKEND_SCRIPT" & echo $! > "$BACKEND_PID_FILE") &
BACKEND_LAUNCHER_PID=$!

# 等待后端服务启动
sleep 2

# 启动前端服务并记录PID
echo "启动前端服务..."
("$FRONTEND_SCRIPT" & echo $! > "$FRONTEND_PID_FILE") &
FRONTEND_LAUNCHER_PID=$!

# 等待启动器进程完成
wait "$FRONTEND_LAUNCHER_PID" "$BACKEND_LAUNCHER_PID"

# 检查服务是否成功启动
if [ ! -s "$BACKEND_PID_FILE" ]; then
    echo "错误: 后端服务启动失败"
fi

if [ ! -s "$FRONTEND_PID_FILE" ]; then
    echo "错误: 前端服务启动失败"
fi

# 如果两个服务都启动失败，则退出
if [ ! -s "$BACKEND_PID_FILE" ] && [ ! -s "$FRONTEND_PID_FILE" ]; then
    cleanup
fi

echo "============================================="
echo "服务启动完成!"
echo "前端: http://localhost:3000"
echo "后端: http://localhost:8000"
echo "按 Ctrl+C 停止所有服务"
echo "============================================="

# 等待任意一个服务退出
if [ -s "$FRONTEND_PID_FILE" ]; then
    FRONTEND_PID=$(cat "$FRONTEND_PID_FILE")
    wait "$FRONTEND_PID" 2>/dev/null &
fi

if [ -s "$BACKEND_PID_FILE" ]; then
    BACKEND_PID=$(cat "$BACKEND_PID_FILE")
    wait "$BACKEND_PID" 2>/dev/null &
fi

# 等待信号或所有子进程退出
wait

# 清理
cleanup
