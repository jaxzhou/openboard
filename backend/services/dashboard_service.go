package services

import (
	"context"
	"errors"
	"fmt"
	"openboard-trae/models"
	"time"

	"gorm.io/gorm"
)

// DashboardService 仪表板服务
type DashboardService struct {
	db           *gorm.DB
	chartService *ChartService
	cacheService CacheService
}

// NewDashboardService 创建仪表板服务实例
func NewDashboardService(db *gorm.DB, chartService *ChartService, cacheService CacheService) *DashboardService {
	return &DashboardService{
		db:           db,
		chartService: chartService,
		cacheService: cacheService,
	}
}

// CreateDashboard 创建仪表板
func (s *DashboardService) CreateDashboard(req *models.CreateDashboardRequest, userID uint) (*models.Dashboard, error) {
	// 清除用户的仪表板列表缓存
	s.cacheService.Clear(context.Background(), fmt.Sprintf("dashboard:list:%d:*", userID))
	// 初始化默认配置
	if req.Layout == nil {
		req.Layout = models.Layout{
			"columns": 12,
			"rows":    6,
		}
	}

	if req.Config == nil {
		req.Config = models.DashboardConfig{
			"refreshInterval": 60,
			"theme":           "light",
		}
	}

	// 创建仪表板
	dashboard := &models.Dashboard{
		Title:       req.Title,
		Description: req.Description,
		Layout:      req.Layout,
		Config:      req.Config,
		CreatedBy:   userID,
		UpdatedBy:   userID,
		IsPublic:    req.IsPublic,
	}

	if err := s.db.Create(dashboard).Error; err != nil {
		return nil, err
	}

	return dashboard, nil
}

// GetDashboardByID 根据ID获取仪表板
func (s *DashboardService) GetDashboardByID(id uint, userID uint) (*models.Dashboard, error) {
	// 尝试从缓存获取
	cacheKey := fmt.Sprintf("dashboard:%d", id)
	var cachedDashboard models.Dashboard
	found, err := s.cacheService.Get(context.Background(), cacheKey, &cachedDashboard)
	if err == nil && found {
		// 即使从缓存获取，也需要检查权限
		if !cachedDashboard.IsPublic && cachedDashboard.CreatedBy != userID {
			return nil, errors.New("无权访问此仪表板")
		}
		return &cachedDashboard, nil
	}

	// 缓存未命中，从数据库查询
	var dashboard models.Dashboard
	result := s.db.Preload("Widgets").Preload("Widgets.Chart").First(&dashboard, id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("仪表板不存在")
		}
		return nil, result.Error
	}

	// 检查权限（仅仪表板所有者或公开仪表板可访问）
	if !dashboard.IsPublic && dashboard.CreatedBy != userID {
		return nil, errors.New("无权访问此仪表板")
	}

	// 存入缓存，有效期30分钟
	s.cacheService.Set(context.Background(), cacheKey, dashboard, 30*time.Minute)
	return &dashboard, nil
}

// ListDashboards 获取仪表板列表
func (s *DashboardService) ListDashboards(userID uint, page, pageSize int, search string) ([]models.Dashboard, int64, error) {
	// 尝试从缓存获取
	cacheKey := fmt.Sprintf("dashboard:list:%d:%d:%d:%s", userID, page, pageSize, search)
	type CachedResult struct {
		Dashboards []models.Dashboard
		Total      int64
	}
	var cachedResult CachedResult
	found, err := s.cacheService.Get(context.Background(), cacheKey, &cachedResult)
	if err == nil && found {
		return cachedResult.Dashboards, cachedResult.Total, nil
	}

	// 缓存未命中，从数据库查询
	var dashboards []models.Dashboard
	var total int64

	query := s.db.Model(&models.Dashboard{}).Where("created_by = ? OR is_public = ?", userID, true)

	if search != "" {
		query = query.Where("title LIKE ? OR description LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := query.Offset(offset).Limit(pageSize).Order("updated_at DESC").Find(&dashboards).Error; err != nil {
		return nil, 0, err
	}

	// 存入缓存，有效期15分钟
	cachedResult = CachedResult{
		Dashboards: dashboards,
		Total:      total,
	}
	s.cacheService.Set(context.Background(), cacheKey, cachedResult, 15*time.Minute)
	return dashboards, total, nil
}

// UpdateDashboard 更新仪表板
func (s *DashboardService) UpdateDashboard(id uint, req *models.UpdateDashboardRequest, userID uint) (*models.Dashboard, error) {
	// 清除缓存
	s.cacheService.Delete(context.Background(), fmt.Sprintf("dashboard:%d", id))
	// 清除用户的仪表板列表缓存
	s.cacheService.Clear(context.Background(), fmt.Sprintf("dashboard:list:%d:*", userID))
	// 获取仪表板
	dashboard, err := s.GetDashboardByID(id, userID)
	if err != nil {
		return nil, err
	}

	// 检查权限（仅仪表板所有者可编辑）
	if dashboard.CreatedBy != userID {
		return nil, errors.New("无权修改此仪表板")
	}

	// 更新字段
	updates := make(map[string]interface{})
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.Layout != nil {
		updates["layout"] = req.Layout
	}
	if req.Config != nil {
		updates["config"] = req.Config
	}
	updates["is_public"] = req.IsPublic
	updates["updated_by"] = userID

	if err := s.db.Model(dashboard).Updates(updates).Error; err != nil {
		return nil, err
	}

	// 重新加载仪表板
	if err := s.db.Preload("Widgets").Preload("Widgets.Chart").First(dashboard, id).Error; err != nil {
		return nil, err
	}

	return dashboard, nil
}

// DeleteDashboard 删除仪表板
func (s *DashboardService) DeleteDashboard(id uint, userID uint) error {
	// 清除缓存
	s.cacheService.Delete(context.Background(), fmt.Sprintf("dashboard:%d", id))
	// 清除用户的仪表板列表缓存
	s.cacheService.Clear(context.Background(), fmt.Sprintf("dashboard:list:%d:*", userID))
	// 获取仪表板
	dashboard, err := s.GetDashboardByID(id, userID)
	if err != nil {
		return err
	}

	// 检查权限（仅仪表板所有者可删除）
	if dashboard.CreatedBy != userID {
		return errors.New("无权删除此仪表板")
	}

	// 开启事务
	return s.db.Transaction(func(tx *gorm.DB) error {
		// 删除仪表板的所有部件
		if err := tx.Where("dashboard_id = ?", id).Delete(&models.Widget{}).Error; err != nil {
			return err
		}

		// 删除仪表板
		if err := tx.Delete(dashboard).Error; err != nil {
			return err
		}

		return nil
	})
}

// CreateWidget 创建部件
func (s *DashboardService) CreateWidget(dashboardID uint, req *models.CreateWidgetRequest, userID uint) (*models.Widget, error) {
	// 清除仪表板详情缓存
	s.cacheService.Delete(context.Background(), fmt.Sprintf("dashboard:%d", dashboardID))
	// 清除用户的仪表板列表缓存
	s.cacheService.Clear(context.Background(), fmt.Sprintf("dashboard:list:%d:*", userID))
	// 获取仪表板
	dashboard, err := s.GetDashboardByID(dashboardID, userID)
	if err != nil {
		return nil, err
	}

	// 检查权限（仅仪表板所有者可添加部件）
	if dashboard.CreatedBy != userID {
		return nil, errors.New("无权在此仪表板添加部件")
	}

	// 检查图表是否存在且可访问
	_, err = s.chartService.GetChartByID(req.ChartID, userID)
	if err != nil {
		return nil, fmt.Errorf("图表无效: %w", err)
	}

	// 创建部件
	widget := &models.Widget{
		DashboardID: dashboardID,
		ChartID:     req.ChartID,
		Title:       req.Title,
		Position:    req.Position,
		Config:      req.Config,
	}

	// 设置默认位置属性
	if widget.Position.MinW == 0 {
		widget.Position.MinW = 2
	}
	if widget.Position.MinH == 0 {
		widget.Position.MinH = 2
	}
	if widget.Position.I == "" {
		widget.Position.I = fmt.Sprintf("widget_%d", req.ChartID)
	}

	if err := s.db.Create(widget).Error; err != nil {
		return nil, err
	}

	// 加载图表信息
	if err := s.db.Preload("Chart").First(widget, widget.ID).Error; err != nil {
		return nil, err
	}

	return widget, nil
}

// UpdateWidget 更新部件
func (s *DashboardService) UpdateWidget(dashboardID uint, widgetID uint, req *models.UpdateWidgetRequest, userID uint) (*models.Widget, error) {
	// 清除仪表板详情缓存
	s.cacheService.Delete(context.Background(), fmt.Sprintf("dashboard:%d", dashboardID))
	// 获取仪表板
	dashboard, err := s.GetDashboardByID(dashboardID, userID)
	if err != nil {
		return nil, err
	}

	// 检查权限（仅仪表板所有者可编辑部件）
	if dashboard.CreatedBy != userID {
		return nil, errors.New("无权修改此部件")
	}

	// 获取部件
	var widget models.Widget
	result := s.db.Where("id = ? AND dashboard_id = ?", widgetID, dashboardID).First(&widget)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, errors.New("部件不存在")
		}
		return nil, result.Error
	}

	// 更新字段
	updates := make(map[string]interface{})
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Position.X != 0 || req.Position.Y != 0 || req.Position.W != 0 || req.Position.H != 0 {
		updates["position"] = req.Position
	}
	if req.Config != nil {
		updates["config"] = req.Config
	}

	if err := s.db.Model(&widget).Updates(updates).Error; err != nil {
		return nil, err
	}

	// 重新加载部件
	if err := s.db.Preload("Chart").First(&widget, widgetID).Error; err != nil {
		return nil, err
	}

	return &widget, nil
}

// DeleteWidget 删除部件
func (s *DashboardService) DeleteWidget(dashboardID uint, widgetID uint, userID uint) error {
	// 清除仪表板详情缓存
	s.cacheService.Delete(context.Background(), fmt.Sprintf("dashboard:%d", dashboardID))
	// 获取仪表板
	dashboard, err := s.GetDashboardByID(dashboardID, userID)
	if err != nil {
		return err
	}

	// 检查权限（仅仪表板所有者可删除部件）
	if dashboard.CreatedBy != userID {
		return errors.New("无权删除此部件")
	}

	// 删除部件
	result := s.db.Where("id = ? AND dashboard_id = ?", widgetID, dashboardID).Delete(&models.Widget{})
	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("部件不存在")
	}

	return nil
}

// DuplicateDashboard 复制仪表板
func (s *DashboardService) DuplicateDashboard(id uint, userID uint, newTitle string) (*models.Dashboard, error) {
	// 获取原仪表板
	originalDashboard, err := s.GetDashboardByID(id, userID)
	if err != nil {
		return nil, err
	}

	// 开启事务
	var newDashboard *models.Dashboard
	err = s.db.Transaction(func(tx *gorm.DB) error {
		// 创建新仪表板
		newDashboard = &models.Dashboard{
			Title:       newTitle,
			Description: originalDashboard.Description,
			Layout:      originalDashboard.Layout,
			Config:      originalDashboard.Config,
			CreatedBy:   userID,
			UpdatedBy:   userID,
			IsPublic:    false, // 复制的仪表板默认为非公开
		}

		if err := tx.Create(newDashboard).Error; err != nil {
			return err
		}

		// 复制所有部件
		for _, widget := range originalDashboard.Widgets {
			newWidget := &models.Widget{
				DashboardID: newDashboard.ID,
				ChartID:     widget.ChartID,
				Title:       widget.Title,
				Position:    widget.Position,
				Config:      widget.Config,
			}

			// 生成新的部件ID
			newWidget.Position.I = fmt.Sprintf("widget_%d_%d", newWidget.ChartID, newDashboard.ID)

			if err := tx.Create(newWidget).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// 加载新仪表板及其部件
	if err := s.db.Preload("Widgets").Preload("Widgets.Chart").First(newDashboard, newDashboard.ID).Error; err != nil {
		return nil, err
	}

	return newDashboard, nil
}
