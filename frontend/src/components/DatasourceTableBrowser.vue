<template>
  <div class="datasource-table-browser">
    <div v-if="loading" class="loading">
      <div class="spinner"></div>
      <p>加载表列表中...</p>
    </div>
    
    <div v-else-if="error" class="error-message">
      <p>{{ error }}</p>
      <button class="btn btn-secondary" @click="refreshTables">重试</button>
    </div>
    
    <div v-else-if="!datasourceId" class="empty-state">
      <p>请选择一个数据源</p>
    </div>
    
    <div v-else class="table-browser-content">
      <div class="browser-header">
        <h3>表列表</h3>
        <button class="btn btn-sm btn-primary" @click="refreshTables">刷新</button>
      </div>
      
      <div class="search-container">
        <input 
          type="text" 
          v-model="searchQuery" 
          placeholder="搜索表名..." 
          class="form-control search-input"
        >
      </div>
      
      <div class="tables-list">
        <div 
          v-for="table in filteredTables" 
          :key="table.name"
          class="table-item"
          :class="{ active: selectedTable === table.name }"
          @click="selectTable(table)"
        >
          <div class="table-name">
            <span class="table-icon">📋</span>
            {{ table.name }}
          </div>
          <div class="table-info">
            <span v-if="table.engine" class="engine">{{ table.engine }}</span>
            <span v-if="table.row_count !== undefined" class="row-count">{{ formatRowCount(table.row_count) }}</span>
          </div>
        </div>
      </div>
      
      <div v-if="filteredTables.length === 0" class="no-data">
        <p>{{ searchQuery ? '未找到匹配的表' : '数据源中没有表' }}</p>
      </div>
    </div>
  </div>
</template>

<script>
import datasourceService from '@/api/datasource';

export default {
  name: 'DatasourceTableBrowser',
  props: {
    datasourceId: {
      type: Number,
      default: null
    },
    refreshSignal: {
      type: Number,
      default: 0
    }
  },
  watch: {
    // 监听刷新信号变化
    refreshSignal() {
      this.refreshTables();
    }
  },
  data() {
    return {
      loading: false,
      error: '',
      tables: [],
      searchQuery: '',
      selectedTable: ''
    };
  },
  computed: {
    filteredTables() {
      if (!this.searchQuery) {
        return this.tables;
      }
      
      const query = this.searchQuery.toLowerCase();
      return this.tables.filter(table => 
        table.name.toLowerCase().includes(query)
      );
    }
  },
  watch: {
    datasourceId: {
      handler() {
        this.searchQuery = '';
        this.selectedTable = '';
        this.$emit('table-selected', '');
        if (this.datasourceId) {
          this.fetchTables();
        } else {
          this.tables = [];
          this.error = '';
        }
      },
      immediate: true
    }
  },
  methods: {
    async fetchTables() {
      if (!this.datasourceId) return;
      
      this.loading = true;
      this.error = '';
      
      try {
        const response = await datasourceService.getTables(this.datasourceId);
        
        if (response.success) {
          this.tables = response.data || [];
          // 如果没有选中的表且有表列表，默认选择第一个
          if (!this.selectedTable && this.tables.length > 0) {
            this.selectTable(this.tables[0]);
          }
        } else {
          this.error = response.error?.message || '获取表列表失败';
        }
      } catch (err) {
        console.error('获取表列表失败:', err);
        this.error = '获取表列表失败，请稍后重试';
      } finally {
        this.loading = false;
      }
    },
    
    refreshTables() {
      this.fetchTables();
    },
    
    selectTable(table) {
      this.selectedTable = table.name;
      this.$emit('table-selected', table.name);
    },
    
    formatRowCount(count) {
      if (count === undefined) return '';
      if (count < 1000) return `${count} 行`;
      if (count < 10000) return `${(count / 1000).toFixed(1)}k 行`;
      return `${Math.floor(count / 1000)}k 行`;
    }
  }
};
</script>

<style scoped>
.datasource-table-browser {
  height: 100%;
  display: flex;
  flex-direction: column;
  background-color: #f8f9fa;
  border-right: 1px solid #dee2e6;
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

.table-browser-content {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.browser-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px 20px;
  border-bottom: 1px solid #dee2e6;
  background-color: #fff;
}

.browser-header h3 {
  margin: 0;
  color: #333;
  font-size: 1.25rem;
}

.search-container {
  padding: 15px 20px;
  background-color: #fff;
  border-bottom: 1px solid #dee2e6;
}

.search-input {
  width: 100%;
  padding: 8px 12px;
  border: 1px solid #ced4da;
  border-radius: 4px;
  font-size: 0.875rem;
  transition: border-color 0.15s ease-in-out, box-shadow 0.15s ease-in-out;
}

.search-input:focus {
  outline: none;
  border-color: #007bff;
  box-shadow: 0 0 0 0.2rem rgba(0, 123, 255, 0.25);
}

.tables-list {
  flex: 1;
  overflow-y: auto;
  padding: 10px;
}

.table-item {
  padding: 12px 15px;
  margin-bottom: 5px;
  background-color: #fff;
  border: 1px solid #dee2e6;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.2s ease;
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.table-item:hover {
  background-color: #e9ecef;
  border-color: #007bff;
  transform: translateX(3px);
}

.table-item.active {
  background-color: #007bff;
  color: #fff;
  border-color: #007bff;
}

.table-name {
  display: flex;
  align-items: center;
  font-weight: 500;
  font-size: 0.95rem;
  gap: 8px;
}

.table-icon {
  font-size: 1rem;
}

.table-info {
  display: flex;
  gap: 10px;
  font-size: 0.75rem;
  opacity: 0.8;
}

.table-info .engine {
  padding: 2px 6px;
  background-color: #f8f9fa;
  border-radius: 3px;
  color: #495057;
}

.table-item.active .table-info .engine {
  background-color: rgba(255, 255, 255, 0.2);
  color: #fff;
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

/* 响应式设计 */
@media (max-width: 768px) {
  .browser-header {
    padding: 10px 15px;
  }
  
  .browser-header h3 {
    font-size: 1.1rem;
  }
  
  .search-container {
    padding: 10px 15px;
  }
  
  .tables-list {
    padding: 5px;
  }
  
  .table-item {
    padding: 10px 12px;
  }
}
</style>