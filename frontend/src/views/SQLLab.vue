<template>
  <div class="sql-lab-container">
    <div class="sql-lab-header">
      <h1>SQL Lab</h1>
      <div class="header-actions">
        <!-- 查询模式切换 -->
        <el-radio-group v-model="queryMode" size="large" style="margin-right: 20px;">
          <el-radio-button label="code">代码模式</el-radio-button>
          <el-radio-button label="visual">可视化模式</el-radio-button>
        </el-radio-group>
        
        <el-button type="primary" @click="executeQuery" :loading="isExecuting">
          <el-icon><Refresh /></el-icon>
          执行查询
        </el-button>
        
        <el-button type="warning" @click="testQuery" style="margin-left: 10px;">
          <el-icon><Refresh /></el-icon>
          测试查询
        </el-button>
        
        <el-button type="success" @click="showSaveQueryDialog" style="margin-left: 10px;">
          <el-icon><DocumentAdd /></el-icon>
          保存查询
        </el-button>
        
        <el-button type="info" @click="showLoadQueryDialog" style="margin-left: 10px;">
          <el-icon><FolderOpened /></el-icon>
          导入查询
        </el-button>
      </div>
    </div>

    <div class="sql-lab-content">
      <!-- 左侧面板：查询配置和编辑器 -->
      <div class="left-panel">
        <div class="query-config">
          <el-form :model="queryForm" label-position="top">
            <el-form-item label="选择数据源">
              <el-select v-model="queryForm.datasource_id" placeholder="请选择数据源" clearable>
                <el-option
                  v-for="datasource in datasources"
                  :key="datasource.id"
                  :label="datasource.name"
                  :value="datasource.id"
                />
              </el-select>
            </el-form-item>
          </el-form>
        </div>

        <!-- 代码模式 -->
        <div v-if="queryMode === 'code'" class="sql-editor-container">
          <el-input
            v-model="queryForm.sql"
            type="textarea"
            placeholder="输入SQL查询语句..."
            :rows="15"
            @keyup.ctrl.enter="executeQuery"
          />
        </div>

        <!-- 可视化模式 -->
        <div v-else class="visual-editor-container">
          <QueryBuilder 
            ref="queryBuilderRef"
            :datasource-id="queryForm.datasource_id" 
            @sql-generated="handleSQLGenerated" 
            @test-query="handleTestQuery"
          />
        </div>

        <!-- 历史记录 -->
        <div class="history-section">
          <h3>查询历史</h3>
          <el-scrollbar height="200px">
            <div
              v-for="history in queryHistory"
              :key="history.id"
              class="history-item"
              @click="loadHistoryQuery(history)"
            >
              <div class="history-sql">{{ history.sql }}</div>
              <div class="history-time">{{ formatTime(history.created_at) }}</div>
            </div>
          </el-scrollbar>
        </div>
      </div>

      <!-- 右侧面板：结果展示 -->
      <div class="right-panel">
        <div v-if="error" class="error-message">
          <el-alert
            title="查询错误"
            :message="error"
            type="error"
            show-icon
            closable
          />
        </div>

        <div v-else-if="results" class="results-container">
          <div class="results-header">
            <h3>查询结果</h3>
            <span class="result-stats">
              {{ results.length }} 行数据，耗时 {{ executionTime }}ms
            </span>
          </div>
          <el-table
            v-loading="loading"
            :data="results"
            style="width: 100%"
            height="600"
          >
            <el-table-column
              v-for="(column, index) in columns"
              :key="index"
              :prop="column"
              :label="column"
              show-overflow-tooltip
            />
          </el-table>
        </div>

        <div v-else class="empty-results">
          <el-empty description="执行SQL查询以查看结果" />
        </div>
      </div>
    </div>

    <!-- 保存查询对话框 -->
    <el-dialog
      v-model="saveQueryDialogVisible"
      title="保存查询"
      width="500px"
      center
    >
      <el-form :model="saveQueryForm" label-width="100px" :rules="saveQueryRules" ref="saveQueryRef">
        <el-form-item label="查询标题" prop="title">
          <el-input v-model="saveQueryForm.title" placeholder="请输入查询标题" />
        </el-form-item>
        <el-form-item label="查询描述" prop="description">
          <el-input
            v-model="saveQueryForm.description"
            type="textarea"
            placeholder="请输入查询描述（可选）"
            :rows="3"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="saveQueryDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="saveQuery" :loading="saving">保存</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 导入查询对话框 -->
    <el-dialog
      v-model="loadQueryDialogVisible"
      title="导入查询"
      width="800px"
      center
    >
      <div class="load-query-content">
        <el-input
          v-model="loadQuerySearch"
          placeholder="搜索查询标题..."
          prefix-icon="Search"
          style="margin-bottom: 20px;"
        />
        
        <el-table
          v-loading="loadingSavedQueries"
          :data="filteredSavedQueries"
          style="width: 100%"
          border
          stripe
        >
          <el-table-column
            prop="id"
            label="ID"
            width="80"
            align="center"
          />
          <el-table-column
            prop="title"
            label="标题"
            min-width="200"
          />
          <el-table-column
            prop="description"
            label="描述"
            min-width="300"
          >
            <template #default="scope">
              <div class="description-text">{{ scope.row.description || '-' }}</div>
            </template>
          </el-table-column>
          <el-table-column
            prop="datasource_id"
            label="数据源ID"
            width="120"
            align="center"
          />
          <el-table-column
            prop="updated_at"
            label="更新时间"
            width="180"
            align="center"
          >
            <template #default="scope">
              {{ formatTime(scope.row.updated_at) }}
            </template>
          </el-table-column>
          <el-table-column
            label="操作"
            width="100"
            align="center"
          >
            <template #default="scope">
              <el-button
                type="primary"
                size="small"
                @click="loadSavedQuery(scope.row)"
              >
                导入
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="loadQueryDialogVisible = false">关闭</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { ElMessage } from 'element-plus';
import { Refresh, DocumentAdd, FolderOpened } from '@element-plus/icons-vue';
import { executeSQL, getSQLHistory, createDataQuery, updateDataQuery, getDataQueries, getDataQuery } from '@/api/sql-lab';
import datasourceService from '@/api/datasource';
import QueryBuilder from '@/components/QueryBuilder.vue';

// 响应式数据
const queryForm = reactive({
  datasource_id: '',
  sql: ''
});

// 路由相关
const router = useRouter();
const route = useRoute();

const queryMode = ref('visual'); // 'code' | 'visual' (默认可视化模式)
const datasources = ref([]);
const queryHistory = ref([]);
const results = ref(null);
const columns = ref([]);
const error = ref('');
const isExecuting = ref(false);
const loading = ref(false);
const executionTime = ref(0);

// 保存查询相关
const saveQueryDialogVisible = ref(false);
const saveQueryForm = reactive({
  title: '',
  description: ''
});
const saveQueryRef = ref(null);
const saving = ref(false);
const saveQueryRules = {
  title: [
    { required: true, message: '请输入查询标题', trigger: 'blur' },
    { min: 1, max: 255, message: '标题长度在 1 到 255 个字符', trigger: 'blur' }
  ]
};

// 导入查询相关
const loadQueryDialogVisible = ref(false);
const loadQuerySearch = ref('');
const savedQueries = ref([]);
const loadingSavedQueries = ref(false);

// 过滤后的保存查询
const filteredSavedQueries = computed(() => {
  if (!loadQuerySearch.value) {
    return savedQueries.value;
  }
  return savedQueries.value.filter(query => 
    query.title.toLowerCase().includes(loadQuerySearch.value.toLowerCase())
  );
});

// 处理可视化查询生成的SQL
const handleSQLGenerated = (sql) => {
  queryForm.sql = sql;
};

// 处理测试查询
const handleTestQuery = (testData) => {
  // 更新SQL
  queryForm.sql = testData.sql;
  // 执行查询
  executeQuery();
};

// 测试查询函数
const testQuery = async () => {
  // 测试查询与执行查询功能相同，直接调用executeQuery
  executeQuery();
};

// 可视化查询构建器的引用
const queryBuilderRef = ref(null);

// 加载数据源列表
const loadDatasources = async () => {
  try {
    const response = await datasourceService.listDatasources();
    if (response.success) {
      datasources.value = response.data;
      // 默认选择第一个数据源
      if (datasources.value.length > 0) {
        queryForm.datasource_id = datasources.value[0].id;
      }
    }
  } catch (err) {
    ElMessage.error('加载数据源失败');
  }
};

// 加载查询历史
const loadQueryHistory = async () => {
  try {
    const response = await getSQLHistory();
    if (response.success) {
      queryHistory.value = response.data || [];
    }
  } catch (err) {
    console.error('加载查询历史失败', err);
  }
};

// 执行SQL查询
const executeQuery = async () => {
  if (!queryForm.datasource_id) {
    ElMessage.warning('请选择数据源');
    return;
  }

  isExecuting.value = true;
  const startTime = Date.now();
  error.value = '';
  results.value = null;
  columns.value = [];

  try {
    let requestData;
    
    if (queryMode.value === 'visual' && queryBuilderRef.value) {
      // 可视化模式：获取结构化查询参数
      const queryParams = queryBuilderRef.value.getQueryParams();
      requestData = {
        datasource_id: queryForm.datasource_id,
        query_params: queryParams
      };
    } else {
      // 代码模式：仅用于预览检查，不执行
      ElMessage.warning('代码模式仅用于预览检查，执行查询请切换到可视化模式');
      isExecuting.value = false;
      return;
    }

    const response = await executeSQL(requestData);

    executionTime.value = Date.now() - startTime;

    if (response.success) {
      results.value = response.data || [];
      // 提取列名
      if (results.value.length > 0) {
        columns.value = Object.keys(results.value[0]);
      } else {
        columns.value = [];
      }
      ElMessage.success('查询成功');
      // 重新加载历史
      loadQueryHistory();
    } else {
      error.value = response.error?.message || '查询失败';
      ElMessage.error('查询失败');
    }
  } catch (err) {
    executionTime.value = Date.now() - startTime;
    error.value = err.message || '网络错误，请稍后重试';
    ElMessage.error('查询失败：网络错误');
  } finally {
    isExecuting.value = false;
  }
};

// 加载历史查询
const loadHistoryQuery = (history) => {
  queryForm.sql = history.sql;
  const datasource = datasources.value.find(d => d.id === history.datasource_id);
  if (datasource) {
    queryForm.datasource_id = datasource.id;
  }
};

// 显示保存查询对话框
const showSaveQueryDialog = () => {
  saveQueryDialogVisible.value = true;
};

// 保存查询
const saveQuery = async () => {
  // 表单验证
  if (!saveQueryRef.value) return;
  await saveQueryRef.value.validate(async (valid) => {
    if (valid) {
      saving.value = true;
      try {
        // 获取查询参数
        let queryParams;
        if (queryMode.value === 'visual' && queryBuilderRef.value) {
          queryParams = queryBuilderRef.value.getQueryParams();
        } else {
          ElMessage.warning('请切换到可视化模式构建查询后再保存');
          saving.value = false;
          return;
        }

        // 确保有数据源
        if (!queryForm.datasource_id) {
          ElMessage.warning('请选择数据源');
          saving.value = false;
          return;
        }

        // 获取URL参数中的dataQueryId
        const { dataQueryId } = route.query;
        
        let response;
        let savedQueryId;
        if (dataQueryId) {
          // 更新已有查询
          response = await updateDataQuery(dataQueryId, {
            datasource_id: queryForm.datasource_id,
            title: saveQueryForm.title,
            description: saveQueryForm.description,
            query_params: queryParams
          });
          savedQueryId = dataQueryId;
        } else {
          // 创建新查询
          response = await createDataQuery({
            datasource_id: queryForm.datasource_id,
            title: saveQueryForm.title,
            description: saveQueryForm.description,
            query_params: queryParams
          });
          savedQueryId = response.data.id;
        }

        if (response.success) {
          // 保存查询配置
          const { createQueryConfig, updateQueryConfig, getQueryConfig } = await import('@/api/sql-lab');
          
          // 准备查询配置数据
          const queryConfigData = {
            query_params: queryParams
          };
          
          try {
            // 先检查是否已有查询配置
            const existingConfigResponse = await getQueryConfig(savedQueryId);
            if (existingConfigResponse.success) {
              // 更新已有查询配置
              await updateQueryConfig(savedQueryId, queryConfigData);
            } else {
              // 创建新查询配置
              await createQueryConfig(savedQueryId, queryConfigData);
            }
          } catch (configError) {
            // 如果获取查询配置失败（可能不存在），尝试创建
            await createQueryConfig(savedQueryId, queryConfigData);
          }
          
          ElMessage.success(dataQueryId ? '查询更新成功' : '查询保存成功');
          saveQueryDialogVisible.value = false;
          
          // 重置表单
          resetSaveQueryForm();
          
          // 如果是从DataQueries页面跳转过来的，更新成功后返回原页面
          if (dataQueryId) {
            router.push('/data-queries');
          }
        } else {
          ElMessage.error(response.error?.message || '保存查询失败');
        }
      } catch (err) {
        console.error('保存查询错误:', err);
        ElMessage.error('网络错误，请稍后重试');
      } finally {
        saving.value = false;
      }
    }
  });
};

// 重置保存查询表单
const resetSaveQueryForm = () => {
  saveQueryForm.title = '';
  saveQueryForm.description = '';
  if (saveQueryRef.value) {
    saveQueryRef.value.resetFields();
  }
};

// 显示导入查询对话框
const showLoadQueryDialog = async () => {
  await loadSavedQueriesList();
  loadQueryDialogVisible.value = true;
};

// 加载数据查询列表
const loadSavedQueriesList = async () => {
  loadingSavedQueries.value = true;
  try {
    const response = await getDataQueries();
    if (response.success) {
      savedQueries.value = response.data || [];
    } else {
      ElMessage.error(response.error?.message || '加载数据查询失败');
    }
  } catch (err) {
    ElMessage.error('网络错误，请稍后重试');
  } finally {
    loadingSavedQueries.value = false;
  }
};

// 导入数据查询
const loadSavedQuery = (query) => {
  // 设置数据源
  queryForm.datasource_id = query.datasource_id;
  
  // 在可视化模式下加载查询参数
  if (queryMode.value === 'visual' && queryBuilderRef.value) {
    queryBuilderRef.value.loadQueryParams(query.query_params);
  } else {
    // 代码模式下仅显示SQL
    ElMessage.warning('导入的数据查询将在可视化模式下显示，正在切换...');
    queryMode.value = 'visual';
    // 延迟一下，确保模式切换完成
    setTimeout(() => {
      if (queryBuilderRef.value) {
        queryBuilderRef.value.loadQueryParams(query.query_params);
      }
    }, 100);
  }
  
  ElMessage.success('查询导入成功');
  loadQueryDialogVisible.value = false;
};

// 格式化时间
const formatTime = (timestamp) => {
  if (!timestamp) return '';
  const date = new Date(timestamp);
  return date.toLocaleString();
};

// 组件挂载时加载数据
onMounted(async () => {
  await loadDatasources();
  loadQueryHistory();
  
  // 检查URL参数，处理从DataQueries页面跳转过来的情况
  const { mode, dataQueryId, datasource_id } = route.query;
  
  if (mode === 'visual') {
    queryMode.value = 'visual';
    
    // 如果有datasource_id参数，设置数据源
    if (datasource_id) {
      queryForm.datasource_id = datasource_id;
      
      // 如果有dataQueryId参数，加载查询参数
      if (dataQueryId) {
        // 延迟加载，确保QueryBuilder组件已经初始化
        setTimeout(() => {
          loadDataQuery(dataQueryId);
        }, 500);
      }
    }
  }
});

// 加载指定ID的数据查询
const loadDataQuery = async (queryId) => {
  try {
    const response = await getDataQuery(queryId);
    if (response.success) {
      const queryData = response.data;
      
      // 设置表单数据
      queryForm.datasource_id = queryData.datasource_id;
      
      // 设置保存查询的表单数据
      saveQueryForm.title = queryData.title;
      saveQueryForm.description = queryData.description;
      
      // 在可视化模式下加载查询参数
      if (queryMode.value === 'visual' && queryBuilderRef.value) {
        // 确保查询构建器已经初始化
        if (queryBuilderRef.value.loadQueryParams) {
          queryBuilderRef.value.loadQueryParams(queryData.query_params);
        } else {
          // 如果构建器还没准备好，延迟重试
          setTimeout(() => {
            if (queryBuilderRef.value?.loadQueryParams) {
              queryBuilderRef.value.loadQueryParams(queryData.query_params);
              ElMessage.success('查询参数加载成功');
            } else {
              ElMessage.error('查询构建器初始化失败');
            }
          }, 1500);
        }
      }
    } else {
      ElMessage.error(response.error?.message || '加载查询参数失败');
    }
  } catch (err) {
    ElMessage.error('网络错误，请稍后重试');
  }
};

// 监听数据源变化，确保QueryBuilder能正确加载表和字段
watch(() => queryForm.datasource_id, (newId) => {
  if (newId && route.query.dataQueryId) {
    // 如果数据源变化且有查询ID，重新加载查询参数
    loadDataQuery(route.query.dataQueryId);
  }
});
</script>

<style scoped>
.sql-lab-container {
  height: calc(100vh - 60px);
  display: flex;
  flex-direction: column;
  padding: 20px;
}

.sql-lab-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.header-actions {
  display: flex;
  align-items: center;
}

.visual-editor-container {
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  flex: 1;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.sql-lab-header h1 {
  margin: 0;
  font-size: 24px;
  color: #303133;
}

.sql-lab-content {
  display: flex;
  flex: 1;
  gap: 20px;
  overflow: hidden;
}

.left-panel {
  width: 45%;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.right-panel {
  width: 55%;
  display: flex;
  flex-direction: column;
}

.query-config {
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.sql-editor-container {
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  flex: 1;
  display: flex;
  flex-direction: column;
}

.sql-editor-container .el-textarea {
  flex: 1;
}

.history-section {
  background: #fff;
  padding: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  max-height: 300px;
}

.history-section h3 {
  margin: 0 0 15px 0;
  font-size: 16px;
  color: #303133;
}

.history-item {
  padding: 10px;
  margin-bottom: 10px;
  background: #f5f7fa;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.3s;
}

.history-item:hover {
  background: #ecf5ff;
}

.history-sql {
  font-size: 14px;
  color: #606266;
  margin-bottom: 5px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.history-time {
  font-size: 12px;
  color: #909399;
}

.results-container {
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  overflow: hidden;
  flex: 1;
  display: flex;
  flex-direction: column;
}

.results-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px;
  border-bottom: 1px solid #ebeef5;
}

.results-header h3 {
  margin: 0;
  font-size: 18px;
  color: #303133;
}

.result-stats {
  font-size: 14px;
  color: #909399;
}

.error-message {
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  padding: 20px;
}

.description-text {
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.load-query-content {
  max-height: 500px;
  overflow-y: auto;
}

.empty-results {
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 1;
}
</style>