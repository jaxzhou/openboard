package controller

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"openboard-backend/database"
	"openboard-backend/model"
)

// DashboardController 数据表盘控制器
type DashboardController struct {
	db *sql.DB
}

// getUserID 从上下文中获取用户ID
func (dc *DashboardController) getUserID(c *gin.Context) (uint, error) {
	userIDValue, exists := c.Get("userID")
	if !exists {
		return 0, fmt.Errorf("用户未认证")
	}
	userID, ok := userIDValue.(uint)
	if !ok {
		return 0, fmt.Errorf("用户ID类型错误")
	}
	return userID, nil
}

// NewDashboardController 创建数据表盘控制器
func NewDashboardController() *DashboardController {
	return &DashboardController{db: database.DB}
}

// CreateDashboard 创建数据表盘
func (dc *DashboardController) CreateDashboard(c *gin.Context) {
	var req struct {
		Name        string                 `json:"name" binding:"required"`
		Description string                 `json:"description"`
		LayoutConfig map[string]interface{} `json:"layout_config"`
		IsPublic    bool                   `json:"is_public"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, err := dc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	var layoutConfigJSON []byte
	var layoutConfigStr sql.NullString
	
	if req.LayoutConfig != nil {
		var err error
		layoutConfigJSON, err = json.Marshal(req.LayoutConfig)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "布局配置格式错误"})
			return
		}
		layoutConfigStr = sql.NullString{String: string(layoutConfigJSON), Valid: true}
	}

	query := `INSERT INTO dashboards (name, description, layout_config, is_public, created_by, created_at, updated_at) 
	          VALUES (?, ?, ?, ?, ?, NOW(), NOW())`
	
	result, err := dc.db.Exec(query, req.Name, req.Description, layoutConfigStr, req.IsPublic, uint64(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建表盘失败"})
		return
	}

	id, _ := result.LastInsertId()

	c.JSON(http.StatusOK, gin.H{
		"message": "表盘创建成功",
		"id":      id,
	})
}

// GetDashboardList 获取数据表盘列表
func (dc *DashboardController) GetDashboardList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	userID, err := dc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	search := c.Query("search")
	offset := (page - 1) * pageSize

	query := `SELECT id, name, description, layout_config, is_public, created_by, created_at, updated_at 
	          FROM dashboards 
	          WHERE (created_by = ? OR is_public = true)`
	args := []interface{}{uint64(userID)}

	if search != "" {
		query += " AND (name LIKE ? OR description LIKE ?)"
		args = append(args, "%"+search+"%", "%"+search+"%")
	}

	query += " ORDER BY updated_at DESC LIMIT ? OFFSET ?"
	args = append(args, pageSize, offset)

	rows, err := dc.db.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取表盘列表失败"})
		return
	}
	defer rows.Close()

	var dashboards []model.Dashboard
	for rows.Next() {
		var dashboard model.Dashboard
		var layoutConfig sql.NullString
		err := rows.Scan(&dashboard.ID, &dashboard.Name, &dashboard.Description, 
			&layoutConfig, &dashboard.IsPublic, &dashboard.CreatedBy, &dashboard.CreatedAt, &dashboard.UpdatedAt)
		if err != nil {
			continue
		}

		if layoutConfig.Valid {
			json.Unmarshal([]byte(layoutConfig.String), &dashboard.LayoutConfig)
		}

		dashboards = append(dashboards, dashboard)
	}

	// 获取总数
	countQuery := `SELECT COUNT(*) FROM dashboards WHERE (created_by = ? OR is_public = true)`
	var total int64
	dc.db.QueryRow(countQuery, uint64(userID)).Scan(&total)

	c.JSON(http.StatusOK, gin.H{
		"dashboards": dashboards,
		"total":      total,
		"page":       page,
		"page_size":  pageSize,
	})
}

// GetDashboard 获取数据表盘详情（包含图表信息）
func (dc *DashboardController) GetDashboard(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的表盘ID"})
		return
	}

	userID, err := dc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 获取表盘基本信息
	query := `SELECT id, name, description, layout_config, is_public, created_by, created_at, updated_at 
	          FROM dashboards WHERE id = ?`
	
	var dashboard model.Dashboard
	var layoutConfig sql.NullString
	err = dc.db.QueryRow(query, id).Scan(&dashboard.ID, &dashboard.Name, &dashboard.Description,
		&layoutConfig, &dashboard.IsPublic, &dashboard.CreatedBy, &dashboard.CreatedAt, &dashboard.UpdatedAt)
	
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "表盘不存在"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取表盘详情失败"})
		}
		return
	}

	// 检查访问权限
	if !dashboard.IsPublic && dashboard.CreatedBy != uint64(userID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "没有权限访问此表盘"})
		return
	}

	if layoutConfig.Valid {
		json.Unmarshal([]byte(layoutConfig.String), &dashboard.LayoutConfig)
	}

	// 获取表盘下的所有图表
	chartsQuery := `SELECT id, dashboard_id, title, description, chart_type, query_id, query_config, 
	                chart_config, position_x, position_y, width, height, refresh_interval, created_by, created_at, updated_at 
	                FROM charts WHERE dashboard_id = ? ORDER BY position_y, position_x`
	
	rows, err := dc.db.Query(chartsQuery, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取图表列表失败"})
		return
	}
	defer rows.Close()

	var charts []model.Chart
	for rows.Next() {
		var chart model.Chart
		var queryConfig, chartConfig sql.NullString
		err := rows.Scan(&chart.ID, &chart.DashboardID, &chart.Title, &chart.Description,
			&chart.ChartType, &chart.QueryID, &queryConfig, &chartConfig, &chart.PositionX, &chart.PositionY,
			&chart.Width, &chart.Height, &chart.RefreshInterval, &chart.CreatedBy, &chart.CreatedAt, &chart.UpdatedAt)
		
		if err != nil {
			continue
		}

		if queryConfig.Valid {
			json.Unmarshal([]byte(queryConfig.String), &chart.QueryConfig)
		}
		if chartConfig.Valid {
			json.Unmarshal([]byte(chartConfig.String), &chart.ChartConfig)
		}

		charts = append(charts, chart)
	}

	dashboard.Charts = charts

	c.JSON(http.StatusOK, gin.H{"dashboard": dashboard})
}

// UpdateDashboard 更新数据表盘
func (dc *DashboardController) UpdateDashboard(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的表盘ID"})
		return
	}

	var req struct {
		Name        string                 `json:"name"`
		Description string                 `json:"description"`
		LayoutConfig map[string]interface{} `json:"layout_config"`
		IsPublic    bool                   `json:"is_public"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, err := dc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 检查表盘是否存在且有权限
	var createdBy uint64
	err = dc.db.QueryRow("SELECT created_by FROM dashboards WHERE id = ?", id).Scan(&createdBy)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "表盘不存在"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取表盘失败"})
		}
		return
	}

	if createdBy != uint64(userID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "没有权限修改此表盘"})
		return
	}

	var layoutConfigJSON []byte
	if req.LayoutConfig != nil {
		layoutConfigJSON, _ = json.Marshal(req.LayoutConfig)
	}

	query := `UPDATE dashboards SET name = ?, description = ?, layout_config = ?, is_public = ?, updated_at = NOW() 
	          WHERE id = ?`
	
	_, err = dc.db.Exec(query, req.Name, req.Description, string(layoutConfigJSON), req.IsPublic, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新表盘失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "表盘更新成功"})
}

// DeleteDashboard 删除数据表盘
func (dc *DashboardController) DeleteDashboard(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的表盘ID"})
		return
	}

	userID, err := dc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 检查表盘是否存在且有权限
	var createdBy uint64
	err = dc.db.QueryRow("SELECT created_by FROM dashboards WHERE id = ?", id).Scan(&createdBy)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "表盘不存在"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取表盘失败"})
		}
		return
	}

	if createdBy != uint64(userID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "没有权限删除此表盘"})
		return
	}

	_, err = dc.db.Exec("DELETE FROM dashboards WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除表盘失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "表盘删除成功"})
}

// CreateChart 创建图表
func (dc *DashboardController) CreateChart(c *gin.Context) {
	dashboardID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的表盘ID"})
		return
	}

	var req struct {
		Title          string                 `json:"title" binding:"required"`
		Description    string                 `json:"description"`
		ChartType      string                 `json:"chart_type" binding:"required"`
		QueryID        *uint64                `json:"query_id"`
		QueryConfig    map[string]interface{} `json:"query_config"`
		ChartConfig    map[string]interface{} `json:"chart_config" binding:"required"`
		PositionX      int                    `json:"position_x"`
		PositionY      int                    `json:"position_y"`
		Width          int                    `json:"width"`
		Height         int                    `json:"height"`
		RefreshInterval int                    `json:"refresh_interval"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, err := dc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 检查表盘是否存在且用户有权限
	var createdBy uint64
	err = dc.db.QueryRow("SELECT created_by FROM dashboards WHERE id = ?", dashboardID).Scan(&createdBy)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "表盘不存在"})
		return
	}

	if createdBy != uint64(userID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "没有权限在此表盘创建图表"})
		return
	}

	var queryConfigJSON, chartConfigJSON []byte
	if req.QueryConfig != nil {
		queryConfigJSON, _ = json.Marshal(req.QueryConfig)
	}
	chartConfigJSON, _ = json.Marshal(req.ChartConfig)

	// 设置默认值
	width := req.Width
	if width == 0 {
		width = 6
	}
	height := req.Height
	if height == 0 {
		height = 4
	}

	query := `INSERT INTO charts (dashboard_id, title, description, chart_type, query_id, query_config, 
	          chart_config, position_x, position_y, width, height, refresh_interval, created_by, created_at, updated_at) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`
	
	result, err := dc.db.Exec(query, dashboardID, req.Title, req.Description, req.ChartType, 
		req.QueryID, string(queryConfigJSON), string(chartConfigJSON), req.PositionX, req.PositionY, 
		width, height, req.RefreshInterval, uint64(userID))
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建图表失败"})
		return
	}

	id, _ := result.LastInsertId()

	c.JSON(http.StatusOK, gin.H{
		"message": "图表创建成功",
		"id":      id,
	})
}

// ExecuteChartQuery 执行图表查询
func (dc *DashboardController) ExecuteChartQuery(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图表ID"})
		return
	}

	// 获取图表信息
	query := `SELECT query_id, query_config FROM charts WHERE id = ?`
	var queryID *uint64
	var queryConfig sql.NullString
	
	err = dc.db.QueryRow(query, id).Scan(&queryID, &queryConfig)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "图表不存在"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取图表失败"})
		}
		return
	}

	// 检查缓存
	cacheKey := fmt.Sprintf("chart_%d_%v", id, queryID)
	var cachedData string
	cacheQuery := `SELECT data FROM chart_data_cache WHERE chart_id = ? AND cache_key = ? AND expires_at > NOW()`
	
	err = dc.db.QueryRow(cacheQuery, id, cacheKey).Scan(&cachedData)
	if err == nil {
		var data interface{}
		json.Unmarshal([]byte(cachedData), &data)
		c.JSON(http.StatusOK, gin.H{
			"data":          data,
			"from_cache":    true,
			"execution_time": 0,
		})
		return
	}

	// 暂时返回模拟数据
	result := map[string]interface{}{
		"columns": []string{"name", "value"},
		"data":    []map[string]interface{}{{"name": "示例", "value": 100}},
		"total":   1,
	}

	c.JSON(http.StatusOK, gin.H{
		"data":          result,
		"from_cache":    false,
		"execution_time": 100,
	})
}

// GetChart 获取图表详情
func (dc *DashboardController) GetChart(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图表ID"})
		return
	}

	query := `SELECT id, dashboard_id, title, description, chart_type, query_id, query_config, 
	          chart_config, position_x, position_y, width, height, refresh_interval, created_by, created_at, updated_at 
	          FROM charts WHERE id = ?`
	
	var chart model.Chart
	var queryConfig, chartConfig sql.NullString
	err = dc.db.QueryRow(query, id).Scan(&chart.ID, &chart.DashboardID, &chart.Title, &chart.Description,
		&chart.ChartType, &chart.QueryID, &queryConfig, &chartConfig, &chart.PositionX, &chart.PositionY,
		&chart.Width, &chart.Height, &chart.RefreshInterval, &chart.CreatedBy, &chart.CreatedAt, &chart.UpdatedAt)
	
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "图表不存在"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取图表详情失败"})
		}
		return
	}

	if queryConfig.Valid {
		json.Unmarshal([]byte(queryConfig.String), &chart.QueryConfig)
	}
	if chartConfig.Valid {
		json.Unmarshal([]byte(chartConfig.String), &chart.ChartConfig)
	}

	c.JSON(http.StatusOK, gin.H{"chart": chart})
}

// UpdateChart 更新图表
func (dc *DashboardController) UpdateChart(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图表ID"})
		return
	}

	var req struct {
		Title          string                 `json:"title"`
		Description    string                 `json:"description"`
		ChartType      string                 `json:"chart_type"`
		QueryID        *uint64                `json:"query_id"`
		QueryConfig    map[string]interface{} `json:"query_config"`
		ChartConfig    map[string]interface{} `json:"chart_config"`
		PositionX      int                    `json:"position_x"`
		PositionY      int                    `json:"position_y"`
		Width          int                    `json:"width"`
		Height         int                    `json:"height"`
		RefreshInterval int                    `json:"refresh_interval"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, err := dc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 检查图表是否存在且有权限
	var createdBy uint64
	err = dc.db.QueryRow("SELECT created_by FROM charts WHERE id = ?", id).Scan(&createdBy)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "图表不存在"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取图表失败"})
		}
		return
	}

	if createdBy != uint64(userID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "没有权限修改此图表"})
		return
	}

	var queryConfigJSON, chartConfigJSON []byte
	if req.QueryConfig != nil {
		queryConfigJSON, _ = json.Marshal(req.QueryConfig)
	}
	if req.ChartConfig != nil {
		chartConfigJSON, _ = json.Marshal(req.ChartConfig)
	}

	query := `UPDATE charts SET title = ?, description = ?, chart_type = ?, query_id = ?, query_config = ?, 
	          chart_config = ?, position_x = ?, position_y = ?, width = ?, height = ?, refresh_interval = ?, updated_at = NOW() 
	          WHERE id = ?`
	
	_, err = dc.db.Exec(query, req.Title, req.Description, req.ChartType, req.QueryID, 
		string(queryConfigJSON), string(chartConfigJSON), req.PositionX, req.PositionY, 
		req.Width, req.Height, req.RefreshInterval, id)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新图表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "图表更新成功"})
}

// DeleteChart 删除图表
func (dc *DashboardController) DeleteChart(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图表ID"})
		return
	}

	userID, err := dc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 检查图表是否存在且有权限
	var createdBy uint64
	err = dc.db.QueryRow("SELECT created_by FROM charts WHERE id = ?", id).Scan(&createdBy)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "图表不存在"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取图表失败"})
		}
		return
	}

	if createdBy != uint64(userID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "没有权限删除此图表"})
		return
	}

	_, err = dc.db.Exec("DELETE FROM charts WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除图表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "图表删除成功"})
}

// GetDashboardCharts 获取表盘下的所有图表（用于快速加载）
func (dc *DashboardController) GetDashboardCharts(c *gin.Context) {
	dashboardID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的表盘ID"})
		return
	}

	userID, err := dc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 检查表盘访问权限
	var createdBy uint64
	var isPublic bool
	err = dc.db.QueryRow("SELECT created_by, is_public FROM dashboards WHERE id = ?", dashboardID).Scan(&createdBy, &isPublic)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "表盘不存在"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取表盘权限失败"})
		}
		return
	}

	if !isPublic && createdBy != uint64(userID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "没有权限访问此表盘"})
		return
	}

	// 获取图表列表
	query := `SELECT id, dashboard_id, title, description, chart_type, query_id, query_config, 
	          chart_config, position_x, position_y, width, height, refresh_interval, created_by, created_at, updated_at 
	          FROM charts WHERE dashboard_id = ? ORDER BY position_y, position_x`
	
	rows, err := dc.db.Query(query, dashboardID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取图表列表失败"})
		return
	}
	defer rows.Close()

	var charts []model.Chart
	for rows.Next() {
		var chart model.Chart
		var queryConfig, chartConfig sql.NullString
		err := rows.Scan(&chart.ID, &chart.DashboardID, &chart.Title, &chart.Description,
			&chart.ChartType, &chart.QueryID, &queryConfig, &chartConfig, &chart.PositionX, &chart.PositionY,
			&chart.Width, &chart.Height, &chart.RefreshInterval, &chart.CreatedBy, &chart.CreatedAt, &chart.UpdatedAt)
		
		if err != nil {
			continue
		}

		if queryConfig.Valid {
			json.Unmarshal([]byte(queryConfig.String), &chart.QueryConfig)
		}
		if chartConfig.Valid {
			json.Unmarshal([]byte(chartConfig.String), &chart.ChartConfig)
		}

		charts = append(charts, chart)
	}

	c.JSON(http.StatusOK, gin.H{"charts": charts})
}

// BatchUpdateCharts 批量更新图表位置和大小
func (dc *DashboardController) BatchUpdateCharts(c *gin.Context) {
	var req struct {
		Updates []struct {
			ID       uint64 `json:"id"`
			PositionX int    `json:"position_x"`
			PositionY int    `json:"position_y"`
			Width     int    `json:"width"`
			Height    int    `json:"height"`
		} `json:"updates"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, err := dc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 开始事务
	tx, err := dc.db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "开始事务失败"})
		return
	}
	defer tx.Rollback()

	// 批量更新
	for _, update := range req.Updates {
		// 检查图表权限
		var createdBy uint64
		err := tx.QueryRow("SELECT created_by FROM charts WHERE id = ?", update.ID).Scan(&createdBy)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("图表 %d 不存在", update.ID)})
			return
		}

		if createdBy != uint64(userID) {
			c.JSON(http.StatusForbidden, gin.H{"error": fmt.Sprintf("没有权限修改图表 %d", update.ID)})
			return
		}

		// 更新图表
		_, err = tx.Exec(`UPDATE charts SET position_x = ?, position_y = ?, width = ?, height = ?, updated_at = NOW() 
		                  WHERE id = ?`, update.PositionX, update.PositionY, update.Width, update.Height, update.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("更新图表 %d 失败", update.ID)})
			return
		}
	}

	// 提交事务
	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "提交事务失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "批量更新成功"})
}

// DuplicateChart 复制图表
func (dc *DashboardController) DuplicateChart(c *gin.Context) {
	chartID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图表ID"})
		return
	}

	userID, err := dc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 获取原图表信息
	query := `SELECT dashboard_id, title, description, chart_type, query_id, query_config, 
	          chart_config, position_x, position_y, width, height, refresh_interval, created_by 
	          FROM charts WHERE id = ?`
	
	var chart struct {
		DashboardID     uint64                 `json:"dashboard_id"`
		Title           string                 `json:"title"`
		Description     string                 `json:"description"`
		ChartType       string                 `json:"chart_type"`
		QueryID         *uint64                `json:"query_id"`
		QueryConfig     map[string]interface{} `json:"query_config"`
		ChartConfig     map[string]interface{} `json:"chart_config"`
		PositionX       int                    `json:"position_x"`
		PositionY       int                    `json:"position_y"`
		Width           int                    `json:"width"`
		Height          int                    `json:"height"`
		RefreshInterval int                    `json:"refresh_interval"`
		CreatedBy       uint64                 `json:"created_by"`
	}
	
	var queryConfig, chartConfig sql.NullString
	err = dc.db.QueryRow(query, chartID).Scan(&chart.DashboardID, &chart.Title, &chart.Description,
		&chart.ChartType, &chart.QueryID, &queryConfig, &chartConfig, &chart.PositionX, &chart.PositionY,
		&chart.Width, &chart.Height, &chart.RefreshInterval, &chart.CreatedBy)
	
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "图表不存在"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取图表信息失败"})
		}
		return
	}

	// 检查权限
	if chart.CreatedBy != uint64(userID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "没有权限复制此图表"})
		return
	}

	if queryConfig.Valid {
		json.Unmarshal([]byte(queryConfig.String), &chart.QueryConfig)
	}
	if chartConfig.Valid {
		json.Unmarshal([]byte(chartConfig.String), &chart.ChartConfig)
	}

	// 创建新图表
	newTitle := chart.Title + " (副本)"
	newPositionX := chart.PositionX + 1 // 向右偏移一个位置
	newPositionY := chart.PositionY

	var queryConfigJSON, chartConfigJSON []byte
	if chart.QueryConfig != nil {
		queryConfigJSON, _ = json.Marshal(chart.QueryConfig)
	}
	if chart.ChartConfig != nil {
		chartConfigJSON, _ = json.Marshal(chart.ChartConfig)
	}

	insertQuery := `INSERT INTO charts (dashboard_id, title, description, chart_type, query_id, query_config, 
	               chart_config, position_x, position_y, width, height, refresh_interval, created_by, created_at, updated_at) 
	               VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`
	
	result, err := dc.db.Exec(insertQuery, chart.DashboardID, newTitle, chart.Description, chart.ChartType,
		chart.QueryID, string(queryConfigJSON), string(chartConfigJSON), newPositionX, newPositionY,
		chart.Width, chart.Height, chart.RefreshInterval, uint64(userID))
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "复制图表失败"})
		return
	}

	newID, _ := result.LastInsertId()

	c.JSON(http.StatusOK, gin.H{
		"message": "图表复制成功",
		"id":      newID,
		"title":   newTitle,
	})
}

// GetChartPreview 获取图表预览数据（不缓存）
func (dc *DashboardController) GetChartPreview(c *gin.Context) {
	chartID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的图表ID"})
		return
	}

	userID, err := dc.getUserID(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// 检查图表权限
	var createdBy uint64
	err = dc.db.QueryRow("SELECT created_by FROM charts WHERE id = ?", chartID).Scan(&createdBy)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "图表不存在"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "获取图表权限失败"})
		}
		return
	}

	if createdBy != uint64(userID) {
		c.JSON(http.StatusForbidden, gin.H{"error": "没有权限访问此图表"})
		return
	}

	// 获取图表配置
	var queryID *uint64
	var queryConfig sql.NullString
	err = dc.db.QueryRow("SELECT query_id, query_config FROM charts WHERE id = ?", chartID).Scan(&queryID, &queryConfig)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取图表配置失败"})
		return
	}

	// 生成预览数据（这里返回模拟数据，实际应该执行查询）
	result := map[string]interface{}{
		"columns": []string{"name", "value", "category"},
		"data": []map[string]interface{}{
			{"name": "示例数据1", "value": 100, "category": "A"},
			{"name": "示例数据2", "value": 200, "category": "B"},
			{"name": "示例数据3", "value": 150, "category": "A"},
			{"name": "示例数据4", "value": 300, "category": "C"},
		},
		"total":   4,
	}

	c.JSON(http.StatusOK, gin.H{
		"data":          result,
		"from_cache":    false,
		"execution_time": 50,
		"preview":       true,
	})
}