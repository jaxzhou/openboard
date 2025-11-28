package controller

import (
	"log"
	"net/http"
	"openboard-backend/database"
	"openboard-backend/model"
	"openboard-backend/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

// DataSourceController 数据源控制器
type DataSourceController struct {
	datasourceService *service.DataSourceService
}

// NewDataSourceController 创建数据源控制器
func NewDataSourceController() *DataSourceController {
	return &DataSourceController{
		datasourceService: &service.DataSourceService{},
	}
}

// GetSupportedTypes 获取支持的数据库类型
func (c *DataSourceController) GetSupportedTypes(ctx *gin.Context) {
	types := model.GetSupportedTypes()
	ctx.JSON(http.StatusOK, model.GetSupportedTypesResponse{
		Types: types,
	})
}

// TestConnection 测试数据库连接
func (c *DataSourceController) TestConnection(ctx *gin.Context) {
	var req model.TestConnectionRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "无效的请求数据",
			"details": err.Error(),
		})
		return
	}

	var testReq model.TestConnectionRequest

	// 如果提供了 dataSourceId，则从已保存的数据源读取信息
	if req.DataSourceID != nil {
		// 获取当前用户ID
		userID, exists := ctx.Get("userID")
		if !exists {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": "用户未认证",
			})
			return
		}

		// 获取数据源信息
		dataSource, err := c.getDataSourceByID(*req.DataSourceID, userID.(int64))
		if err != nil {
			ctx.JSON(http.StatusNotFound, gin.H{
				"error": "数据源不存在",
			})
			return
		}

		// 使用已保存的数据源信息作为基础
		testReq = model.TestConnectionRequest{
			Type:     dataSource.Type,
			Host:     dataSource.Host,
			Port:     &dataSource.Port,
			Username: dataSource.Username,
			Password: dataSource.Password,
			DbName:   dataSource.DbName,
		}
	}

	// 使用请求中的字段覆盖（如果提供了的话）
	if req.Type != "" {
		testReq.Type = req.Type
	}
	if req.Host != "" {
		testReq.Host = req.Host
	}
	if req.Port != nil {
		testReq.Port = req.Port
	}
	if req.Username != "" {
		testReq.Username = req.Username
	}
	if req.Password != "" {
		testReq.Password = req.Password
	}
	if req.DbName != "" {
		testReq.DbName = req.DbName
	}

	// 验证必填字段
	if testReq.Type == "" || testReq.Host == "" || testReq.Port == nil || testReq.Username == "" || testReq.Password == "" || testReq.DbName == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "缺少必要的连接参数（type, host, port, username, password, dbName）",
		})
		return
	}

	result := c.datasourceService.TestConnection(testReq)
	ctx.JSON(http.StatusOK, result)
}

// CreateDataSource 创建数据源
func (c *DataSourceController) CreateDataSource(ctx *gin.Context) {
	var req model.CreateDataSourceRequest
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

	// 检查数据源名称是否已存在
	exists, err := c.checkDataSourceNameExists(req.Name)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "数据库错误",
		})
		return
	}
	if exists {
		ctx.JSON(http.StatusConflict, gin.H{
			"error": "数据源名称已存在",
		})
		return
	}

	// 创建数据源
	dataSourceID, err := c.createDataSource(req, userID.(int64))
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "创建数据源失败",
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message":        "数据源创建成功",
		"data_source_id": dataSourceID,
	})
}

// GetDataSources 获取数据源列表
func (c *DataSourceController) GetDataSources(ctx *gin.Context) {
	// 获取当前用户ID
	userID, exists := ctx.Get("userID")
	if !exists {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "用户未认证",
		})
		return
	}

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(ctx.DefaultQuery("page_size", "10"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	// 获取数据源列表
	dataSources, total, err := c.getDataSources(userID.(int64), offset, pageSize)
	if err != nil {
		log.Printf("获取数据源列表失败: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取数据源列表失败",
		})
		return
	}

	ctx.JSON(http.StatusOK, model.DataSourceListResponse{
		DataSources: dataSources,
		Total:       total,
	})
}

// GetDataSource 获取数据源详情
func (c *DataSourceController) GetDataSource(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的数据源ID",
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

	dataSource, err := c.getDataSourceByID(id, userID.(int64))
	if err != nil {
		ctx.JSON(http.StatusNotFound, gin.H{
			"error": "数据源不存在",
		})
		return
	}

	// 构建不包含密码的响应
	response := model.DataSourceResponse{
		ID:          dataSource.ID,
		Name:        dataSource.Name,
		Type:        dataSource.Type,
		Host:        dataSource.Host,
		Port:        dataSource.Port,
		Username:    dataSource.Username,
		DbName:      dataSource.DbName,
		Description: dataSource.Description,
		IsActive:    dataSource.IsActive,
		CreatedAt:   dataSource.CreatedAt,
		UpdatedAt:   dataSource.UpdatedAt,
	}

	ctx.JSON(http.StatusOK, response)
}

// UpdateDataSource 更新数据源
func (c *DataSourceController) UpdateDataSource(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的数据源ID",
		})
		return
	}

	var req model.CreateDataSourceRequest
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

	// 检查数据源是否存在且属于当前用户
	exists, err = c.checkDataSourceOwnership(id, userID.(int64))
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

	// 更新数据源
	err = c.updateDataSource(id, req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "更新数据源失败",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "数据源更新成功",
	})
}

// DeleteDataSource 删除数据源
func (c *DataSourceController) DeleteDataSource(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的数据源ID",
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

	// 检查数据源是否存在且属于当前用户
	exists, err = c.checkDataSourceOwnership(id, userID.(int64))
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

	// 删除数据源
	err = c.deleteDataSource(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "删除数据源失败",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "数据源删除成功",
	})
}

// 检查数据源名称是否已存在
func (c *DataSourceController) checkDataSourceNameExists(name string) (bool, error) {
	var count int
	err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM data_sources WHERE name = ?",
		name,
	).Scan(&count)
	return count > 0, err
}

// 检查数据源所有权
func (c *DataSourceController) checkDataSourceOwnership(id, userID int64) (bool, error) {
	var count int
	err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM data_sources WHERE id = ? AND created_by = ?",
		id, userID,
	).Scan(&count)
	return count > 0, err
}

// 创建数据源
func (c *DataSourceController) createDataSource(req model.CreateDataSourceRequest, userID int64) (int64, error) {
	result, err := database.DB.Exec(
		"INSERT INTO data_sources (name, type, host, port, username, password, db_name, description, created_by, is_active) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		req.Name, req.Type, req.Host, req.Port, req.Username, req.Password, req.DbName, req.Description, userID, true,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// 获取数据源列表
func (c *DataSourceController) getDataSources(userID int64, offset, limit int) ([]model.DataSourceResponse, int, error) {
	// 获取总数
	var total int
	err := database.DB.QueryRow(
		"SELECT COUNT(*) FROM data_sources WHERE created_by = ?",
		userID,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// 获取数据源列表
	rows, err := database.DB.Query(
		"SELECT id, name, type, host, port, username, db_name, description, is_active, created_at, updated_at FROM data_sources WHERE created_by = ? ORDER BY created_at DESC LIMIT ? OFFSET ?",
		userID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var dataSources []model.DataSourceResponse
	for rows.Next() {
		var ds model.DataSourceResponse
		err := rows.Scan(&ds.ID, &ds.Name, &ds.Type, &ds.Host, &ds.Port, &ds.Username, &ds.DbName, &ds.Description, &ds.IsActive, &ds.CreatedAt, &ds.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		dataSources = append(dataSources, ds)
	}

	return dataSources, total, nil
}

// getDataSourceByID 根据ID获取数据源（包含密码，用于测试连接）
func (c *DataSourceController) getDataSourceByID(id, userID int64) (model.DataSource, error) {
	var ds model.DataSource
	err := database.DB.QueryRow(
		"SELECT id, name, type, host, port, username, password, db_name, description, is_active, created_at, updated_at FROM data_sources WHERE id = ? AND created_by = ?",
		id, userID,
	).Scan(&ds.ID, &ds.Name, &ds.Type, &ds.Host, &ds.Port, &ds.Username, &ds.Password, &ds.DbName, &ds.Description, &ds.IsActive, &ds.CreatedAt, &ds.UpdatedAt)
	return ds, err
}

// 更新数据源
func (c *DataSourceController) updateDataSource(id int64, req model.CreateDataSourceRequest) error {
	_, err := database.DB.Exec(
		"UPDATE data_sources SET name = ?, type = ?, host = ?, port = ?, username = ?, password = ?, db_name = ?, description = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		req.Name, req.Type, req.Host, req.Port, req.Username, req.Password, req.DbName, req.Description, id,
	)
	return err
}

// 删除数据源
func (c *DataSourceController) deleteDataSource(id int64) error {
	_, err := database.DB.Exec(
		"DELETE FROM data_sources WHERE id = ?",
		id,
	)
	return err
}
