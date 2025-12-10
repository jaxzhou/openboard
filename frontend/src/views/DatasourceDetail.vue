<template>
  <div class="datasource-detail">
    <div class="page-header">
      <div class="header-left">
        <h1 v-if="datasource">
          <span class="back-link" @click="goBack">&larr;</span>
          {{ datasource.name }}
        </h1>
        <h1 v-else>数据源详情</h1>
      </div>
      <div class="header-right">
        <button class="btn btn-danger" @click="deleteDatasource" v-if="datasource">
          删除数据源
        </button>
      </div>
    </div>
    
    <div v-if="loading" class="loading-container">
      <div class="spinner"></div>
      <p>加载数据源信息...</p>
    </div>
    
    <div v-else-if="error" class="error-container">
      <p>{{ error }}</p>
      <button class="btn btn-secondary" @click="fetchDatasource">重试</button>
    </div>
    
    <div v-else-if="!datasource" class="not-found">
      <p>未找到数据源</p>
      <button class="btn btn-primary" @click="goBack">返回数据源列表</button>
    </div>
    
    <div v-else class="datasource-content">
      <!-- 数据源基本信息 -->
      <div class="datasource-info">
        <div class="info-header">
          <h2>数据源信息</h2>
          <button class="btn btn-sm btn-primary" @click="editDatasource">编辑</button>
        </div>
        
        <div class="info-grid">
          <div class="info-item">
            <label>类型：</label>
            <span>{{ getDatabaseTypeLabel(datasource.type) }}</span>
          </div>
          <div class="info-item">
            <label>主机：</label>
            <span>{{ datasource.host }}</span>
          </div>
          <div class="info-item">
            <label>端口：</label>
            <span>{{ datasource.port }}</span>
          </div>
          <div class="info-item">
            <label>数据库：</label>
            <span>{{ datasource.database }}</span>
          </div>
          <div class="info-item">
            <label>用户名：</label>
            <span>{{ datasource.username }}</span>
          </div>
          <div class="info-item">
            <label>创建时间：</label>
            <span>{{ formatDate(datasource.created_at) }}</span>
          </div>
          <div class="info-item">
            <label>更新时间：</label>
            <span>{{ formatDate(datasource.updated_at) }}</span>
          </div>
          <div class="info-item">
            <label>状态：</label>
            <span :class="['status-badge', datasource.status]">
              {{ getStatusLabel(datasource.status) }}
            </span>
          </div>
        </div>
      </div>
      
      <!-- 数据源操作 -->
      <div class="datasource-actions">
        <button 
          class="btn btn-secondary" 
          @click="testConnection"
          :disabled="connectionTesting"
        >
          {{ connectionTesting ? '测试连接中...' : '测试连接' }}
        </button>
        <button 
          class="btn btn-primary" 
          @click="startMetadataScan"
          :disabled="scanning"
        >
          {{ scanning ? '扫描中...' : '扫描元数据' }}
        </button>
        <span v-if="connectionStatus" :class="['connection-result', connectionStatus.type]">
          {{ connectionStatus.message }}
        </span>
        <div v-if="scanTaskStatus" class="scan-status">
          <span :class="['scan-status-badge', scanTaskStatus.status]">
            {{ getScanStatusLabel(scanTaskStatus.status) }}
          </span>
          <div v-if="scanTaskProgress > 0" class="scan-progress">
            <div class="progress-bar">
              <div 
                class="progress-fill" 
                :style="{ width: scanTaskProgress + '%' }"
              ></div>
            </div>
            <span class="progress-text">{{ scanTaskProgress }}%</span>
          </div>
        </div>
      </div>
      
      <!-- 表和元数据管理 -->
      <div class="metadata-management">
        <div class="management-header">
          <h2>元数据管理</h2>
        </div>
        
        <div class="management-content">
          <!-- 表浏览器 -->
          <div class="table-browser-section">
            <DatasourceTableBrowser 
              :datasource-id="datasource.id"
              :refresh-signal="refreshSignal"
              @table-selected="onTableSelected"
            />
          </div>
          
          <!-- 右侧内容区 -->
          <div class="metadata-viewer-section">
            <!-- 元数据查看器 -->
            <div v-if="selectedTable" class="viewer-container">
              <div class="viewer-header">
                <h3>表结构 - {{ selectedTable }}</h3>
                <div class="header-actions">
                  <button class="btn btn-sm btn-primary mr-2" @click="refreshMetadata">
                    刷新元数据
                  </button>
                  <span v-if="tableMetadataUpdated" class="updated-indicator">
                    元数据已更新
                  </span>
                </div>
              </div>
              <MetadataViewer 
                :datasource-id="Number(datasource.id)"
                :table-name="selectedTable"
                :key="metadataRefreshKey"
              />
            </div>
            
            <!-- 扫描历史 -->
            <div class="scan-history-container">
              <h3>扫描历史</h3>
              <MetadataScanHistory :datasource-id="datasource.id" />
            </div>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 编辑数据源对话框 -->
    <div v-if="showEditDialog" class="dialog-overlay" @click.self="closeEditDialog">
      <div class="dialog-content">
        <div class="dialog-header">
          <h3>编辑数据源</h3>
          <button class="close-btn" @click="closeEditDialog">&times;</button>
        </div>
        <div class="dialog-body">
          <form @submit.prevent="updateDatasource">
            <div class="form-group">
              <label for="name">名称</label>
              <input 
                type="text" 
                id="name" 
                v-model="editForm.name" 
                class="form-control"
                required
              >
            </div>
            
            <div class="form-group">
              <label for="host">主机</label>
              <input 
                type="text" 
                id="host" 
                v-model="editForm.host" 
                class="form-control"
                required
              >
            </div>
            
            <div class="form-group">
              <label for="port">端口</label>
              <input 
                type="number" 
                id="port" 
                v-model="editForm.port" 
                class="form-control"
                required
              >
            </div>
            
            <div class="form-group">
              <label for="database">数据库</label>
              <input 
                type="text" 
                id="database" 
                v-model="editForm.database" 
                class="form-control"
                required
              >
            </div>
            
            <div class="form-group">
              <label for="username">用户名</label>
              <input 
                type="text" 
                id="username" 
                v-model="editForm.username" 
                class="form-control"
                required
              >
            </div>
            
            <div class="form-group">
              <label for="password">密码</label>
              <input 
                type="password" 
                id="password" 
                v-model="editForm.password" 
                class="form-control"
                placeholder="留空表示不修改密码"
              >
            </div>
            
            <div class="form-actions">
              <button type="button" class="btn btn-secondary" @click="closeEditDialog">取消</button>
              <button type="submit" class="btn btn-primary" :disabled="updating">
                {{ updating ? '保存中...' : '保存' }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import datasourceService from '../api/datasource';
import MetadataViewer from '../components/MetadataViewer.vue';
import DatasourceTableBrowser from '../components/DatasourceTableBrowser.vue';
import MetadataScanHistory from '../components/MetadataScanHistory.vue';

export default {
  name: 'DatasourceDetail',
  components: {
    DatasourceTableBrowser,
    MetadataViewer
  },
  data() {
      return {
        loading: false,
        error: '',
        datasource: null,
        selectedTable: '',
        showEditDialog: false,
        editForm: {},
        updating: false,
        connectionTesting: false,
        connectionStatus: null,
        scanTaskId: null,
        scanTaskStatus: null,
        scanTaskProgress: 0,
        scanning: false,
        tableMetadataUpdated: false,
        metadataRefreshKey: 0,
        refreshSignal: 0
      };
    },
  created() {
    this.fetchDatasource();
  },
  methods: {
    async fetchDatasource() {
      const idParam = this.$route.params.id;
      if (!idParam) {
        this.error = '无效的数据源ID';
        return;
      }
      
      // 确保ID格式正确，转换为数字或保留字符串
      const id = /^\d+$/.test(idParam) ? Number(idParam) : idParam;
      
      this.loading = true;
      this.error = '';
      
      try {
        const response = await datasourceService.getDatasource(id);
        
        if (response.success) {
          this.datasource = response.data;
        } else {
          this.error = response.error?.message || '获取数据源信息失败';
        }
      } catch (err) {
        console.error('获取数据源失败:', err);
        this.error = '获取数据源信息失败，请稍后重试';
      } finally {
        this.loading = false;
      }
    },
    
    goBack() {
      this.$router.push('/datasources');
    },
    
    async testConnection() {
      if (!this.datasource) return;
      
      this.connectionTesting = true;
      this.connectionStatus = null;
      
      try {
        const response = await datasourceService.testConnection(this.datasource.id);
        
        if (response.success) {
          this.connectionStatus = {
            type: 'success',
            message: '连接测试成功'
          };
          // 更新数据源状态
          this.datasource.status = 'active';
        } else {
          this.connectionStatus = {
            type: 'error',
            message: response.error?.message || '连接测试失败'
          };
          // 更新数据源状态
          this.datasource.status = 'inactive';
        }
      } catch (err) {
        console.error('连接测试失败:', err);
        this.connectionStatus = {
          type: 'error',
          message: '连接测试失败，请稍后重试'
        };
      } finally {
        this.connectionTesting = false;
        
        // 3秒后清除状态消息
        setTimeout(() => {
          this.connectionStatus = null;
        }, 3000);
      }
    },
    
    editDatasource() {
      if (!this.datasource) return;
      
      // 初始化编辑表单
      this.editForm = {
        name: this.datasource.name,
        host: this.datasource.host,
        port: this.datasource.port,
        database: this.datasource.database,
        username: this.datasource.username,
        password: '' // 密码默认为空
      };
      
      this.showEditDialog = true;
    },
    
    closeEditDialog() {
      this.showEditDialog = false;
      this.editForm = {};
    },
    
    async updateDatasource() {
      this.updating = true;
      
      try {
        const response = await datasourceService.updateDatasource(this.datasource.id, this.editForm);
        
        if (response.success) {
          this.datasource = response.data;
          this.showEditDialog = false;
          alert('数据源更新成功');
        } else {
          alert(response.error?.message || '更新失败');
        }
      } catch (err) {
        console.error('更新数据源失败:', err);
        alert('更新失败，请稍后重试');
      } finally {
        this.updating = false;
      }
    },
    
    async deleteDatasource() {
      if (!this.datasource || !confirm('确定要删除此数据源吗？此操作不可撤销。')) {
        return;
      }
      
      try {
        const response = await datasourceService.deleteDatasource(this.datasource.id);
        
        if (response.success) {
          alert('数据源删除成功');
          this.$router.push('/datasources');
        } else {
          alert(response.error?.message || '删除失败');
        }
      } catch (err) {
        console.error('删除数据源失败:', err);
        alert('删除失败，请稍后重试');
      }
    },
    
    // 触发元数据扫描
    async startMetadataScan() {
      if (!this.datasource || this.scanning) return;
      
      this.scanning = true;
      this.scanTaskStatus = null;
      this.scanTaskProgress = 0;
      
      try {
        const response = await datasourceService.scanMetadata(this.datasource.id);
        
        if (response.success) {
          this.scanTaskId = response.data?.task_id || response.data?.id;
          this.connectionStatus = {
            type: 'success',
            message: '元数据扫描已开始'
          };
          
          // 开始轮询任务状态
          this.pollScanTaskStatus();
        } else {
          this.connectionStatus = {
            type: 'error',
            message: response.error?.message || '启动元数据扫描失败'
          };
        }
      } catch (err) {
        console.error('元数据扫描失败:', err);
        this.connectionStatus = {
          type: 'error',
          message: '启动元数据扫描失败，请稍后重试'
        };
      } finally {
        this.scanning = false;
        
        // 3秒后清除状态消息
        setTimeout(() => {
          this.connectionStatus = null;
        }, 3000);
      }
    },
    
    // 轮询扫描任务状态
    async pollScanTaskStatus() {
      if (!this.scanTaskId) return;
      
      try {
        const response = await datasourceService.getMetadataScanTask(this.scanTaskId);
        
        if (response.success) {
          this.scanTaskStatus = response.data;
          this.scanTaskProgress = response.data?.progress || 0;
          
          // 如果任务未完成，继续轮询
          if (this.scanTaskStatus?.status === 'running') {
            setTimeout(() => this.pollScanTaskStatus(), 1000);
          } else if (this.scanTaskStatus?.status === 'completed') {
            // 任务完成后刷新表列表
            setTimeout(() => {
              this.refreshTables();
              // 刷新选中表的元数据
              if (this.selectedTable) {
                this.refreshMetadata();
              }
            }, 500);
          }
        }
      } catch (err) {
        console.error('获取扫描任务状态失败:', err);
      }
    },
    
    // 刷新表列表
    refreshTables() {
      // 增加refreshSignal值，通知子组件刷新表列表
      this.refreshSignal++;
    },
    
    // 刷新元数据
    refreshMetadata() {
      // 刷新元数据查看器
      this.metadataRefreshKey++;
      
      // 显示更新提示
      this.tableMetadataUpdated = true;
      setTimeout(() => {
        this.tableMetadataUpdated = false;
      }, 3000);
    },
    
    // 获取扫描状态标签
    getScanStatusLabel(status) {
      const statuses = {
        'pending': '等待中',
        'running': '扫描中',
        'completed': '已完成',
        'failed': '失败'
      };
      return statuses[status] || status;
    },
    
    onTableSelected(tableName) {
      this.selectedTable = tableName;
    },
    
    getDatabaseTypeLabel(type) {
      const types = {
        'mysql': 'MySQL',
        'postgresql': 'PostgreSQL',
        'oracle': 'Oracle',
        'mssql': 'SQL Server',
        'sqlite': 'SQLite',
        'other': '其他'
      };
      return types[type] || type;
    },
    
    getStatusLabel(status) {
      const statuses = {
        'active': '活跃',
        'inactive': '非活跃',
        'error': '错误'
      };
      return statuses[status] || status;
    },
    
    formatDate(dateString) {
      if (!dateString) return '';
      const date = new Date(dateString);
      return date.toLocaleString();
    }
  }
};
</script>

<style scoped>
.datasource-detail {
  padding: 20px;
  max-width: 1400px;
  margin: 0 auto;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 30px;
  padding-bottom: 15px;
  border-bottom: 2px solid #e9ecef;
}

.header-left h1 {
  margin: 0;
  display: flex;
  align-items: center;
  gap: 10px;
}

.back-link {
  cursor: pointer;
  font-size: 1.5rem;
  color: #6c757d;
  transition: color 0.2s ease;
}

.back-link:hover {
  color: #007bff;
}

.header-right {
  display: flex;
  gap: 10px;
}

.loading-container, .error-container, .not-found {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 60px 20px;
  text-align: center;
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

.error-container {
  color: #dc3545;
  background-color: #f8d7da;
  border: 1px solid #f5c6cb;
  border-radius: 8px;
  margin: 20px 0;
}

.datasource-content {
  display: flex;
  flex-direction: column;
  gap: 25px;
}

.datasource-info {
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  padding: 20px;
}

.info-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding-bottom: 10px;
  border-bottom: 1px solid #e9ecef;
}

.info-header h2 {
  margin: 0;
  color: #333;
  font-size: 1.5rem;
}

.info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
  gap: 15px;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.info-item label {
  font-size: 0.875rem;
  font-weight: 500;
  color: #6c757d;
}

.info-item span {
  font-size: 1rem;
  color: #333;
}

.status-badge {
  display: inline-block;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 0.875rem;
  font-weight: 500;
}

.status-badge.active {
  background-color: #d4edda;
  color: #155724;
}

.status-badge.inactive {
  background-color: #fff3cd;
  color: #856404;
}

.status-badge.error {
  background-color: #f8d7da;
  color: #721c24;
}

.datasource-actions {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 15px;
  padding: 15px 20px;
  background-color: #f8f9fa;
  border-radius: 8px;
}

.connection-result {
  padding: 8px 12px;
  border-radius: 4px;
  font-size: 0.875rem;
}

.connection-result.success {
  background-color: #d4edda;
  color: #155724;
}

.connection-result.error {
  background-color: #f8d7da;
  color: #721c24;
}

.scan-status {
  display: flex;
  flex-direction: column;
  gap: 8px;
  flex: 1;
  min-width: 200px;
}

.scan-status-badge {
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 0.875rem;
  font-weight: 500;
}

.scan-status-badge.pending {
  background-color: #fff3cd;
  color: #856404;
}

.scan-status-badge.running {
  background-color: #cce5ff;
  color: #004085;
}

.scan-status-badge.completed {
  background-color: #d4edda;
  color: #155724;
}

.scan-status-badge.failed {
  background-color: #f8d7da;
  color: #721c24;
}

.scan-progress {
  display: flex;
  align-items: center;
  gap: 10px;
}

.progress-bar {
  flex: 1;
  height: 6px;
  background-color: #e9ecef;
  border-radius: 3px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background-color: #007bff;
  transition: width 0.3s ease;
}

.progress-text {
  font-size: 0.75rem;
  color: #6c757d;
  min-width: 35px;
  text-align: right;
}

.metadata-management {
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  padding: 20px;
}

.management-header {
  margin-bottom: 20px;
  padding-bottom: 10px;
  border-bottom: 1px solid #e9ecef;
}

.management-header h2 {
  margin: 0;
  color: #333;
  font-size: 1.5rem;
}

.management-content {
  display: grid;
  grid-template-columns: 350px 1fr;
  gap: 20px;
  min-height: 600px;
}

.table-browser-section {
  background-color: #f8f9fa;
  border-radius: 8px;
  overflow: hidden;
}

.metadata-viewer-section {
      background-color: #f8f9fa;
      border-radius: 8px;
      overflow: hidden;
      display: flex;
      flex-direction: column;
      gap: 20px;
    }
    
    .viewer-container {
      background-color: #fff;
      border-radius: 8px;
      overflow: hidden;
      box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
    }
    
    .viewer-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      padding: 15px 20px;
      border-bottom: 1px solid #e9ecef;
      background-color: #f8f9fa;
    }
    
    .viewer-header h3 {
      margin: 0;
      font-size: 1.25rem;
    }
    
    .header-actions {
      display: flex;
      align-items: center;
    }
    
    .updated-indicator {
      background-color: #d4edda;
      color: #155724;
      padding: 5px 10px;
      border-radius: 4px;
      font-size: 0.85rem;
      font-weight: 500;
    }
    
    .mr-2 {
      margin-right: 8px;
    }
    
    .scan-history-container {
      background-color: #fff;
      border-radius: 8px;
      overflow: hidden;
      box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
      display: flex;
      flex-direction: column;
      flex: 1;
      min-height: 350px;
    }
    
    .scan-history-container h3 {
      margin: 0;
      padding: 15px 20px;
      border-bottom: 1px solid #e9ecef;
      background-color: #f8f9fa;
      font-size: 1.25rem;
    }

/* 对话框样式 */
.dialog-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.dialog-content {
  background-color: #fff;
  border-radius: 8px;
  width: 90%;
  max-width: 600px;
  max-height: 90vh;
  overflow-y: auto;
}

.dialog-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px;
  border-bottom: 1px solid #e9ecef;
}

.dialog-header h3 {
  margin: 0;
  color: #333;
}

.close-btn {
  background: none;
  border: none;
  font-size: 1.5rem;
  cursor: pointer;
  color: #6c757d;
}

.close-btn:hover {
  color: #333;
}

.dialog-body {
  padding: 20px;
}

.form-group {
  margin-bottom: 20px;
}

.form-group label {
  display: block;
  margin-bottom: 8px;
  font-weight: 500;
  color: #333;
}

.form-control {
  width: 100%;
  padding: 10px 12px;
  border: 1px solid #ced4da;
  border-radius: 4px;
  font-size: 1rem;
}

.form-control:focus {
  outline: none;
  border-color: #007bff;
  box-shadow: 0 0 0 0.2rem rgba(0, 123, 255, 0.25);
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 30px;
}

/* 响应式设计 */
@media (max-width: 992px) {
  .management-content {
    grid-template-columns: 1fr;
  }
  
  .info-grid {
    grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  }
}

@media (max-width: 768px) {
  .datasource-detail {
    padding: 10px;
  }
  
  .page-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 15px;
  }
  
  .header-left h1 {
    font-size: 1.3rem;
  }
  
  .info-grid {
    grid-template-columns: 1fr;
  }
  
  .datasource-actions {
    flex-direction: column;
    align-items: stretch;
  }
  
  .connection-result {
    text-align: center;
  }
}
</style>