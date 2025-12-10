# OpenBoard API 使用手册

本文档提供了使用OpenBoard数据分析与可视化平台API的详细指南，包括身份验证方法、请求示例和最佳实践。

## 目录

- [快速开始](#快速开始)
- [身份验证](#身份验证)
  - [获取访问令牌](#获取访问令牌)
  - [使用访问令牌](#使用访问令牌)
  - [令牌过期和刷新](#令牌过期和刷新)
- [API调用指南](#api调用指南)
  - [请求格式](#请求格式)
  - [响应格式](#响应格式)
  - [分页](#分页)
  - [过滤](#过滤)
- [常见操作示例](#常见操作示例)
  - [创建数据源](#创建数据源)
  - [执行SQL查询](#执行sql查询)
  - [创建图表](#创建图表)
  - [创建仪表板](#创建仪表板)
  - [批量操作](#批量操作)
- [错误处理](#错误处理)
- [性能优化](#性能优化)
- [安全最佳实践](#安全最佳实践)

## 快速开始

### 1. 安装依赖

在开始使用API之前，确保您的环境中已安装以下工具：

- HTTP客户端（如Postman、curl）
- 基本的JSON处理能力

### 2. 基本URL

所有API请求的基本URL格式为：

```
http(s)://[your-domain]/api/v1/
```

例如，在开发环境中可能是：

```
http://localhost:8000/api/v1/
```

## 身份验证

OpenBoard API使用JWT（JSON Web Token）进行身份验证。

### 获取访问令牌

要获取访问令牌，请发送POST请求到登录端点：

**请求示例（使用curl）：**

```bash
curl -X POST \
  http://localhost:8000/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin"}'
```

**响应示例：**

```json
{
  "success": true,
  "message": "登录成功",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "username": "admin",
      "email": "admin@example.com",
      "role": "admin"
    }
  }
}
```

### 使用访问令牌

获取令牌后，您需要在所有受保护的API请求中包含它作为Authorization头：

**请求示例（使用curl）：**

```bash
curl -X GET \
  http://localhost:8000/api/v1/dashboards \
  -H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...'
```

### 令牌过期和刷新

当令牌过期时，API将返回401未授权错误。此时，您需要重新登录以获取新的令牌。

## API调用指南

### 请求格式

所有API请求应使用以下格式：

- 使用适当的HTTP方法（GET、POST、PUT、DELETE）
- 设置正确的Content-Type头（通常为application/json）
- 在Authorization头中包含有效的JWT令牌（对于受保护的端点）
- 在请求体中提供必要的参数（对于POST和PUT请求）

### 响应格式

所有API响应都遵循统一的格式：

```json
{
  "success": true/false,
  "message": "操作描述信息",
  "data": { /* 具体数据内容 */ },
  "error": { /* 错误详情，仅在success为false时返回 */ }
}
```

### 分页

对于返回列表数据的API，支持分页功能：

**查询参数：**
- `page`: 当前页码，默认为1
- `page_size`: 每页记录数，默认为10

**请求示例：**

```bash
curl -X GET \
  'http://localhost:8000/api/v1/charts?page=2&page_size=20' \
  -H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...'
```

### 过滤

某些API支持通过查询参数进行过滤：

**请求示例：**

```bash
curl -X GET \
  'http://localhost:8000/api/v1/charts?name=销售&type=line' \
  -H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...'
```

## 常见操作示例

### 创建数据源

**请求示例：**

```bash
curl -X POST \
  http://localhost:8000/api/v1/datasources \
  -H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...' \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "销售数据库",
    "type": "mysql",
    "host": "localhost",
    "port": 3306,
    "username": "root",
    "password": "password",
    "database": "sales",
    "ssl_mode": "disable"
  }'
```

### 执行SQL查询

**请求示例：**

```bash
curl -X POST \
  http://localhost:8000/api/v1/sql-lab/execute \
  -H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...' \
  -H 'Content-Type: application/json' \
  -d '{
    "datasource_id": 1,
    "sql": "SELECT date, SUM(amount) as total FROM orders GROUP BY date ORDER BY date DESC LIMIT 10"
  }'
```

### 创建图表

**请求示例：**

```bash
curl -X POST \
  http://localhost:8000/api/v1/charts \
  -H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...' \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "每日销售额",
    "type": "line",
    "datasource_id": 1,
    "sql": "SELECT date, SUM(amount) as total FROM orders GROUP BY date ORDER BY date DESC LIMIT 30",
    "config": {
      "x_axis": "date",
      "y_axis": "total",
      "title": "每日销售趋势"
    }
  }'
```

### 创建仪表板

**请求示例：**

```bash
curl -X POST \
  http://localhost:8000/api/v1/dashboards \
  -H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...' \
  -H 'Content-Type: application/json' \
  -d '{
    "name": "销售分析仪表板",
    "description": "展示销售业绩的关键指标"
  }'
```

### 添加图表到仪表板

**请求示例：**

```bash
curl -X POST \
  http://localhost:8000/api/v1/dashboards/1/widgets \
  -H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...' \
  -H 'Content-Type: application/json' \
  -d '{
    "chart_id": 1,
    "x": 0,
    "y": 0,
    "width": 12,
    "height": 6,
    "title": "销售趋势"
  }'
```

### 批量操作

#### 批量删除图表

**请求示例：**

```bash
curl -X DELETE \
  http://localhost:8000/api/v1/charts/batch \
  -H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...' \
  -H 'Content-Type: application/json' \
  -d '{"ids": [1, 2, 3]}'
```

#### 批量创建用户（管理员权限）

**请求示例：**

```bash
curl -X POST \
  http://localhost:8000/api/v1/users/batch \
  -H 'Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...' \
  -H 'Content-Type: application/json' \
  -d '{
    "users": [
      {
        "username": "user1",
        "email": "user1@example.com",
        "password": "password123",
        "role": "user"
      },
      {
        "username": "user2",
        "email": "user2@example.com",
        "password": "password123",
        "role": "user"
      }
    ]
  }'
```

## 错误处理

API可能返回以下常见错误类型：

### 400 Bad Request

请求参数错误或格式不正确。检查请求体中的参数是否符合要求。

### 401 Unauthorized

身份验证失败或令牌过期。重新登录以获取新令牌。

### 403 Forbidden

没有足够的权限执行操作。确保您有适当的角色（如管理员）。

### 404 Not Found

请求的资源不存在。检查资源ID是否正确。

### 500 Internal Server Error

服务器内部错误。记录错误信息并联系支持团队。

## 性能优化

1. **使用缓存**：对于频繁访问的数据，使用缓存减少数据库查询
2. **优化SQL查询**：确保SQL查询高效，避免全表扫描
3. **批量操作**：尽可能使用批量API而不是多次单个请求
4. **分页加载**：对大数据集使用分页，避免一次性加载过多数据
5. **限制查询复杂度**：避免过于复杂的SQL查询，可能导致性能问题

## 安全最佳实践

1. **保护令牌**：不要在客户端代码、URL或日志中暴露JWT令牌
2. **使用HTTPS**：在生产环境中始终使用HTTPS
3. **验证输入**：确保所有用户输入都经过验证，防止SQL注入等攻击
4. **遵循最小权限原则**：只授予用户完成工作所需的最小权限
5. **定期更新密码**：建议用户定期更改密码
6. **监控异常活动**：监控API使用情况，检测异常模式

## 客户端库

虽然OpenBoard API可以使用任何HTTP客户端调用，但您也可以考虑使用以下方式简化集成：

1. **REST客户端库**：在您的编程语言中使用标准REST客户端库
2. **自定义封装**：创建适合您项目需求的API封装层

## 支持与反馈

如果您在使用API时遇到问题或有任何建议，请联系我们的支持团队。
