# Dashboard API 路由文档

## 基础路径
所有API都需要在 `/api/dashboard` 前缀下，并且需要JWT认证。

## 仪表盘管理 API

### 1. 创建仪表盘
- **URL**: `POST /api/dashboard`
- **认证**: 需要
- **请求体**:
```json
{
  "name": "仪表盘名称",
  "description": "仪表盘描述",
  "layout_config": {},
  "is_public": false
}
```
- **响应**:
```json
{
  "message": "表盘创建成功",
  "id": 1
}
```

### 2. 获取仪表盘列表
- **URL**: `GET /api/dashboard`
- **认证**: 需要
- **查询参数**:
  - `page`: 页码 (默认: 1)
  - `page_size`: 每页数量 (默认: 20)
  - `search`: 搜索关键词
- **响应**:
```json
{
  "dashboards": [...],
  "total": 10,
  "page": 1,
  "page_size": 20
}
```

### 3. 获取仪表盘详情
- **URL**: `GET /api/dashboard/:id`
- **认证**: 需要
- **响应**:
```json
{
  "dashboard": {
    "id": 1,
    "name": "仪表盘名称",
    "description": "描述",
    "layout_config": {},
    "is_public": false,
    "created_by": 1,
    "created_at": "2023-01-01T00:00:00Z",
    "updated_at": "2023-01-01T00:00:00Z"
  }
}
```

### 4. 更新仪表盘
- **URL**: `PUT /api/dashboard/:id`
- **认证**: 需要
- **请求体**:
```json
{
  "name": "更新的名称",
  "description": "更新的描述",
  "layout_config": {},
  "is_public": false
}
```

### 5. 删除仪表盘
- **URL**: `DELETE /api/dashboard/:id`
- **认证**: 需要
- **响应**:
```json
{
  "message": "表盘删除成功"
}
```

## 图表管理 API

### 1. 创建图表
- **URL**: `POST /api/dashboard/:dashboard_id/charts`
- **认证**: 需要
- **请求体**:
```json
{
  "title": "图表标题",
  "description": "图表描述",
  "chart_type": "line|bar|pie|table",
  "query_id": 1,
  "query_config": {},
  "chart_config": {},
  "position_x": 0,
  "position_y": 0,
  "width": 6,
  "height": 4,
  "refresh_interval": 300
}
```

### 2. 获取图表详情
- **URL**: `GET /api/dashboard/charts/:id`
- **认证**: 需要

### 3. 更新图表
- **URL**: `PUT /api/dashboard/charts/:id`
- **认证**: 需要

### 4. 删除图表
- **URL**: `DELETE /api/dashboard/charts/:id`
- **认证**: 需要

### 5. 执行图表查询
- **URL**: `POST /api/dashboard/charts/:id/execute`
- **认证**: 需要
- **响应**:
```json
{
  "data": {
    "columns": ["name", "value"],
    "data": [{"name": "示例", "value": 100}],
    "total": 1
  },
  "from_cache": false,
  "execution_time": 100
}
```

## 权限说明
- 用户只能操作自己创建的仪表盘和图表
- 公开的仪表盘可以被其他用户查看，但不能修改
- 所有API都需要在请求头中包含有效的JWT token: `Authorization: Bearer <token>`