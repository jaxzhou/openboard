# OpenBoard 项目

一个基于 Vue3 + Golang + MySQL 的完整项目，包含用户登录注册功能。

## 项目结构

```
openboard/
├── frontend/          # Vue3 前端
├── backend/           # Golang 后端
├── database/          # 数据库脚本
└── README.md
```

## 快速开始

### 后端启动
```bash
cd backend
go mod tidy
go run main.go
```

### 前端启动
```bash
cd frontend
npm install
npm run dev
```

### 数据库
导入 `database/schema.sql` 到 MySQL 数据库。