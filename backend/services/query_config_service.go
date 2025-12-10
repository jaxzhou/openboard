package services

import (
	"fmt"

	"gorm.io/gorm"

	"openboard-trae/models"
)

// QueryConfigService 处理查询配置的服务
type QueryConfigService struct {
	db                *gorm.DB
	datasourceService *DatasourceService
}

// NewQueryConfigService 创建查询配置服务实例
func NewQueryConfigService(db *gorm.DB, datasourceService *DatasourceService) *QueryConfigService {
	return &QueryConfigService{
		db:                db,
		datasourceService: datasourceService,
	}
}

// CreateQueryConfig 创建新的查询配置
func (s *QueryConfigService) CreateQueryConfig(savedQueryID uint, req *models.CreateQueryConfigRequest, userID uint) (*models.QueryConfig, error) {
	// 验证saved_query是否存在
	var savedQuery models.SavedQuery
	if err := s.db.Where("id = ? AND user_id = ?", savedQueryID, userID).First(&savedQuery).Error; err != nil {
		return nil, fmt.Errorf("saved query not found: %w", err)
	}

	// 创建查询配置记录
	queryConfig := &models.QueryConfig{
		SavedQueryID:   savedQueryID,
		QueryParamsObj: req.QueryParams,
		IsFavorite:     req.IsFavorite,
	}

	// 保存到数据库
	if err := s.db.Create(queryConfig).Error; err != nil {
		return nil, fmt.Errorf("failed to save query config: %w", err)
	}

	return queryConfig, nil
}

// GetQueryConfig 根据saved_query_id获取查询配置
func (s *QueryConfigService) GetQueryConfig(savedQueryID, userID uint) (*models.QueryConfig, error) {
	var queryConfig models.QueryConfig
	var savedQuery models.SavedQuery

	// 先验证saved_query是否存在且属于该用户
	if err := s.db.Where("id = ? AND user_id = ?", savedQueryID, userID).First(&savedQuery).Error; err != nil {
		return nil, fmt.Errorf("saved query not found: %w", err)
	}

	// 查询与该saved_query关联的查询配置
	if err := s.db.Where("saved_query_id = ?", savedQueryID).First(&queryConfig).Error; err != nil {
		return nil, fmt.Errorf("query config not found: %w", err)
	}

	return &queryConfig, nil
}

// UpdateQueryConfig 更新查询配置
func (s *QueryConfigService) UpdateQueryConfig(savedQueryID uint, req *models.UpdateQueryConfigRequest, userID uint) (*models.QueryConfig, error) {
	// 获取现有查询配置
	queryConfig, err := s.GetQueryConfig(savedQueryID, userID)
	if err != nil {
		return nil, err
	}

	// 更新基本信息
	queryConfig.IsFavorite = req.IsFavorite

	// 更新查询配置
	queryConfig.QueryParamsObj = req.QueryParams

	// 保存更新
	if err := s.db.Save(queryConfig).Error; err != nil {
		return nil, fmt.Errorf("failed to update query config: %w", err)
	}

	return queryConfig, nil
}

// DeleteQueryConfig 删除查询配置
func (s *QueryConfigService) DeleteQueryConfig(savedQueryID, userID uint) error {
	// 获取查询配置
	queryConfig, err := s.GetQueryConfig(savedQueryID, userID)
	if err != nil {
		return err
	}

	// 删除查询配置
	if err := s.db.Delete(queryConfig).Error; err != nil {
		return fmt.Errorf("failed to delete query config: %w", err)
	}

	return nil
}

// ListQueryConfigs 列出查询配置
func (s *QueryConfigService) ListQueryConfigs(userID uint, page, pageSize int, search string) ([]models.QueryConfig, int64, error) {
	var queryConfigs []models.QueryConfig
	var total int64

	// 构建查询，关联saved_queries表以过滤用户
	query := s.db.Model(&models.QueryConfig{}).Joins("JOIN saved_queries ON query_configs.saved_query_id = saved_queries.id").Where("saved_queries.user_id = ?", userID)

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count query configs: %w", err)
	}

	// 分页查询
	if page > 0 && pageSize > 0 {
		offset := (page - 1) * pageSize
		query = query.Offset(offset).Limit(pageSize)
	}

	// 执行查询
	if err := query.Order("query_configs.created_at DESC").Find(&queryConfigs).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to list query configs: %w", err)
	}

	return queryConfigs, total, nil
}
