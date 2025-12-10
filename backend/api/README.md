# OpenBoard API 文档

本文档详细介绍了OpenBoard数据分析与可视化平台的后端API接口。

## 目录结构

- [API基础](#api基础)
  - [响应格式](#响应格式)
  - [错误处理](#错误处理)
- [认证相关API](#认证相关api)
- [用户管理API](#用户管理api)
- [数据源管理API](#数据源管理api)
- [SQL Lab API](#sql-lab-api)
- [图表管理API](#图表管理api)
- [仪表板管理API](#仪表板管理api)
- [批量操作API](#批量操作api)

## API基础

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

### 错误处理

常见错误状态码：

- 400: 请求参数错误
- 401: 未授权，请先登录
- 403: 权限不足
- 404: 资源不存在
- 500: 服务器内部错误

## 认证相关API

### 登录

**POST /api/v1/auth/login**

**请求参数**:

```json
{
  "username": "用户名",
  "password": "密码"
}
```

**成功响应**:

```json
{
  "success": true,
  "message": "登录成功",
  "data": {
    "token": "JWT令牌",
    "user": {
      "id": 1,
      "username": "用户名",
      "email": "邮箱",
      "role": "角色"
    }
  }
}
```

### 注册

**POST /api/v1/auth/register**

**请求参数**:

```json
{
  "username": "用户名",
  "email": "邮箱",
  "password": "密码"
}
```

### 登出

**POST /api/v1/auth/logout**

**请求头**:
- Authorization: Bearer {token}

## 用户管理API

### 获取个人资料

**GET /api/v1/user/profile**

**请求头**:
- Authorization: Bearer {token}

### 更新个人资料

**PUT /api/v1/user/profile**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "email": "新邮箱",
  "name": "新名称"
}
```

### 修改密码

**PUT /api/v1/user/password**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "old_password": "旧密码",
  "new_password": "新密码"
}
```

### 管理员用户列表

**GET /api/v1/users**

**请求头**:
- Authorization: Bearer {token} (需要管理员权限)

### 管理员获取用户详情

**GET /api/v1/users/:id**

**请求头**:
- Authorization: Bearer {token} (需要管理员权限)

### 管理员更新用户

**PUT /api/v1/users/:id**

**请求头**:
- Authorization: Bearer {token} (需要管理员权限)

**请求参数**:

```json
{
  "email": "邮箱",
  "role": "角色"
}
```

### 管理员删除用户

**DELETE /api/v1/users/:id**

**请求头**:
- Authorization: Bearer {token} (需要管理员权限)

## 数据源管理API

### 获取数据源列表

**GET /api/v1/datasources**

**请求头**:
- Authorization: Bearer {token}

### 创建数据源

**POST /api/v1/datasources**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "name": "数据源名称",
  "type": "mysql/postgresql",
  "host": "主机地址",
  "port": 3306,
  "username": "用户名",
  "password": "密码",
  "database": "数据库名",
  "ssl_mode": "disable/enable"
}
```

### 获取数据源详情

**GET /api/v1/datasources/:id**

**请求头**:
- Authorization: Bearer {token}

### 更新数据源

**PUT /api/v1/datasources/:id**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "name": "新名称",
  "host": "新主机地址",
  "port": 3306,
  "username": "用户名",
  "password": "密码",
  "database": "数据库名",
  "ssl_mode": "disable/enable"
}
```

### 删除数据源

**DELETE /api/v1/datasources/:id**

**请求头**:
- Authorization: Bearer {token}

### 测试数据源连接

**POST /api/v1/datasources/test**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "type": "mysql/postgresql",
  "host": "主机地址",
  "port": 3306,
  "username": "用户名",
  "password": "密码",
  "database": "数据库名",
  "ssl_mode": "disable/enable"
}
```

### 获取数据源表列表

**GET /api/v1/datasources/:id/tables**

**请求头**:
- Authorization: Bearer {token}

### 获取表结构

**GET /api/v1/datasources/:id/tables/:table/columns**

**请求头**:
- Authorization: Bearer {token}

## SQL Lab API

### 执行SQL查询

**POST /api/v1/sql-lab/execute**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "datasource_id": 1,
  "sql": "SELECT * FROM table LIMIT 100"
}
```

### 获取SQL查询历史

**GET /api/v1/sql-lab/history**

**请求头**:
- Authorization: Bearer {token}

### 获取SQL查询详情

**GET /api/v1/sql-lab/:id**

**请求头**:
- Authorization: Bearer {token}

## 图表管理API

### 获取图表列表

**GET /api/v1/charts**

**请求头**:
- Authorization: Bearer {token}

### 创建图表

**POST /api/v1/charts**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "name": "图表名称",
  "type": "line/bar/pie/table",
  "datasource_id": 1,
  "sql": "SELECT * FROM table",
  "config": {
    "x_axis": "column1",
    "y_axis": "column2"
  }
}
```

### 获取图表详情

**GET /api/v1/charts/:id**

**请求头**:
- Authorization: Bearer {token}

### 更新图表

**PUT /api/v1/charts/:id**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "name": "新名称",
  "type": "line/bar/pie/table",
  "sql": "新SQL查询",
  "config": {
    "x_axis": "column1",
    "y_axis": "column2"
  }
}
```

### 删除图表

**DELETE /api/v1/charts/:id**

**请求头**:
- Authorization: Bearer {token}

### 执行图表查询

**GET /api/v1/charts/:id/data**

**请求头**:
- Authorization: Bearer {token}

## 仪表板管理API

### 获取仪表板列表

**GET /api/v1/dashboards**

**请求头**:
- Authorization: Bearer {token}

### 创建仪表板

**POST /api/v1/dashboards**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "name": "仪表板名称",
  "description": "仪表板描述"
}
```

### 获取仪表板详情

**GET /api/v1/dashboards/:id**

**请求头**:
- Authorization: Bearer {token}

### 更新仪表板

**PUT /api/v1/dashboards/:id**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "name": "新名称",
  "description": "新描述"
}
```

### 删除仪表板

**DELETE /api/v1/dashboards/:id**

**请求头**:
- Authorization: Bearer {token}

### 复制仪表板

**POST /api/v1/dashboards/:id/duplicate**

**请求头**:
- Authorization: Bearer {token}

### 创建仪表板部件

**POST /api/v1/dashboards/:dashboard_id/widgets**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "chart_id": 1,
  "x": 0,
  "y": 0,
  "width": 12,
  "height": 6,
  "title": "部件标题"
}
```

### 更新仪表板部件

**PUT /api/v1/dashboards/:dashboard_id/widgets/:widget_id**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "x": 0,
  "y": 0,
  "width": 12,
  "height": 6,
  "title": "新标题"
}
```

### 删除仪表板部件

**DELETE /api/v1/dashboards/:dashboard_id/widgets/:widget_id**

**请求头**:
- Authorization: Bearer {token}

## 批量操作API

### 用户批量操作

#### 批量创建用户

**POST /api/v1/users/batch**

**请求头**:
- Authorization: Bearer {token} (需要管理员权限)

**请求参数**:

```json
{
  "users": [
    {
      "username": "用户名1",
      "email": "邮箱1",
      "password": "密码1",
      "role": "角色1"
    },
    {
      "username": "用户名2",
      "email": "邮箱2",
      "password": "密码2",
      "role": "角色2"
    }
  ]
}
```

#### 批量更新用户

**PUT /api/v1/users/batch**

**请求头**:
- Authorization: Bearer {token} (需要管理员权限)

**请求参数**:

```json
{
  "users": [
    {
      "id": 1,
      "email": "新邮箱1",
      "role": "新角色1"
    },
    {
      "id": 2,
      "email": "新邮箱2",
      "role": "新角色2"
    }
  ]
}
```

#### 批量删除用户

**DELETE /api/v1/users/batch**

**请求头**:
- Authorization: Bearer {token} (需要管理员权限)

**请求参数**:

```json
{
  "ids": [1, 2, 3]
}
```

#### 批量获取用户

**POST /api/v1/users/batch/ids**

**请求头**:
- Authorization: Bearer {token} (需要管理员权限)

**请求参数**:

```json
{
  "ids": [1, 2, 3]
}
```

### 图表批量操作

#### 批量创建图表

**POST /api/v1/charts/batch**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "charts": [
    {
      "name": "图表1",
      "type": "line",
      "datasource_id": 1,
      "sql": "SELECT * FROM table1",
      "config": {}
    },
    {
      "name": "图表2",
      "type": "bar",
      "datasource_id": 1,
      "sql": "SELECT * FROM table2",
      "config": {}
    }
  ]
}
```

#### 批量更新图表

**PUT /api/v1/charts/batch**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "charts": [
    {
      "id": 1,
      "name": "新名称1",
      "config": {}
    },
    {
      "id": 2,
      "name": "新名称2",
      "config": {}
    }
  ]
}
```

#### 批量删除图表

**DELETE /api/v1/charts/batch**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "ids": [1, 2, 3]
}
```

#### 批量获取图表

**POST /api/v1/charts/batch/ids**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "ids": [1, 2, 3]
}
```

### 仪表板批量操作

#### 批量获取仪表板

**POST /api/v1/dashboards/batch/ids**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "ids": [1, 2, 3]
}
```

#### 批量删除仪表板

**DELETE /api/v1/dashboards/batch**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "ids": [1, 2, 3]
}
```

#### 批量更新仪表板

**PUT /api/v1/dashboards/batch**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "dashboards": [
    {
      "id": 1,
      "name": "新名称1",
      "description": "新描述1"
    },
    {
      "id": 2,
      "name": "新名称2",
      "description": "新描述2"
    }
  ]
}
```

#### 批量复制仪表板

**POST /api/v1/dashboards/batch/duplicate**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "ids": [1, 2, 3]
}
```

### 数据源批量操作

#### 批量创建数据源

**POST /api/v1/datasources/batch**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "datasources": [
    {
      "name": "数据源1",
      "type": "mysql",
      "host": "host1",
      "port": 3306,
      "username": "user1",
      "password": "pass1",
      "database": "db1"
    },
    {
      "name": "数据源2",
      "type": "postgresql",
      "host": "host2",
      "port": 5432,
      "username": "user2",
      "password": "pass2",
      "database": "db2"
    }
  ]
}
```

#### 批量更新数据源

**PUT /api/v1/datasources/batch**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "datasources": [
    {
      "id": 1,
      "name": "新名称1",
      "host": "newhost1"
    },
    {
      "id": 2,
      "name": "新名称2",
      "host": "newhost2"
    }
  ]
}
```

#### 批量删除数据源

**DELETE /api/v1/datasources/batch**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "ids": [1, 2, 3]
}
```

#### 批量获取数据源

**POST /api/v1/datasources/batch/ids**

**请求头**:
- Authorization: Bearer {token}

**请求参数**:

```json
{
  "ids": [1, 2, 3]
}
```
