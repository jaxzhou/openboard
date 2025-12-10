package services

import (
	"context"
	"errors"
	"fmt"
	"openboard-trae/models"
	"time"

	"gorm.io/gorm"
)

// ChartService 图表服务
type ChartService struct {
	db                 *gorm.DB
	sqlLabService      *SQLLabService
	datasourceService  *DatasourceService
	cacheService       CacheService
	queryConfigService *QueryConfigService
}

// NewChartService 创建图表服务实例
func NewChartService(db *gorm.DB, sqlLabService *SQLLabService, datasourceService *DatasourceService, cacheService CacheService) *ChartService {
	return &ChartService{
		db:                db,
		sqlLabService:     sqlLabService,
		datasourceService: datasourceService,
		cacheService:      cacheService,
	}
}

// SetQueryConfigService 设置查询配置服务
func (s *ChartService) SetQueryConfigService(queryConfigService *QueryConfigService) {
	s.queryConfigService = queryConfigService
}

// CreateChart 创建图表
func (s *ChartService) CreateChart(req *models.CreateChartRequest, userID uint) (*models.Chart, error) {
	// 清除用户的图表列表缓存
	s.cacheService.Clear(context.Background(), fmt.Sprintf("chart:list:%d:*", userID))
	// 验证saved query是否存在
	_, err := s.sqlLabService.GetSavedQueryByID(req.QueryID, userID)
	if err != nil {
		return nil, errors.New("保存的查询不存在: " + err.Error())
	}

	// 创建图表
	chart := &models.Chart{
		Title:       req.Title,
		Description: req.Description,
		Type:        req.Type,
		QueryID:     req.QueryID,
		Config:      req.Config,
		CreatedBy:   userID,
		UpdatedBy:   userID,
		IsPublic:    req.IsPublic,
	}

	if err := s.db.Create(chart).Error; err != nil {
		return nil, err
	}

	return chart, nil
}

// GetChartByID 根据ID获取图表
func (s *ChartService) GetChartByID(id uint, userID uint) (*models.Chart, error) {
	// 尝试从缓存获取
	cacheKey := fmt.Sprintf("chart:%d", id)
	var cachedChart models.Chart
	found, err := s.cacheService.Get(context.Background(), cacheKey, &cachedChart)
	if err == nil && found {
		// 即使从缓存获取，也需要检查权限
		if !cachedChart.IsPublic && cachedChart.CreatedBy != userID {
			return nil, errors.New("无权访问此图表")
		}
		return &cachedChart, nil
	}

	// 缓存未命中，从数据库查询
	var chart models.Chart
	result := s.db.First(&chart, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("图表不存在")
		}
		return nil, result.Error
	}

	// 检查权限（仅图表所有者或公开图表可访问）
	if !chart.IsPublic && chart.CreatedBy != userID {
		return nil, errors.New("无权访问此图表")
	}

	// 存入缓存，有效期30分钟
	s.cacheService.Set(context.Background(), cacheKey, chart, 30*time.Minute)

	return &chart, nil
}

// ListCharts 获取图表列表
func (s *ChartService) ListCharts(userID uint, page, pageSize int, search string) ([]models.Chart, int64, error) {
	// 尝试从缓存获取
	cacheKey := fmt.Sprintf("chart:list:%d:%d:%d:%s", userID, page, pageSize, search)
	type CachedResult struct {
		Charts []models.Chart
		Total  int64
	}
	var cachedResult CachedResult
	found, err := s.cacheService.Get(context.Background(), cacheKey, &cachedResult)
	if err == nil && found {
		return cachedResult.Charts, cachedResult.Total, nil
	}

	// 缓存未命中，从数据库查询
	var charts []models.Chart
	var total int64

	query := s.db.Model(&models.Chart{}).Where("created_by = ? OR is_public = ?", userID, true)

	if search != "" {
		query = query.Where("title LIKE ? OR description LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("updated_at DESC").Find(&charts).Error; err != nil {
		return nil, 0, err
	}

	// 存入缓存，有效期15分钟
	cachedResult = CachedResult{
		Charts: charts,
		Total:  total,
	}
	s.cacheService.Set(context.Background(), cacheKey, cachedResult, 15*time.Minute)

	return charts, total, nil
}

// UpdateChart 更新图表
func (s *ChartService) UpdateChart(id uint, req *models.UpdateChartRequest, userID uint) (*models.Chart, error) {
	// 清除缓存
	s.cacheService.Delete(context.Background(), fmt.Sprintf("chart:%d", id))
	// 清除用户的图表列表缓存
	s.cacheService.Clear(context.Background(), fmt.Sprintf("chart:list:%d:*", userID))
	// 获取图表
	chart, err := s.GetChartByID(id, userID)
	if err != nil {
		return nil, err
	}

	// 检查权限（仅图表所有者可编辑）
	if chart.CreatedBy != userID {
		return nil, errors.New("无权修改此图表")
	}

	// 如果更新了QueryID，验证saved query是否存在
	if req.QueryID != 0 && req.QueryID != chart.QueryID {
		_, err := s.sqlLabService.GetSavedQueryByID(req.QueryID, userID)
		if err != nil {
			return nil, errors.New("保存的查询不存在: " + err.Error())
		}
	}

	// 更新字段
	updates := make(map[string]interface{})
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.Type != "" {
		updates["type"] = req.Type
	}
	if req.QueryID != 0 {
		updates["query_id"] = req.QueryID
	}
	if req.Config != nil {
		updates["config"] = req.Config
	}
	updates["is_public"] = req.IsPublic
	updates["updated_by"] = userID

	if err := s.db.Model(chart).Updates(updates).Error; err != nil {
		return nil, err
	}

	// 重新加载图表
	if err := s.db.First(chart, id).Error; err != nil {
		return nil, err
	}

	return chart, nil
}

// DeleteChart 删除图表
func (s *ChartService) DeleteChart(id uint, userID uint) error {
	// 清除缓存
	s.cacheService.Delete(context.Background(), fmt.Sprintf("chart:%d", id))
	// 清除用户的图表列表缓存
	s.cacheService.Clear(context.Background(), fmt.Sprintf("chart:list:%d:*", userID))
	// 获取图表
	chart, err := s.GetChartByID(id, userID)
	if err != nil {
		return err
	}

	// 检查权限（仅图表所有者可删除）
	if chart.CreatedBy != userID {
		return errors.New("无权删除此图表")
	}

	return s.db.Delete(chart).Error
}

// BatchCreateCharts 批量创建图表
func (s *ChartService) BatchCreateCharts(charts []models.CreateChartRequest, userID uint) ([]models.Chart, error) {
	// 清除用户的图表列表缓存
	s.cacheService.Clear(context.Background(), fmt.Sprintf("chart:list:%d:*", userID))

	var createdCharts []models.Chart
	for _, req := range charts {
		// 验证saved query是否存在
		_, err := s.sqlLabService.GetSavedQueryByID(req.QueryID, userID)
		if err != nil {
			return nil, errors.New("保存的查询不存在: " + err.Error())
		}

		// 创建图表
		chart := models.Chart{
			Title:       req.Title,
			Description: req.Description,
			Type:        req.Type,
			QueryID:     req.QueryID,
			Config:      req.Config,
			CreatedBy:   userID,
			UpdatedBy:   userID,
			IsPublic:    req.IsPublic,
		}

		if err := s.db.Create(&chart).Error; err != nil {
			return nil, err
		}
		createdCharts = append(createdCharts, chart)
	}

	return createdCharts, nil
}

// BatchUpdateCharts 批量更新图表
func (s *ChartService) BatchUpdateCharts(updates map[uint]models.UpdateChartRequest, userID uint) ([]models.Chart, error) {
	// 清除用户的图表列表缓存
	s.cacheService.Clear(context.Background(), fmt.Sprintf("chart:list:%d:*", userID))

	var updatedCharts []models.Chart
	for id, updateReq := range updates {
		// 获取图表并检查权限
		chart, err := s.GetChartByID(id, userID)
		if err != nil {
			return nil, err
		}

		// 更新字段
		if updateReq.Title != "" {
			chart.Title = updateReq.Title
		}
		if updateReq.Description != "" {
			chart.Description = updateReq.Description
		}
		if updateReq.Type != "" {
			chart.Type = updateReq.Type
		}
		if updateReq.QueryID != 0 {
			// 验证新的saved query是否存在
			_, err := s.sqlLabService.GetSavedQueryByID(updateReq.QueryID, userID)
			if err != nil {
				return nil, errors.New("保存的查询不存在: " + err.Error())
			}
			chart.QueryID = updateReq.QueryID
		}
		if updateReq.Config != nil {
			chart.Config = updateReq.Config
		}
		chart.IsPublic = updateReq.IsPublic
		chart.UpdatedBy = userID

		if err := s.db.Save(chart).Error; err != nil {
			return nil, err
		}

		// 清除单个图表的缓存
		s.cacheService.Delete(context.Background(), fmt.Sprintf("chart:%d", id))

		updatedCharts = append(updatedCharts, *chart)
	}

	return updatedCharts, nil
}

// BatchDeleteCharts 批量删除图表
func (s *ChartService) BatchDeleteCharts(ids []uint, userID uint) (int, error) {
	// 清除用户的图表列表缓存
	s.cacheService.Clear(context.Background(), fmt.Sprintf("chart:list:%d:*", userID))

	successCount := 0
	for _, id := range ids {
		// 获取图表并检查权限
		chart, err := s.GetChartByID(id, userID)
		if err != nil {
			continue // 跳过无权限或不存在的图表
		}

		// 删除图表
		if err := s.db.Delete(chart).Error; err != nil {
			continue
		}

		// 清除单个图表的缓存
		s.cacheService.Delete(context.Background(), fmt.Sprintf("chart:%d", id))

		successCount++
	}

	return successCount, nil
}

// GetChartsByIds 根据ID列表批量获取图表
func (s *ChartService) GetChartsByIds(ids []uint, userID uint) ([]models.Chart, error) {
	var charts []models.Chart
	for _, id := range ids {
		chart, err := s.GetChartByID(id, userID)
		if err == nil {
			charts = append(charts, *chart)
		}
	}

	return charts, nil
}

// ExecuteChartQuery 执行图表查询获取数据
func (s *ChartService) ExecuteChartQuery(chartID uint, userID uint) (map[string]interface{}, error) {
	// 获取图表
	chart, err := s.GetChartByID(chartID, userID)
	if err != nil {
		return nil, err
	}

	// 获取查询信息
	savedQuery, err := s.sqlLabService.GetSavedQueryByID(chart.QueryID, userID)
	if err != nil {
		return nil, errors.New("保存的查询不存在")
	}

	// 获取查询配置
	queryConfig, err := s.queryConfigService.GetQueryConfig(savedQuery.ID, userID)
	if err != nil {
		return nil, errors.New("查询配置不存在")
	}

	// 获取数据源
	datasource, err := s.datasourceService.GetDatasource(savedQuery.DataSourceID)
	if err != nil {
		return nil, errors.New("数据源不存在")
	}

	// 从查询配置生成SQL
	// 将QueryParams结构体转换为map[string]interface{}
	queryParamsMap := map[string]interface{}{
		"query_type":      queryConfig.QueryParamsObj.QueryType,
		"table":           queryConfig.QueryParamsObj.Table,
		"selected_fields": queryConfig.QueryParamsObj.SelectedFields,
		"filters":         queryConfig.QueryParamsObj.Filters,
		"sorts":           queryConfig.QueryParamsObj.Sorts,
		"aggregates":      queryConfig.QueryParamsObj.Aggregates,
		"group_by_fields": queryConfig.QueryParamsObj.GroupByFields,
		"limit":           queryConfig.QueryParamsObj.Limit,
	}

	// 生成SQL
	sql, err := s.sqlLabService.GenerateSQLFromParams(datasource, queryParamsMap)
	if err != nil {
		return nil, fmt.Errorf("生成SQL失败: %w", err)
	}

	// 执行查询并获取结果
	result, err := s.sqlLabService.ExecuteQueryForResults(datasource, sql)
	if err != nil {
		return nil, err
	}

	// 获取列名
	var columns []string
	if len(result) > 0 {
		for col := range result[0] {
			columns = append(columns, col)
		}
	}

	return map[string]interface{}{
		"status":  "success",
		"data":    result,
		"columns": columns,
	}, nil
}
