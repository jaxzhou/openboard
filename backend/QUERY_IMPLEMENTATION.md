# 数据查询后端实现文档

## 概述

本文档描述了OpenBoard数据查询功能的后端实现，支持多种数据源的统一查询构建和执行。

## 架构设计

### 分层架构

```
Controller Layer (控制器层)
    ↓
Service Layer (服务层)
    ↓
Repository Layer (数据访问层)
    ↓
Database Layer (数据库层)
```

### 核心组件

1. **QueryController** - 查询控制器，处理HTTP请求
2. **QueryService** - 查询服务，实现业务逻辑
3. **QueryRepository** - 查询仓库，处理数据持久化
4. **DatabaseFactory** - 数据库工厂，支持多种数据源

## 支持的数据源

### SQL数据库
- **MySQL** - 完整支持
- **PostgreSQL** - 完整支持  
- **SQLite** - 完整支持
- **SQL Server** - 完整支持
- **Oracle** - 完整支持

### NoSQL数据库
- **MongoDB** - 基础支持（聚合查询受限）
- **Redis** - 有限支持（键值查询）

## API接口

### 查询管理

#### 创建查询
```
POST /api/query
Content-Type: application/json

{
  "title": "查询标题",
  "description": "查询描述",
  "type": "select|aggregate",
  "metadata_id": 1,
  "config": {
    "selectedFields": ["field1", "field2"],
    "filters": [
      {
        "field": "field1",
        "operator": "=",
        "value": "value1"
      }
    ],
    "aggregate": {
      "groupBy": ["field1"],
      "functions": [
        {
          "field": "field2",
          "function": "SUM",
          "alias": "total"
        }
      ]
    }
  },
  "sql": "SELECT field1, SUM(field2) AS total FROM table1 WHERE field1 = 'value1' GROUP BY field1"
}
```

#### 获取查询列表
```
GET /api/query?page=1&page_size=20&metadata_id=1&type=select
```

#### 获取查询详情
```
GET /api/query/:id
```

#### 更新查询
```
PUT /api/query/:id
```

#### 删除查询
```
DELETE /api/query/:id
```

### 查询执行

#### 执行查询
```
POST /api/query/execute
Content-Type: application/json

{
  "sql": "SELECT * FROM table1 WHERE field1 = 'value1'",
  "metadata_id": 1
}
```

#### 验证查询
```
POST /api/query/validate
Content-Type: application/json

{
  "sql": "SELECT * FROM table1 WHERE field1 = 'value1'",
  "metadata_id": 1
}
```

#### 构建SQL
```
POST /api/query/build-sql
Content-Type: application/json

{
  "config": {
    "selectedFields": ["field1", "field2"],
    "filters": [...],
    "aggregate": {...}
  },
  "metadata_id": 1
}
```

## 数据库表结构

### queries 表
```sql
CREATE TABLE queries (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    title VARCHAR(100) NOT NULL,
    description TEXT,
    type VARCHAR(20) NOT NULL,
    metadata_id BIGINT NOT NULL,
    config JSON NOT NULL,
    sql TEXT NOT NULL,
    created_by BIGINT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);
```

### query_execution_history 表
```sql
CREATE TABLE query_execution_history (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    query_id BIGINT,
    executed_by BIGINT NOT NULL,
    sql TEXT NOT NULL,
    execution_time_ms BIGINT,
    result_count BIGINT,
    status VARCHAR(20) NOT NULL,
    error_message TEXT,
    executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## 查询构建逻辑

### 简单查询 (SELECT)
```sql
SELECT field1, field2 
FROM table_name 
WHERE field1 = 'value1' AND field2 > 100
```

### 聚合查询 (AGGREGATE)
```sql
SELECT 
    field1, 
    SUM(field2) AS total, 
    COUNT(field3) AS count
FROM table_name 
WHERE field1 = 'value1' 
GROUP BY field1
```

### 筛选条件支持
- `=` 等于
- `!=` 不等于
- `>` 大于
- `>=` 大于等于
- `<` 小于
- `<=` 小于等于
- `LIKE` 包含
- `NOT LIKE` 不包含
- `IS NULL` 为空
- `IS NOT NULL` 不为空

## 数据源适配

### MySQL适配
```go
func (m *MySQLDatabase) GetConnectionString(ds model.DataSource) string {
    return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
        ds.Username, ds.Password, ds.Host, ds.Port, ds.DbName)
}
```

### PostgreSQL适配
```go
func (p *PostgreSQLDatabase) GetConnectionString(ds model.DataSource) string {
    return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
        ds.Host, ds.Port, ds.Username, ds.Password, ds.DbName)
}
```

### SQL验证策略
- **MySQL/PostgreSQL**: 使用 `EXPLAIN` 验证
- **SQLite**: 使用 `EXPLAIN QUERY PLAN` 验证
- **SQL Server**: 使用 `SET SHOWPLAN_TEXT ON` 验证
- **其他**: 使用 `LIMIT 0` 查询验证

## 安全特性

### SQL注入防护
- 使用参数化查询
- 输入验证和清理
- 权限控制

### 访问控制
- JWT认证
- 用户权限验证
- 数据源访问权限

## 性能优化

### 查询优化
- 自动添加LIMIT限制
- 索引建议
- 查询缓存

### 连接池管理
- 数据库连接复用
- 连接超时设置
- 资源清理

## 错误处理

### 错误类型
- 连接错误
- SQL语法错误
- 权限错误
- 数据类型错误

### 错误响应格式
```json
{
  "error": "详细错误信息",
  "code": "ERROR_CODE",
  "details": {}
}
```

## 监控和日志

### 执行历史
- 查询执行记录
- 性能指标
- 错误统计

### 日志记录
- 查询SQL日志
- 执行时间日志
- 错误日志

## 扩展性

### 新数据源支持
1. 实现 `DatabaseInterface` 接口
2. 在 `DatabaseFactory` 中注册
3. 添加连接字符串逻辑

### 新功能扩展
- 自定义函数支持
- 复杂查询类型
- 查询模板
- 结果缓存

## 部署要求

### 依赖
- Go 1.19+
- 数据库驱动包
- Redis (可选)

### 配置
- 数据库连接配置
- 日志配置
- 安全配置

## 测试

### 单元测试
- Service层测试
- Repository层测试
- Controller层测试

### 集成测试
- API接口测试
- 数据库连接测试
- 端到端测试

这个实现提供了完整的多数据源查询支持，具有良好的扩展性和安全性。