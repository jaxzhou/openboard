package services

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"openboard-trae/database"
	"openboard-trae/models"
)

// MetadataService 元数据服务
type MetadataService struct {
	db                *gorm.DB
	datasourceService *DatasourceService
	connectionPool    *database.ConnectionPool
}

// NewMetadataService 创建新的元数据服务
func NewMetadataService(db *gorm.DB, datasourceService *DatasourceService, pool *database.ConnectionPool) *MetadataService {
	return &MetadataService{
		db:                db,
		datasourceService: datasourceService,
		connectionPool:    pool,
	}
}

// ScanMetadataTask 创建元数据扫描任务
func (s *MetadataService) ScanMetadataTask(datasourceID uint) (*models.MetadataScanTask, error) {
	// 创建扫描任务
	task := &models.MetadataScanTask{
		DataSourceID: datasourceID,
		Status:       "pending",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// 保存到数据库
	if err := s.db.Create(task).Error; err != nil {
		return nil, err
	}

	// 异步执行扫描
	go s.executeScan(task.ID, datasourceID)

	return task, nil
}

// executeScan 执行元数据扫描
func (s *MetadataService) executeScan(taskID, datasourceID uint) {
	// 更新任务状态为运行中
	if err := s.updateTaskStatus(taskID, "running"); err != nil {
		return
	}

	// 验证数据源是否存在
	_, err := s.datasourceService.GetDatasource(datasourceID)
	if err != nil {
		s.updateTaskStatusWithError(taskID, "failed", fmt.Sprintf("获取数据源失败: %v", err))
		return
	}

	// 开始事务
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			s.updateTaskStatusWithError(taskID, "failed", fmt.Sprintf("扫描过程中发生panic: %v", r))
		}
	}()

	// 删除旧的表和列信息
	if err := tx.Where("datasource_id = ?", datasourceID).Delete(&models.DataSourceColumn{}).Error; err != nil {
		tx.Rollback()
		s.updateTaskStatusWithError(taskID, "failed", fmt.Sprintf("删除旧列信息失败: %v", err))
		return
	}

	if err := tx.Where("datasource_id = ?", datasourceID).Delete(&models.DataSourceTable{}).Error; err != nil {
		tx.Rollback()
		s.updateTaskStatusWithError(taskID, "failed", fmt.Sprintf("删除旧表信息失败: %v", err))
		return
	}

	// 获取表列表
	tables, err := s.datasourceService.GetTables(datasourceID)
	if err != nil {
		tx.Rollback()
		s.updateTaskStatusWithError(taskID, "failed", fmt.Sprintf("获取表列表失败: %v", err))
		return
	}

	// 更新任务的总表数
	if err := tx.Model(&models.MetadataScanTask{}).Where("id = ?", taskID).Update("total_tables", len(tables)).Error; err != nil {
		tx.Rollback()
		s.updateTaskStatusWithError(taskID, "failed", fmt.Sprintf("更新任务信息失败: %v", err))
		return
	}

	scannedTables := 0
	// 处理每个表
	for _, table := range tables {
		// 创建表记录
		dbTable := &models.DataSourceTable{
			DataSourceID: datasourceID,
			Name:         table.Name,
			Description:  table.Description,
			Engine:       table.Engine,
			RowCount:     table.RowCount,
			Size:         table.Size,
			IsView:       false,
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}

		if err := tx.Create(dbTable).Error; err != nil {
			tx.Rollback()
			s.updateTaskStatusWithError(taskID, "failed", fmt.Sprintf("创建表记录失败: %v", err))
			return
		}

		// 获取列信息
		columns, err := s.datasourceService.GetTableColumns(datasourceID, table.Name)
		if err != nil {
			tx.Rollback()
			s.updateTaskStatusWithError(taskID, "failed", fmt.Sprintf("获取列信息失败: %v", err))
			return
		}

		// 保存列信息
		for _, column := range columns {
			dbColumn := &models.DataSourceColumn{
				DataSourceID:  datasourceID,
				TableID:       dbTable.ID,
				Name:          column.Name,
				Type:          column.Type,
				Nullable:      column.Nullable,
				Description:   column.Description,
				IsPrimaryKey:  column.IsPrimaryKey,
				Position:      column.Position,
				Collation:     column.Collation,
				AutoIncrement: column.AutoIncrement,
				CreatedAt:     time.Now(),
				UpdatedAt:     time.Now(),
			}

			if column.Default != nil {
				dbColumn.Default = *column.Default
			}

			if err := tx.Create(dbColumn).Error; err != nil {
				tx.Rollback()
				s.updateTaskStatusWithError(taskID, "failed", fmt.Sprintf("保存列信息失败: %v", err))
				return
			}
		}

		// 更新已扫描表数
		scannedTables++
		if err := tx.Model(&models.MetadataScanTask{}).Where("id = ?", taskID).Update("scanned_tables", scannedTables).Error; err != nil {
			tx.Rollback()
			s.updateTaskStatusWithError(taskID, "failed", fmt.Sprintf("更新扫描进度失败: %v", err))
			return
		}
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		s.updateTaskStatusWithError(taskID, "failed", fmt.Sprintf("提交事务失败: %v", err))
		return
	}

	// 更新任务状态为完成
	if err := s.updateTaskStatusComplete(taskID); err != nil {
		return
	}
}

// GetScanTasks 获取数据源的扫描任务列表
func (s *MetadataService) GetScanTasks(datasourceID uint, page, pageSize int) ([]models.MetadataScanTask, int64, error) {
	var tasks []models.MetadataScanTask
	var total int64

	// 计算总数
	if err := s.db.Model(&models.MetadataScanTask{}).Where("datasource_id = ?", datasourceID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := s.db.Where("datasource_id = ?", datasourceID).Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&tasks).Error; err != nil {
		return nil, 0, err
	}

	return tasks, total, nil
}

// GetScanTask 获取扫描任务详情
func (s *MetadataService) GetScanTask(taskID uint) (*models.MetadataScanTask, error) {
	var task models.MetadataScanTask
	if err := s.db.First(&task, taskID).Error; err != nil {
		return nil, err
	}
	return &task, nil
}

// GetDataSourceTables 获取数据源的表信息列表
func (s *MetadataService) GetDataSourceTables(datasourceID uint, page, pageSize int) ([]models.DataSourceTable, int64, error) {
	var tables []models.DataSourceTable
	var total int64

	// 计算总数
	if err := s.db.Model(&models.DataSourceTable{}).Where("datasource_id = ?", datasourceID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	if err := s.db.Where("datasource_id = ?", datasourceID).Order("name").Offset(offset).Limit(pageSize).Find(&tables).Error; err != nil {
		return nil, 0, err
	}

	return tables, total, nil
}

// GetTableColumns 获取表的列信息（通过tableID）
func (s *MetadataService) GetTableColumns(tableID uint) ([]models.DataSourceColumn, error) {
	var columns []models.DataSourceColumn
	if err := s.db.Where("table_id = ?", tableID).Order("position").Find(&columns).Error; err != nil {
		return nil, err
	}
	return columns, nil
}

// GetTableColumnsByName 获取表的列信息（通过datasourceID和tableName）
func (s *MetadataService) GetTableColumnsByName(datasourceID uint, tableName string) ([]models.DataSourceColumn, error) {
	// 首先获取表的ID
	var table models.DataSourceTable
	if err := s.db.Where("datasource_id = ? AND name = ?", datasourceID, tableName).First(&table).Error; err != nil {
		return nil, err
	}

	// 然后获取列信息
	return s.GetTableColumns(table.ID)
}

// GetTableIndexes 获取表的索引信息（通过tableID）
func (s *MetadataService) GetTableIndexes(tableID uint) ([]models.Index, error) {
	// 获取表的基本信息
	var table models.DataSourceTable
	if err := s.db.First(&table, tableID).Error; err != nil {
		return nil, err
	}

	// 直接从数据源获取索引信息
	return s.datasourceService.GetTableIndexes(table.DataSourceID, table.Name)
}

// GetTableIndexesByName 获取表的索引信息（通过datasourceID和tableName）
func (s *MetadataService) GetTableIndexesByName(datasourceID uint, tableName string) ([]models.Index, error) {
	// 直接从数据源获取索引信息
	return s.datasourceService.GetTableIndexes(datasourceID, tableName)
}

// GetTableForeignKeys 获取表的外键信息（通过tableID）
func (s *MetadataService) GetTableForeignKeys(tableID uint) ([]models.ForeignKey, error) {
	// 获取表的基本信息
	var table models.DataSourceTable
	if err := s.db.First(&table, tableID).Error; err != nil {
		return nil, err
	}

	// 直接从数据源获取外键信息
	return s.datasourceService.GetTableForeignKeys(table.DataSourceID, table.Name)
}

// GetTableForeignKeysByName 获取表的外键信息（通过datasourceID和tableName）
func (s *MetadataService) GetTableForeignKeysByName(datasourceID uint, tableName string) ([]models.ForeignKey, error) {
	// 直接从数据源获取外键信息
	return s.datasourceService.GetTableForeignKeys(datasourceID, tableName)
}

// updateTaskStatus 更新任务状态
func (s *MetadataService) updateTaskStatus(taskID uint, status string) error {
	return s.db.Model(&models.MetadataScanTask{}).Where("id = ?", taskID).Updates(map[string]interface{}{
		"status":     status,
		"updated_at": time.Now(),
	}).Error
}

// updateTaskStatusWithError 更新任务状态为失败并记录错误
func (s *MetadataService) updateTaskStatusWithError(taskID uint, status string, errorMessage string) error {
	return s.db.Model(&models.MetadataScanTask{}).Where("id = ?", taskID).Updates(map[string]interface{}{
		"status":        status,
		"error_message": errorMessage,
		"updated_at":    time.Now(),
	}).Error
}

// updateTaskStatusComplete 更新任务状态为完成
func (s *MetadataService) updateTaskStatusComplete(taskID uint) error {
	return s.db.Model(&models.MetadataScanTask{}).Where("id = ?", taskID).Updates(map[string]interface{}{
		"status":       "completed",
		"completed_at": time.Now(),
		"updated_at":   time.Now(),
	}).Error
}
