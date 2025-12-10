<template>
  <div class="saved-queries-container">
    <div class="saved-queries-header">
      <h1>保存的查询</h1>
      <div class="header-actions">
        <el-button type="primary" @click="refreshQueries" :loading="loading">
          <el-icon><Refresh /></el-icon>
          刷新列表
        </el-button>
      </div>
    </div>

    <div class="saved-queries-content">
      <!-- 查询列表 -->
      <div class="queries-table">
        <el-table
          v-loading="loading"
          :data="savedQueries"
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
          >
            <template #default="scope">
              <el-link type="primary" @click="showQueryDetails(scope.row)">
                {{ scope.row.title }}
              </el-link>
            </template>
          </el-table-column>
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
            prop="created_at"
            label="创建时间"
            width="180"
            align="center"
          >
            <template #default="scope">
              {{ formatTime(scope.row.created_at) }}
            </template>
          </el-table-column>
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
            width="200"
            align="center"
          >
            <template #default="scope">
              <el-button
                type="primary"
                size="small"
                @click="editQuery(scope.row)"
                style="margin-right: 5px"
              >
                <el-icon><Edit /></el-icon>
                编辑
              </el-button>
              <el-button
                type="danger"
                size="small"
                @click="deleteQuery(scope.row)"
              >
                <el-icon><Delete /></el-icon>
                删除
              </el-button>
            </template>
          </el-table-column>
        </el-table>

        <!-- 空状态 -->
        <div v-if="!loading && savedQueries.length === 0" class="empty-state">
          <el-empty description="暂无保存的查询" />
        </div>
      </div>
    </div>

    <!-- 查询详情对话框 -->
    <el-dialog
      v-model="queryDetailDialogVisible"
      title="查询详情"
      width="80%"
      center
    >
      <div class="query-detail-content">
        <el-descriptions :column="1" border>
          <el-descriptions-item label="标题">{{ selectedQuery.title }}</el-descriptions-item>
          <el-descriptions-item label="描述">{{ selectedQuery.description || '-' }}</el-descriptions-item>
          <el-descriptions-item label="数据源ID">{{ selectedQuery.datasource_id }}</el-descriptions-item>
          <el-descriptions-item label="查询参数">
            <pre class="query-params-pre">{{ JSON.stringify(selectedQuery.query_params, null, 2) }}</pre>
          </el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ formatTime(selectedQuery.created_at) }}</el-descriptions-item>
          <el-descriptions-item label="更新时间">{{ formatTime(selectedQuery.updated_at) }}</el-descriptions-item>
        </el-descriptions>
      </div>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="queryDetailDialogVisible = false">关闭</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 编辑查询对话框 -->
    <el-dialog
      v-model="editDialogVisible"
      :title="isEditMode ? '编辑查询' : '创建查询'"
      width="60%"
      center
    >
      <el-form :model="editForm" label-width="100px" :rules="editFormRules" ref="editFormRef">
        <el-form-item label="选择数据源" prop="datasource_id">
          <el-select v-model="editForm.datasource_id" placeholder="请选择数据源" style="width: 100%">
            <el-option
              v-for="datasource in datasources"
              :key="datasource.id"
              :label="datasource.name"
              :value="datasource.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="查询标题" prop="title">
          <el-input v-model="editForm.title" placeholder="请输入查询标题" />
        </el-form-item>
        <el-form-item label="查询描述" prop="description">
          <el-input
            v-model="editForm.description"
            type="textarea"
            placeholder="请输入查询描述（可选）"
            :rows="3"
          />
        </el-form-item>
        <el-form-item label="查询参数">
          <el-input
            v-model="queryParamsJson"
            type="textarea"
            placeholder="请输入JSON格式的查询参数"
            :rows="10"
            @input="validateQueryParams"
          />
          <div v-if="queryParamsError" class="query-params-error">{{ queryParamsError }}</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="dialog-footer">
          <el-button @click="editDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="saveQuery" :loading="saving">保存</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue';
import { useRouter } from 'vue-router';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Refresh, Edit, Delete } from '@element-plus/icons-vue';
import { 
  getSavedQueries, 
  getSavedQuery, 
  updateSavedQuery, 
  deleteSavedQuery 
} from '@/api/sql-lab';
import datasourceService from '@/api/datasource';

// 响应式数据
const loading = ref(false);
const saving = ref(false);
const savedQueries = ref([]);
const datasources = ref([]);

// 对话框状态
const queryDetailDialogVisible = ref(false);
const editDialogVisible = ref(false);

// 选中的查询
const selectedQuery = ref({});

// 编辑表单
const editForm = reactive({
  id: null,
  datasource_id: '',
  title: '',
  description: '',
  query_params: {}
});

const queryParamsJson = ref('');
const queryParamsError = ref('');
const isEditMode = computed(() => !!editForm.id);

// 表单验证规则
const editFormRules = {
  datasource_id: [
    { required: true, message: '请选择数据源', trigger: 'change' }
  ],
  title: [
    { required: true, message: '请输入查询标题', trigger: 'blur' },
    { min: 1, max: 255, message: '标题长度在 1 到 255 个字符', trigger: 'blur' }
  ]
};

const editFormRef = ref(null);
const router = useRouter();

// 加载数据源列表
const loadDatasources = async () => {
  try {
    const response = await datasourceService.listDatasources();
    if (response.success) {
      datasources.value = response.data;
    }
  } catch (err) {
    ElMessage.error('加载数据源失败');
  }
};

// 加载保存的查询列表
const loadSavedQueries = async () => {
  loading.value = true;
  try {
    const response = await getSavedQueries();
    if (response.success) {
      savedQueries.value = response.data || [];
    } else {
      ElMessage.error(response.error?.message || '加载保存的查询失败');
    }
  } catch (err) {
    ElMessage.error('网络错误，请稍后重试');
  } finally {
    loading.value = false;
  }
};

// 刷新查询列表
const refreshQueries = () => {
  loadSavedQueries();
};

// 显示查询详情
const showQueryDetails = async (query) => {
  try {
    const response = await getSavedQuery(query.id);
    if (response.success) {
      selectedQuery.value = response.data;
      queryDetailDialogVisible.value = true;
    } else {
      ElMessage.error(response.error?.message || '获取查询详情失败');
    }
  } catch (err) {
    ElMessage.error('网络错误，请稍后重试');
  }
};

// 编辑查询
const editQuery = async (query) => {
  try {
    const response = await getSavedQuery(query.id);
    if (response.success) {
      editForm.id = response.data.id;
      editForm.datasource_id = response.data.datasource_id;
      editForm.title = response.data.title;
      editForm.description = response.data.description;
      editForm.query_params = response.data.query_params;
      queryParamsJson.value = JSON.stringify(response.data.query_params, null, 2);
      editDialogVisible.value = true;
    } else {
      ElMessage.error(response.error?.message || '获取查询详情失败');
    }
  } catch (err) {
    ElMessage.error('网络错误，请稍后重试');
  }
};

// 删除查询
const deleteQuery = (query) => {
  ElMessageBox.confirm(`确定要删除查询 "${query.title}" 吗？`, '确认删除', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(async () => {
    try {
      const response = await deleteSavedQuery(query.id);
      if (response.success) {
        ElMessage.success('查询删除成功');
        // 刷新列表
        loadSavedQueries();
      } else {
        ElMessage.error(response.error?.message || '删除查询失败');
      }
    } catch (err) {
      ElMessage.error('网络错误，请稍后重试');
    }
  }).catch(() => {
    // 取消删除
  });
};

// 验证查询参数JSON格式
const validateQueryParams = () => {
  queryParamsError.value = '';
  try {
    if (queryParamsJson.value) {
      editForm.query_params = JSON.parse(queryParamsJson.value);
    } else {
      editForm.query_params = {};
    }
  } catch (err) {
    queryParamsError.value = 'JSON格式错误，请检查';
  }
};

// 保存查询
const saveQuery = async () => {
  if (queryParamsError.value) {
    ElMessage.warning('查询参数格式错误，请检查');
    return;
  }

  // 表单验证
  if (!editFormRef.value) return;
  await editFormRef.value.validate(async (valid) => {
    if (valid) {
      saving.value = true;
      try {
        const response = await updateSavedQuery(editForm.id, {
          datasource_id: editForm.datasource_id,
          title: editForm.title,
          description: editForm.description,
          query_params: editForm.query_params
        });

        if (response.success) {
          ElMessage.success('查询保存成功');
          editDialogVisible.value = false;
          // 刷新列表
          loadSavedQueries();
          // 重置表单
          resetEditForm();
        } else {
          ElMessage.error(response.error?.message || '保存查询失败');
        }
      } catch (err) {
        ElMessage.error('网络错误，请稍后重试');
      } finally {
        saving.value = false;
      }
    }
  });
};

// 重置编辑表单
const resetEditForm = () => {
  editForm.id = null;
  editForm.datasource_id = '';
  editForm.title = '';
  editForm.description = '';
  editForm.query_params = {};
  queryParamsJson.value = '';
  queryParamsError.value = '';
  if (editFormRef.value) {
    editFormRef.value.resetFields();
  }
};

// 格式化时间
const formatTime = (timestamp) => {
  if (!timestamp) return '';
  const date = new Date(timestamp);
  return date.toLocaleString();
};

// 组件挂载时加载数据
onMounted(() => {
  loadDatasources();
  loadSavedQueries();
});
</script>

<style scoped>
.saved-queries-container {
  padding: 20px;
  min-height: calc(100vh - 60px);
  background-color: #f5f7fa;
}

.saved-queries-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.saved-queries-header h1 {
  margin: 0;
  font-size: 24px;
  color: #303133;
}

.saved-queries-content {
  background-color: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  padding: 20px;
}

.queries-table {
  width: 100%;
}

.empty-state {
  margin: 50px 0;
  text-align: center;
}

.description-text {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.query-detail-content {
  max-height: 60vh;
  overflow-y: auto;
}

.query-params-pre {
  margin: 0;
  padding: 10px;
  background-color: #f5f7fa;
  border-radius: 4px;
  max-height: 300px;
  overflow-y: auto;
  font-family: monospace;
  font-size: 14px;
}

.query-params-error {
  color: #f56c6c;
  font-size: 12px;
  margin-top: 4px;
}
</style>