package models

import (
	"time"

	"gorm.io/gorm"
)

// Table 数据库表模型
type Table struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Schema      string `json:"schema,omitempty"`
	Engine      string `json:"engine,omitempty"` // MySQL引擎
	RowCount    int64  `json:"row_count,omitempty"`
	Size        int64  `json:"size,omitempty"` // 表大小（字节）
	CreatedAt   string `json:"created_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
}

// Column 数据库列模型
type Column struct {
	Name          string  `json:"name"`
	Type          string  `json:"type"`
	Nullable      bool    `json:"nullable"`
	Default       *string `json:"default,omitempty"`
	Description   string  `json:"description,omitempty"`
	IsPrimaryKey  bool    `json:"is_primary_key"`
	Position      int     `json:"position"`
	Collation     string  `json:"collation,omitempty"`
	AutoIncrement bool    `json:"auto_increment,omitempty"`
}

// Index 数据库索引模型
type Index struct {
	Name        string   `json:"name"`
	Columns     []string `json:"columns"`
	IsUnique    bool     `json:"is_unique"`
	IsPrimary   bool     `json:"is_primary"`
	Description string   `json:"description,omitempty"`
}

// ForeignKey 外键关系模型
type ForeignKey struct {
	Name             string `json:"name"`
	ColumnName       string `json:"column_name"`
	ReferencedTable  string `json:"referenced_table"`
	ReferencedColumn string `json:"referenced_column"`
	OnDelete         string `json:"on_delete,omitempty"`
	OnUpdate         string `json:"on_update,omitempty"`
}

// TableMetadata 完整的表元数据
type TableMetadata struct {
	Table       Table        `json:"table"`
	Columns     []Column     `json:"columns"`
	Indexes     []Index      `json:"indexes,omitempty"`
	ForeignKeys []ForeignKey `json:"foreign_keys,omitempty"`
}

// SchemaMetadata 数据库架构元数据
type SchemaMetadata struct {
	Tables []Table `json:"tables"`
	Views  []Table `json:"views,omitempty"`
}

// DataSourceTable 数据源表模型（存储在数据库中）
type DataSourceTable struct {
	ID            uint           `json:"id" gorm:"primaryKey"`
	DataSourceID  uint           `json:"datasource_id" gorm:"column:datasource_id;not null;index"` // 关联数据源
	Name          string         `json:"name" gorm:"size:255;not null"`
	Schema        string         `json:"schema" gorm:"size:255"`
	Description   string         `json:"description" gorm:"type:text"`
	Engine        string         `json:"engine" gorm:"size:50"`
	RowCount      int64          `json:"row_count" gorm:"default:0"`
	Size          int64          `json:"size" gorm:"default:0"`
	IsView        bool           `json:"is_view" gorm:"default:false"`
	LastScannedAt *time.Time     `json:"last_scanned_at"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// TableName 指定表名
func (DataSourceTable) TableName() string {
	return "datasource_tables"
}

// DataSourceColumn 数据源列表模型（存储在数据库中）
type DataSourceColumn struct {
	ID            uint           `json:"id" gorm:"primaryKey"`
	DataSourceID  uint           `json:"datasource_id" gorm:"column:datasource_id;not null;index"` // 关联数据源
	TableID       uint           `json:"table_id" gorm:"not null;index"`                           // 关联表
	Name          string         `json:"name" gorm:"size:255;not null"`
	Type          string         `json:"type" gorm:"size:100;not null"`
	Nullable      bool           `json:"nullable" gorm:"default:true"`
	Default       string         `json:"default" gorm:"type:text"`
	Description   string         `json:"description" gorm:"type:text"`
	IsPrimaryKey  bool           `json:"is_primary_key" gorm:"default:false"`
	Position      int            `json:"position" gorm:"default:0"`
	Collation     string         `json:"collation" gorm:"size:50"`
	AutoIncrement bool           `json:"auto_increment" gorm:"default:false"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// TableName 指定表名
func (DataSourceColumn) TableName() string {
	return "datasource_columns"
}

// MetadataScanTask 元数据扫描任务模型
type MetadataScanTask struct {
	ID            uint           `json:"id" gorm:"primaryKey"`
	DataSourceID  uint           `json:"datasource_id" gorm:"column:datasource_id;not null;index"`
	Status        string         `json:"status" gorm:"size:50;default:'pending'"` // pending, running, completed, failed
	ErrorMessage  string         `json:"error_message" gorm:"type:text"`
	TotalTables   int            `json:"total_tables" gorm:"default:0"`
	ScannedTables int            `json:"scanned_tables" gorm:"default:0"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	CompletedAt   *time.Time     `json:"completed_at"`
	DeletedAt     gorm.DeletedAt `json:"deleted_at,omitempty" gorm:"index"`
}

// TableName 指定表名
func (MetadataScanTask) TableName() string {
	return "metadata_scan_tasks"
}
