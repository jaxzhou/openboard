package controller

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"openboard-backend/database"
	"openboard-backend/model"
	"openboard-backend/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// MetadataController 元数据控制器
type MetadataController struct {
	metadataService *service.MetadataService
}

// NewMetadataController 创建元数据控制器
func NewMetadataController() *MetadataController {
	return &MetadataController{
		metadataService: &service.MetadataService{},
	}
}

// ScanMetadata 扫描数据源元数据
func (c *MetadataController) ScanMetadata(ctx *gin.Context) {
	var req model.ScanMetadataRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "无效的请求数据",
			"details": err.Error(),
		})
		return
	}

	// 获取当前用户ID
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "用户未认证",
		})
		return
	}

	// 如果指定了数据源ID，检查数据源所有权
	if req.DataSourceID != 0 {
		exists, err := c.checkDataSourceOwnership(req.DataSourceID, userID.(int64))
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": "数据库错误",
			})
			return
		}
		if !exists {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": "数据源不存在",
			})
			return
		}
	}

	result := c.metadataService.ScanMetadata(req)
	if !result.Success {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": result.Message,
		})
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// GetMetadata 获取元数据列表
func (c *MetadataController) GetMetadata(ctx *gin.Context) {
	var req model.GetMetadataRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "无效的查询参数",
			"details": err.Error(),
		})
		return
	}

	// 获取当前用户ID
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "用户未认证",
		})
		return
	}

	// 如果指定了数据源ID，检查数据源所有权
	if req.DataSourceID != 0 {
		exists, err := c.checkDataSourceOwnership(req.DataSourceID, userID.(int64))
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": "数据库错误",
			})
			return
		}
		if !exists {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": "数据源不存在",
			})
			return
		}
	}

	metadata, total, err := c.getMetadata(req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取元数据失败",
		})
		return
	}

	ctx.JSON(http.StatusOK, model.MetadataListResponse{
		Metadata: metadata,
		Total:    total,
	})
}

// GetMetadataDetail 获取元数据详情
func (c *MetadataController) GetMetadataDetail(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的元数据ID",
		})
		return
	}

	// 获取当前用户ID
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "用户未认证",
		})
		return
	}

	metadata, err := c.getMetadataByID(id, userID.(int64))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "元数据不存在",
		})
		return
	}

	// 获取详细的元数据信息，包括列信息
	metadataDetail := c.enhanceMetadataWithColumns(metadata)
	ctx.JSON(http.StatusOK, metadataDetail)
}

// GetMetadataColumns 获取元数据的列信息
func (c *MetadataController) GetMetadataColumns(ctx *gin.Context) {
	tableIDStr := ctx.Param("id")
	tableID, err := strconv.ParseInt(tableIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的表ID",
		})
		return
	}

	// 获取当前用户ID
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "用户未认证",
		})
		return
	}

	// 检查表/视图的所有权
	metadata, err := c.getMetadataByID(tableID, userID.(int64))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "表/视图不存在",
		})
		return
	}

	// 只允许表和视图查询列信息
	if metadata.Type != model.MetadataTypeTable && metadata.Type != model.MetadataTypeView {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "只有表和视图可以查询列信息",
		})
		return
	}

	// 获取列信息
	columns, err := c.getColumnsByTableID(tableID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取列信息失败",
		})
		return
	}

	ctx.JSON(http.StatusOK, model.ColumnListResponse{
		Columns: columns,
		Total:   len(columns),
	})
}

// getDataSourceByID 根据ID获取数据源
func (c *MetadataController) getDataSourceByID(id int64) (model.DataSource, error) {
	var ds model.DataSource
	err := database.DB.QueryRow(
		"SELECT id, name, type, host, port, username, password, db_name FROM data_sources WHERE id = ?",
		id,
	).Scan(&ds.ID, &ds.Name, &ds.Type, &ds.Host, &ds.Port, &ds.Username, &ds.Password, &ds.DbName)
	return ds, err
}

// enhanceMetadataWithColumns 增强元数据信息，添加列详情
func (c *MetadataController) enhanceMetadataWithColumns(metadata model.Metadata) map[string]interface{} {
	result := map[string]interface{}{
		"id":           metadata.ID,
		"data_source_id": metadata.DataSourceID,
		"type":         metadata.Type,
		"name":         metadata.Name,
		"schema":       metadata.Schema,
		"parent_id":    metadata.ParentID,
		"description":  metadata.Description,
		"created_at":   metadata.CreatedAt,
		"updated_at":   metadata.UpdatedAt,
	}

	// 解析properties字段
	if metadata.Properties != "" && metadata.Properties != "null" {
		var properties map[string]interface{}
		if err := json.Unmarshal([]byte(metadata.Properties), &properties); err == nil {
			// 将properties中的字段提取到顶层
			for key, value := range properties {
				result[key] = value
			}
		}
	}

	// 如果是表或视图，获取列信息
	if metadata.Type == model.MetadataTypeTable || metadata.Type == model.MetadataTypeView {
		columns, err := c.getColumnsByTableID(metadata.ID)
		if err == nil {
			result["columns"] = columns
			result["column_count"] = len(columns)
		}
	}

	return result
}

// getColumnsByTableID 根据表ID获取列信息
func (c *MetadataController) getColumnsByTableID(tableID int64) ([]model.MetadataColumn, error) {
	query := `
		SELECT id, table_id, data_source_id, name, data_type, data_length, data_precision, data_scale,
			   is_nullable, is_primary_key, is_unique, is_auto_increment, default_value, column_comment, ordinal_position,
			   created_at, updated_at
		FROM metadata_columns 
		WHERE table_id = ? 
		ORDER BY ordinal_position, name
	`
	
	rows, err := database.DB.Query(query, tableID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var columns []model.MetadataColumn
	for rows.Next() {
		var column model.MetadataColumn
		var dataLength, dataPrecision, dataScale sql.NullInt64
		
		err := rows.Scan(&column.ID, &column.TableID, &column.DataSourceID, &column.Name, &column.DataType,
			&dataLength, &dataPrecision, &dataScale, &column.IsNullable, &column.IsPrimaryKey,
			&column.IsUnique, &column.IsAutoIncrement, &column.DefaultValue, &column.ColumnComment,
			&column.OrdinalPosition, &column.CreatedAt, &column.UpdatedAt)
		if err != nil {
			continue
		}
		
		// 处理可空字段
		if dataLength.Valid {
			column.DataLength = new(int)
			*column.DataLength = int(dataLength.Int64)
		}
		if dataPrecision.Valid {
			column.DataPrecision = new(int)
			*column.DataPrecision = int(dataPrecision.Int64)
		}
		if dataScale.Valid {
			column.DataScale = new(int)
			*column.DataScale = int(dataScale.Int64)
		}
		
		columns = append(columns, column)
	}

	return columns, nil
}

// 检查数据源所有权
func (c *MetadataController) checkDataSourceOwnership(dataSourceID, userID int64) (bool, error) {
	var count int
	err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM data_sources WHERE id = ? AND created_by = ?",
		dataSourceID, userID,
	).Scan(&count)
	return count > 0, err
}

// 获取元数据列表
func (c *MetadataController) getMetadata(req model.GetMetadataRequest) ([]model.Metadata, int, error) {
	// 构建查询条件
	query := "SELECT m.id, m.data_source_id, m.type, m.name, m.schema, m.parent_id, m.properties, m.description, m.created_at, m.updated_at FROM metadata m"
	countQuery := "SELECT COUNT(*) FROM metadata m"
	
	var args []interface{}
	var countArgs []interface{}
	
	// 如果指定了数据源ID，添加数据源过滤条件
	if req.DataSourceID != 0 {
		query += " WHERE m.data_source_id = ?"
		countQuery += " WHERE m.data_source_id = ?"
		args = append(args, req.DataSourceID)
		countArgs = append(countArgs, req.DataSourceID)
	} else {
		query += " WHERE 1=1"
		countQuery += " WHERE 1=1"
	}

	if req.Type != "" {
		query += " AND m.type = ?"
		countQuery += " AND m.type = ?"
		args = append(args, req.Type)
		countArgs = append(countArgs, req.Type)
	}

	if req.Schema != "" {
		query += " AND m.schema = ?"
		countQuery += " AND m.schema = ?"
		args = append(args, req.Schema)
		countArgs = append(countArgs, req.Schema)
	}

	query += " ORDER BY m.type, m.name"

	// 获取总数
	var total int
	err := database.DB.QueryRow(countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// 获取元数据列表
	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var metadata []model.Metadata
	for rows.Next() {
		var md model.Metadata
		var parentID sql.NullInt64
		err := rows.Scan(&md.ID, &md.DataSourceID, &md.Type, &md.Name, &md.Schema, &parentID, &md.Properties, &md.Description, &md.CreatedAt, &md.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		
		if parentID.Valid {
			md.ParentID = &parentID.Int64
		}
		
		metadata = append(metadata, md)
	}

	return metadata, total, nil
}

// 获取元数据详情
func (c *MetadataController) getMetadataByID(id, userID int64) (model.Metadata, error) {
	var md model.Metadata
	var parentID sql.NullInt64

	// 通过元数据ID关联数据源，检查所有权
	err := database.DB.QueryRow(`
		SELECT m.id, m.data_source_id, m.type, m.name, m.schema, m.parent_id, m.properties, m.description, m.created_at, m.updated_at
		FROM metadata m
		JOIN data_sources ds ON m.data_source_id = ds.id
		WHERE m.id = ? AND ds.created_by = ?
	`, id, userID).Scan(&md.ID, &md.DataSourceID, &md.Type, &md.Name, &md.Schema, &parentID, &md.Properties, &md.Description, &md.CreatedAt, &md.UpdatedAt)

	if parentID.Valid {
		md.ParentID = &parentID.Int64
	}

	return md, err
}