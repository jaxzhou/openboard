package service

import (
	"fmt"
	"openboard-backend/database"
	"openboard-backend/model"
)

// DataSourceService 数据源服务
type DataSourceService struct{}

// NewDataSourceService 创建数据源服务实例
func NewDataSourceService() *DataSourceService {
	return &DataSourceService{}
}

// TestConnection 测试数据库连接
func (s *DataSourceService) TestConnection(req model.TestConnectionRequest) model.TestConnectionResponse {
	factory := &DatabaseFactory{}
	database := factory.CreateDatabase(req.Type)
	if database == nil {
		return model.TestConnectionResponse{
			Success: false,
			Message: fmt.Sprintf("不支持的数据库类型: %s", req.Type),
		}
	}
	
	return database.TestConnection(req)
}

// GetDataSourceByID 根据ID获取数据源
func (s *DataSourceService) GetDataSourceByID(id int64) (model.DataSource, error) {
	var ds model.DataSource
	err := database.DB.QueryRow(
		"SELECT id, name, type, host, port, username, password, db_name FROM data_sources WHERE id = ?",
		id,
	).Scan(&ds.ID, &ds.Name, &ds.Type, &ds.Host, &ds.Port, &ds.Username, &ds.Password, &ds.DbName)
	return ds, err
}


