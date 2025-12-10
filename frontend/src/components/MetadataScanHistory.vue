<template>
  <div class="metadata-scan-history">
    <div class="history-header">
      <h3>元数据扫描历史</h3>
      <button class="btn btn-sm btn-primary" @click="refreshHistory" :disabled="loading">
        {{ loading ? '加载中...' : '刷新' }}
      </button>
    </div>
    
    <div v-if="loading" class="loading">
      <div class="spinner"></div>
      <p>加载扫描历史...</p>
    </div>
    
    <div v-else-if="error" class="error-message">
      <p>{{ error }}</p>
      <button class="btn btn-secondary" @click="refreshHistory">重试</button>
    </div>
    
    <div v-else-if="!datasourceId" class="empty-state">
      <p>请选择一个数据源</p>
    </div>
    
    <div v-else class="history-content">
      <div v-if="scanTasks.length === 0" class="no-data">
        <p>暂无扫描记录</p>
      </div>
      
      <div class="scan-tasks-list">
        <div 
          v-for="task in scanTasks" 
          :key="task.id"
          class="scan-task-item"
          :class="['task-status', task.status]"
          @click="selectedTaskId === task.id ? selectedTaskId = null : selectedTaskId = task.id"
        >
          <div class="task-header">
            <div class="task-info">
              <span class="task-id">任务ID: {{ task.id }}</span>
              <span class="task-datetime">{{ formatDateTime(task.created_at) }}</span>
            </div>
            <span class="task-status-badge" :class="task.status">
              {{ getStatusLabel(task.status) }}
            </span>
          </div>
          
          <div class="task-summary">
            <div class="summary-item">
              <span class="label">数据源:</span>
              <span class="value">{{ task.datasource_name || '未知' }}</span>
            </div>
            <div class="summary-item">
              <span class="label">完成时间:</span>
              <span class="value">{{ task.updated_at ? formatDateTime(task.updated_at) : '-' }}</span>
            </div>
            <div class="summary-item">
              <span class="label">扫描表数:</span>
              <span class="value">{{ task.scanned_tables || 0 }}</span>
            </div>
            <div class="summary-item">
              <span class="label">耗时:</span>
              <span class="value">{{ calculateDuration(task.created_at, task.updated_at) }}</span>
            </div>
          </div>
          
          <!-- 任务详情展开区域 -->
          <transition name="slide">
            <div v-if="selectedTaskId === task.id" class="task-details">
              <div class="details-section">
                <h4>详细信息</h4>
                <div class="detail-grid">
                  <div class="detail-item">
                    <span class="label">任务ID:</span>
                    <span class="value">{{ task.id }}</span>
                  </div>
                  <div class="detail-item">
                    <span class="label">状态:</span>
                    <span class="value status" :class="task.status">{{ getStatusLabel(task.status) }}</span>
                  </div>
                  <div class="detail-item">
                    <span class="label">开始时间:</span>
                    <span class="value">{{ formatDateTime(task.created_at) }}</span>
                  </div>
                  <div class="detail-item">
                    <span class="label">完成时间:</span>
                    <span class="value">{{ task.updated_at ? formatDateTime(task.updated_at) : '-' }}</span>
                  </div>
                  <div class="detail-item">
                    <span class="label">数据源ID:</span>
                    <span class="value">{{ task.datasource_id }}</span>
                  </div>
                  <div class="detail-item">
                    <span class="label">数据源名称:</span>
                    <span class="value">{{ task.datasource_name || '未知' }}</span>
                  </div>
                  <div class="detail-item">
                    <span class="label">扫描表数:</span>
                    <span class="value">{{ task.scanned_tables || 0 }}</span>
                  </div>
                  <div class="detail-item">
                    <span class="label">扫描列数:</span>
                    <span class="value">{{ task.scanned_columns || 0 }}</span>
                  </div>
                  <div class="detail-item">
                    <span class="label">耗时:</span>
                    <span class="value">{{ calculateDuration(task.created_at, task.updated_at) }}</span>
                  </div>
                </div>
              </div>
              
              <!-- 错误信息展示 -->
              <div v-if="task.error_message" class="details-section error-section">
                <h4>错误信息</h4>
                <pre class="error-message-content">{{ task.error_message }}</pre>
              </div>
              
              <!-- 日志信息展示（如果有） -->
              <div v-if="task.logs && task.logs.length > 0" class="details-section logs-section">
                <h4>扫描日志</h4>
                <div class="logs-list">
                  <div v-for="(log, index) in task.logs" :key="index" class="log-item">
                    <span class="log-time">{{ formatTime(log.timestamp) }}</span>
                    <span class="log-content">{{ log.message }}</span>
                  </div>
                </div>
              </div>
            </div>
          </transition>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import datasourceService from '@/api/datasource';

export default {
  name: 'MetadataScanHistory',
  props: {
    datasourceId: {
      type: Number,
      default: null
    }
  },
  data() {
    return {
      loading: false,
      error: '',
      scanTasks: [],
      selectedTaskId: null
    };
  },
  watch: {
    datasourceId: {
      handler() {
        this.selectedTaskId = null;
        if (this.datasourceId) {
          this.fetchScanHistory();
        } else {
          this.scanTasks = [];
          this.error = '';
        }
      },
      immediate: true
    }
  },
  methods: {
    async fetchScanHistory() {
      if (!this.datasourceId) return;
      
      this.loading = true;
      this.error = '';
      
      try {
        const response = await datasourceService.getDatasourceScanTasks(this.datasourceId);
        
        if (response.success) {
          this.scanTasks = response.data || [];
        } else {
          this.error = response.error?.message || '获取扫描历史失败';
        }
      } catch (err) {
        console.error('获取扫描历史失败:', err);
        this.error = '获取扫描历史失败，请稍后重试';
      } finally {
        this.loading = false;
      }
    },
    
    refreshHistory() {
      this.fetchScanHistory();
    },
    
    getStatusLabel(status) {
      const statuses = {
        'pending': '等待中',
        'running': '扫描中',
        'completed': '已完成',
        'failed': '失败'
      };
      return statuses[status] || status;
    },
    
    formatDateTime(dateString) {
      if (!dateString) return '-';
      try {
        const date = new Date(dateString);
        return date.toLocaleString('zh-CN', {
          year: 'numeric',
          month: '2-digit',
          day: '2-digit',
          hour: '2-digit',
          minute: '2-digit',
          second: '2-digit'
        });
      } catch {
        return dateString;
      }
    },
    
    formatTime(dateString) {
      if (!dateString) return '-';
      try {
        const date = new Date(dateString);
        return date.toLocaleTimeString('zh-CN', {
          hour: '2-digit',
          minute: '2-digit',
          second: '2-digit'
        });
      } catch {
        return dateString;
      }
    },
    
    calculateDuration(startTime, endTime) {
      if (!startTime) return '-';
      
      try {
        const start = new Date(startTime);
        const end = endTime ? new Date(endTime) : new Date();
        const durationMs = end - start;
        
        if (durationMs < 1000) {
          return '< 1秒';
        }
        
        const seconds = Math.floor(durationMs / 1000);
        const minutes = Math.floor(seconds / 60);
        const hours = Math.floor(minutes / 60);
        
        if (hours > 0) {
          return `${hours}小时${minutes % 60}分钟${seconds % 60}秒`;
        } else if (minutes > 0) {
          return `${minutes}分钟${seconds % 60}秒`;
        } else {
          return `${seconds}秒`;
        }
      } catch {
        return '-';
      }
    }
  }
};
</script>

<style scoped>
.metadata-scan-history {
  background-color: #f8f9fa;
  border-radius: 8px;
  overflow: hidden;
  height: 100%;
  display: flex;
  flex-direction: column;
}

.history-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px 20px;
  background-color: #fff;
  border-bottom: 1px solid #dee2e6;
}

.history-header h3 {
  margin: 0;
  color: #333;
  font-size: 1.25rem;
}

.loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 40px;
  color: #666;
  flex: 1;
}

.spinner {
  width: 30px;
  height: 30px;
  border: 3px solid #f3f3f3;
  border-top: 3px solid #007bff;
  border-radius: 50%;
  animation: spin 1s linear infinite;
  margin-bottom: 15px;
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
  margin: 15px;
}

.empty-state {
  padding: 40px;
  text-align: center;
  color: #666;
  flex: 1;
}

.no-data {
  padding: 40px;
  text-align: center;
  color: #666;
  background-color: #fff;
  border: 1px solid #dee2e6;
  border-radius: 4px;
  margin: 10px;
}

.history-content {
  flex: 1;
  overflow-y: auto;
  padding: 10px;
}

.scan-tasks-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.scan-task-item {
  background-color: #fff;
  border: 1px solid #dee2e6;
  border-radius: 8px;
  cursor: pointer;
  transition: all 0.2s ease;
  overflow: hidden;
}

.scan-task-item:hover {
  box-shadow: 0 4px 8px rgba(0, 0, 0, 0.1);
  border-color: #007bff;
}

.scan-task-item.task-status.pending {
  border-left: 4px solid #ffc107;
}

.scan-task-item.task-status.running {
  border-left: 4px solid #17a2b8;
}

.scan-task-item.task-status.completed {
  border-left: 4px solid #28a745;
}

.scan-task-item.task-status.failed {
  border-left: 4px solid #dc3545;
}

.task-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px 20px;
  border-bottom: 1px solid #f1f3f4;
}

.task-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.task-id {
  font-size: 0.9rem;
  font-weight: 500;
  color: #495057;
}

.task-datetime {
  font-size: 0.8rem;
  color: #6c757d;
}

.task-status-badge {
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 0.8rem;
  font-weight: 600;
}

.task-status-badge.pending {
  background-color: #fff3cd;
  color: #856404;
}

.task-status-badge.running {
  background-color: #d1ecf1;
  color: #0c5460;
}

.task-status-badge.completed {
  background-color: #d4edda;
  color: #155724;
}

.task-status-badge.failed {
  background-color: #f8d7da;
  color: #721c24;
}

.task-summary {
  padding: 10px 20px;
  display: flex;
  flex-wrap: wrap;
  gap: 15px;
}

.summary-item {
  display: flex;
  align-items: center;
  gap: 5px;
}

.summary-item .label {
  font-size: 0.8rem;
  color: #6c757d;
  font-weight: 500;
}

.summary-item .value {
  font-size: 0.8rem;
  color: #495057;
}

.task-details {
  background-color: #f8f9fa;
  padding: 0;
}

.details-section {
  padding: 20px;
  border-top: 1px solid #dee2e6;
}

.details-section h4 {
  margin-top: 0;
  margin-bottom: 15px;
  color: #495057;
  font-size: 1rem;
  font-weight: 600;
}

.detail-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
  gap: 12px;
}

.detail-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.detail-item .label {
  font-size: 0.75rem;
  color: #6c757d;
  font-weight: 500;
}

.detail-item .value {
  font-size: 0.85rem;
  color: #495057;
}

.detail-item .value.status {
  font-weight: 600;
}

.detail-item .value.status.pending {
  color: #856404;
}

.detail-item .value.status.running {
  color: #0c5460;
}

.detail-item .value.status.completed {
  color: #155724;
}

.detail-item .value.status.failed {
  color: #721c24;
}

.error-section {
  background-color: #f8d7da;
  border-top-color: #f5c6cb;
}

.error-section h4 {
  color: #721c24;
}

.error-message-content {
  background-color: #fff;
  border: 1px solid #f5c6cb;
  border-radius: 4px;
  padding: 15px;
  font-size: 0.85rem;
  color: #721c24;
  white-space: pre-wrap;
  word-break: break-word;
  max-height: 300px;
  overflow-y: auto;
  margin: 0;
}

.logs-section h4 {
  color: #495057;
}

.logs-list {
  background-color: #fff;
  border: 1px solid #dee2e6;
  border-radius: 4px;
  padding: 10px;
  max-height: 300px;
  overflow-y: auto;
}

.log-item {
  display: flex;
  gap: 10px;
  padding: 8px 12px;
  border-bottom: 1px solid #f1f3f4;
  font-size: 0.85rem;
}

.log-item:last-child {
  border-bottom: none;
}

.log-time {
  color: #6c757d;
  font-family: monospace;
  min-width: 80px;
}

.log-content {
  color: #495057;
  flex: 1;
}

/* 过渡动画 */
.slide-enter-active,
.slide-leave-active {
  transition: all 0.3s ease;
  overflow: hidden;
}

.slide-enter,
.slide-leave-to {
  opacity: 0;
  max-height: 0;
}

.slide-enter-to,
.slide-leave {
  opacity: 1;
  max-height: 1000px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .history-header {
    padding: 10px 15px;
    flex-direction: column;
    align-items: stretch;
    gap: 10px;
  }
  
  .history-header h3 {
    font-size: 1.1rem;
  }
  
  .task-header {
    padding: 10px 15px;
    flex-direction: column;
    align-items: stretch;
    gap: 10px;
  }
  
  .task-summary {
    padding: 10px 15px;
    gap: 10px;
  }
  
  .summary-item {
    flex-basis: 100%;
  }
  
  .details-section {
    padding: 15px;
  }
  
  .detail-grid {
    grid-template-columns: 1fr;
  }
}
</style>