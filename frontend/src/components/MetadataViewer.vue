<template>
  <div class="metadata-viewer">
    <div v-if="loading" class="loading">
      <div class="spinner"></div>
      <p>加载元数据中...</p>
    </div>
    
    <div v-else-if="error" class="error-message">
      <p>{{ error }}</p>
      <button class="btn btn-secondary" @click="refreshMetadata">重试</button>
    </div>
    
    <div v-else-if="!tableName" class="empty-state">
      <p>请选择一个表以查看其元数据</p>
    </div>
    
    <div v-else class="metadata-content">
      <!-- 表信息标题 -->
      <div class="table-header">
        <h2>{{ tableName }} - 表结构</h2>
        <button class="btn btn-sm btn-primary" @click="refreshMetadata">刷新</button>
      </div>
      
      <!-- 导航标签 -->
      <div class="nav-tabs">
        <button 
          v-for="tab in tabs" 
          :key="tab.key"
          class="tab-button"
          :class="{ active: activeTab === tab.key }"
          @click="activeTab = tab.key"
        >
          {{ tab.label }}
        </button>
      </div>
      
      <!-- 表结构内容 -->
      <div v-if="activeTab === 'structure'" class="tab-content">
        <div class="table-responsive">
          <table class="table table-striped">
            <thead>
              <tr>
                <th>列名</th>
                <th>数据类型</th>
                <th>长度</th>
                <th>是否为空</th>
                <th>默认值</th>
                <th>描述</th>
                <th>是否自增</th>
                <th>排序规则</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="column in columns" :key="column.name">
                <td class="column-name">{{ column.name }}</td>
                <td>{{ column.type }}</td>
                <td>{{ column.length || '-' }}</td>
                <td>{{ column.nullable ? '是' : '否' }}</td>
                <td>{{ column.default_value || '-' }}</td>
                <td>{{ column.description || '-' }}</td>
                <td>{{ column.auto_increment ? '是' : '否' }}</td>
                <td>{{ column.collation || '-' }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-if="columns.length === 0" class="no-data">
          暂无列信息
        </div>
      </div>
      
      <!-- 索引信息内容 -->
      <div v-if="activeTab === 'indexes'" class="tab-content">
        <div class="table-responsive">
          <table class="table table-striped">
            <thead>
              <tr>
                <th>索引名</th>
                <th>列名</th>
                <th>索引类型</th>
                <th>是否唯一</th>
                <th>是否主键</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="index in indexes" :key="index.name + index.column">
                <td>{{ index.name }}</td>
                <td>{{ index.column }}</td>
                <td>{{ index.type }}</td>
                <td>{{ index.unique ? '是' : '否' }}</td>
                <td>{{ index.primary ? '是' : '否' }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-if="indexes.length === 0" class="no-data">
          暂无索引信息
        </div>
      </div>
      
      <!-- 外键信息内容 -->
      <div v-if="activeTab === 'foreignKeys'" class="tab-content">
        <div class="table-responsive">
          <table class="table table-striped">
            <thead>
              <tr>
                <th>外键名</th>
                <th>源列</th>
                <th>目标表</th>
                <th>目标列</th>
                <th>更新规则</th>
                <th>删除规则</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="foreignKey in foreignKeys" :key="foreignKey.name">
                <td>{{ foreignKey.name }}</td>
                <td>{{ foreignKey.source_column }}</td>
                <td>{{ foreignKey.target_table }}</td>
                <td>{{ foreignKey.target_column }}</td>
                <td>{{ foreignKey.on_update }}</td>
                <td>{{ foreignKey.on_delete }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-if="foreignKeys.length === 0" class="no-data">
          暂无外键信息
        </div>
      </div>
      
      <!-- 表元数据内容 -->
      <div v-if="activeTab === 'metadata'" class="tab-content">
        <div class="metadata-grid">
          <div class="metadata-item">
            <strong>表名:</strong> {{ tableMetadata.name }}
          </div>
          <div class="metadata-item">
            <strong>引擎:</strong> {{ tableMetadata.engine || '-' }}
          </div>
          <div class="metadata-item">
            <strong>行数:</strong> {{ tableMetadata.row_count || '-' }}
          </div>
          <div class="metadata-item">
            <strong>大小:</strong> {{ formatSize(tableMetadata.size_bytes) }}
          </div>
          <div class="metadata-item">
            <strong>创建时间:</strong> {{ formatDate(tableMetadata.created_at) }}
          </div>
          <div class="metadata-item">
            <strong>更新时间:</strong> {{ formatDate(tableMetadata.updated_at) }}
          </div>
          <div class="metadata-item">
            <strong>字符集:</strong> {{ tableMetadata.charset || '-' }}
          </div>
          <div class="metadata-item">
            <strong>排序规则:</strong> {{ tableMetadata.collation || '-' }}
          </div>
          <div class="metadata-item">
            <strong>注释:</strong> {{ tableMetadata.comment || '-' }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import datasourceService from '../api/datasource';

export default {
  name: 'MetadataViewer',
  props: {
    datasourceId: {
      type: Number,
      required: true
    },
    tableName: {
      type: String,
      default: ''
    }
  },
  data() {
    return {
      loading: false,
      error: '',
      columns: [],
      indexes: [],
      foreignKeys: [],
      tableMetadata: {},
      activeTab: 'structure',
      tabs: [
        { key: 'structure', label: '表结构' },
        { key: 'indexes', label: '索引' },
        { key: 'foreignKeys', label: '外键' },
        { key: 'metadata', label: '元数据' }
      ]
    };
  },
  watch: {
    datasourceId: {
      handler() {
        if (this.datasourceId && this.tableName) {
          this.fetchMetadata();
        }
      },
      immediate: true
    },
    tableName: {
      handler() {
        if (this.datasourceId && this.tableName) {
          this.fetchMetadata();
        }
      },
      immediate: true
    }
  },
  methods: {
    async fetchMetadata() {
      if (!this.datasourceId || !this.tableName) {
        console.log('缺少数据源ID或表名');
        return;
      }
      
      this.loading = true;
      this.error = '';
      this.columns = []; // 重置列数据
      this.indexes = [];
      this.foreignKeys = [];
      this.tableMetadata = {};
      
      try {
        console.log(`开始获取表 ${this.tableName} 的元数据，数据源ID: ${this.datasourceId}`);
        
        // 优先获取列信息，因为这是主要问题点
        console.log('正在获取表列信息...');
        const columnsResponse = await datasourceService.getTableColumns(this.datasourceId, this.tableName);
        console.log('列信息API响应:', JSON.stringify(columnsResponse, null, 2));
        
        // 处理响应数据
        if (columnsResponse && (columnsResponse.success === true || columnsResponse.success === undefined)) {
          // 标准化数据格式，确保每个列对象有必要的属性
          const rawColumns = columnsResponse.data || columnsResponse || [];
          console.log('原始列数据:', rawColumns.length, '项');
          
          this.columns = rawColumns.map(col => ({
            name: col.name || col.Name || '未知',
            type: col.type || col.Type || 'unknown',
            length: this.extractLengthFromType(col.type || col.Type || ''),
            nullable: col.nullable !== undefined ? col.nullable : 
                     (col.Nullable !== undefined ? col.Nullable : false),
            default_value: col.default_value || col.Default || '-',
            description: col.description || col.Description || '-',
            auto_increment: col.auto_increment || col.AutoIncrement || false,
            collation: col.collation || col.Collation || '-',
            is_primary_key: col.is_primary_key || col.IsPrimaryKey || false
          }));
          
          console.log('处理后的列数据:', this.columns.length, '列');
        } else {
          console.error('获取列信息失败:', columnsResponse.error?.message || JSON.stringify(columnsResponse));
          this.error = '获取列信息失败';
        }
        
        // 继续获取其他信息，但不再中断流程
        try {
          console.log('正在获取索引信息...');
          const indexesResponse = await datasourceService.getTableIndexes(this.datasourceId, this.tableName);
          if (indexesResponse && (indexesResponse.success === true || indexesResponse.success === undefined)) {
            this.indexes = indexesResponse.data || indexesResponse || [];
            console.log('获取索引信息成功:', this.indexes.length, '个索引');
          }
        } catch (err) {
          console.error('获取索引信息失败:', err);
        }
        
        try {
          console.log('正在获取外键信息...');
          const foreignKeysResponse = await datasourceService.getTableForeignKeys(this.datasourceId, this.tableName);
          if (foreignKeysResponse && (foreignKeysResponse.success === true || foreignKeysResponse.success === undefined)) {
            this.foreignKeys = foreignKeysResponse.data || foreignKeysResponse || [];
            console.log('获取外键信息成功:', this.foreignKeys.length, '个外键');
          }
        } catch (err) {
          console.error('获取外键信息失败:', err);
        }
        
        try {
          console.log('正在获取表元数据...');
          const metadataResponse = await datasourceService.getTableMetadata(this.datasourceId, this.tableName);
          if (metadataResponse && (metadataResponse.success === true || metadataResponse.success === undefined)) {
            this.tableMetadata = metadataResponse.data || metadataResponse || {};
            console.log('获取表元数据成功');
          }
        } catch (err) {
          console.error('获取表元数据失败:', err);
        }
        
        // 如果没有获取到任何列数据，显示提示信息
        if (this.columns.length === 0) {
          this.error = '未能获取到表的列信息，请检查数据源连接和表名';
        }
      } catch (err) {
        console.error('获取元数据过程中出现异常:', err);
        this.error = '获取元数据失败，请稍后重试';
      } finally {
        this.loading = false;
        console.log('元数据获取完成，列数:', this.columns.length);
      }
    },
    
    // 从类型字符串中提取长度信息
    extractLengthFromType(typeString) {
      if (!typeString) return '-';
      
      // 尝试匹配常见的类型格式如 varchar(255), decimal(10,2) 等
      const match = typeString.match(/\((\d+(?:,\s*\d+)?)\)/);
      if (match && match[1]) {
        return match[1];
      }
      return '-';
    },
    
    refreshMetadata() {
      this.fetchMetadata();
    },
    
    formatDate(dateString) {
      if (!dateString) return '-';
      try {
        const date = new Date(dateString);
        return date.toLocaleString('zh-CN');
      } catch {
        return dateString;
      }
    },
    
    formatSize(bytes) {
      if (!bytes) return '-';
      if (bytes < 1024) return bytes + ' B';
      if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(2) + ' KB';
      if (bytes < 1024 * 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(2) + ' MB';
      return (bytes / (1024 * 1024 * 1024)).toFixed(2) + ' GB';
    }
  }
};
</script>

<style scoped>
.metadata-viewer {
  width: 100%;
  height: 100%;
  overflow: auto;
}

.loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px;
  color: #666;
}

.spinner {
  width: 40px;
  height: 40px;
  border: 4px solid #f3f3f3;
  border-top: 4px solid #007bff;
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin-bottom: 20px;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
}

.error-message {
  padding: 20px;
  text-align: center;
  color: #dc3545;
  background-color: #f8d7da;
  border: 1px solid #f5c6cb;
  border-radius: 4px;
  margin: 20px;
}

.empty-state {
  padding: 40px;
  text-align: center;
  color: #666;
  background-color: #f8f9fa;
  border-radius: 4px;
  margin: 20px;
}

.metadata-content {
  padding: 20px;
}

.table-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.table-header h2 {
  margin: 0;
  color: #333;
  font-size: 1.5rem;
}

.nav-tabs {
  display: flex;
  border-bottom: 2px solid #dee2e6;
  margin-bottom: 20px;
  overflow-x: auto;
}

.tab-button {
  padding: 10px 20px;
  border: none;
  background: none;
  cursor: pointer;
  font-size: 1rem;
  color: #6c757d;
  border-bottom: 3px solid transparent;
  transition: all 0.2s;
  white-space: nowrap;
}

.tab-button:hover {
  color: #007bff;
  background-color: #f8f9fa;
}

.tab-button.active {
  color: #007bff;
  border-bottom-color: #007bff;
  font-weight: 600;
}

.tab-content {
  padding: 20px;
  background: #fff;
  border: 1px solid #dee2e6;
  border-radius: 4px;
}

.table-responsive {
  overflow-x: auto;
  margin-bottom: 20px;
}

.table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.875rem;
}

.table th,
.table td {
  padding: 12px 15px;
  text-align: left;
  border-bottom: 1px solid #dee2e6;
}

.table th {
  background-color: #f8f9fa;
  font-weight: 600;
  color: #495057;
  white-space: nowrap;
}

.table-striped tbody tr:nth-of-type(odd) {
  background-color: rgba(0, 0, 0, 0.05);
}

.column-name {
  font-weight: 500;
  color: #007bff;
}

.no-data {
  text-align: center;
  padding: 40px;
  color: #666;
  background-color: #f8f9fa;
  border-radius: 4px;
}

.metadata-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.metadata-item {
  padding: 15px;
  background-color: #f8f9fa;
  border-radius: 4px;
  border-left: 4px solid #007bff;
}

.metadata-item strong {
  color: #495057;
  margin-right: 5px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .metadata-content {
    padding: 10px;
  }
  
  .table-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
  }
  
  .nav-tabs {
    flex-wrap: wrap;
  }
  
  .tab-button {
    padding: 8px 12px;
    font-size: 0.875rem;
  }
  
  .metadata-grid {
    grid-template-columns: 1fr;
  }
}
</style>