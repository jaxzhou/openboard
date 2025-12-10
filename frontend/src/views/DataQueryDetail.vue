<template>
  <div class="data-query-detail-container">
    <div class="detail-header">
      <h1>查询详情</h1>
      <div class="header-actions">
        <el-button @click="goBack">
          <el-icon><Back /></el-icon>
          返回列表
        </el-button>
      </div>
    </div>

    <div class="detail-content">
      <!-- 查询基本信息 -->
  <div class="query-info-section">
    <div class="query-info-actions">
      <el-button v-if="!isEditBasicInfo" type="primary" @click="toggleEditBasicInfo">编辑基础信息</el-button>
      <template v-else>
        <el-button type="success" @click="saveBasicInfo" :loading="saving">保存</el-button>
        <el-button @click="toggleEditBasicInfo">取消</el-button>
      </template>
    </div>
    <el-card shadow="hover">
      <el-form 
        :model="queryInfo" 
        label-width="100px" 
        :rules="queryInfoRules" 
        ref="queryInfoRef"
        :disabled="!isEditBasicInfo"
      >
            <el-form-item label="选择数据源" prop="datasource_id">
              <el-select 
                v-model="queryInfo.datasource_id" 
                placeholder="请选择数据源" 
                style="width: 100%"
              >
                <el-option
                  v-for="datasource in datasources"
                  :key="datasource.id"
                  :label="datasource.name"
                  :value="datasource.id"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="查询标题" prop="title">
              <el-input v-model="queryInfo.title" placeholder="请输入查询标题" />
            </el-form-item>
            <el-form-item label="查询描述" prop="description">
              <el-input
                v-model="queryInfo.description"
                type="textarea"
                placeholder="请输入查询描述（可选）"
                :rows="3"
              />
            </el-form-item>
          </el-form>
        </el-card>
      </div>

      <!-- 查询编辑器 -->
  <div class="query-editor-section">
    <div class="query-builder-actions">
      <el-button v-if="!isEditQuery" type="primary" @click="toggleEditQuery">编辑查询</el-button>
      <el-button v-if="!isEditQuery" type="warning" @click="testQuery" style="margin-left: 10px;">
        <el-icon><Refresh /></el-icon> 测试查询
      </el-button>
      <template v-else>
        <el-button type="success" @click="saveQuery" :loading="saving">保存</el-button>
        <el-button @click="toggleEditQuery">取消</el-button>
      </template>
    </div>
    <el-card shadow="hover">
      <div class="editor-header">
        <h3>查询编辑器</h3>
      </div>
      <div class="editor-content">
        <!-- 可视化查询编辑器 -->
        <QueryBuilder 
          ref="queryBuilderRef"
          :datasource-id="queryInfo.datasource_id" 
          :editable="isEditQuery"
          @sql-generated="handleSQLGenerated" 
        />
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, watch } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { ElMessage, ElMessageBox } from 'element-plus';
import { Back, Edit, Refresh } from '@element-plus/icons-vue';
import { getDataQuery, updateDataQuery, getQueryConfig, updateQueryConfig, createQueryConfig, executeSQL } from '@/api/sql-lab';
import datasourceService from '@/api/datasource';
import QueryBuilder from '@/components/QueryBuilder.vue';

// 路由相关
const router = useRouter();
const route = useRoute();

// 响应式数据
const loading = ref(false);
const saving = ref(false);
const loadingQueryConfig = ref(false);
const isEditBasicInfo = ref(false);
const isEditQuery = ref(false);
const datasources = ref([]);
const queryConfig = ref(null);

// 表单引用
const queryInfoRef = ref(null);
const queryBuilderRef = ref(null);

// 查询信息
const queryInfo = reactive({
  id: null,
  datasource_id: '',
  title: '',
  description: '',
  query_params: {}
});

// 表单验证规则
const queryInfoRules = {
  datasource_id: [
    { required: true, message: '请选择数据源', trigger: 'change' }
  ],
  title: [
    { required: true, message: '请输入查询标题', trigger: 'blur' },
    { min: 1, max: 255, message: '标题长度在 1 到 255 个字符', trigger: 'blur' }
  ]
};

// 监听数据源变化
watch(() => queryInfo.datasource_id, (newId) => {
  if (newId) {
    // 在非编辑模式下，加载查询参数
    if (!isEditQuery.value && queryBuilderRef.value) {
      queryBuilderRef.value.loadQueryParams(queryInfo.query_params);
    }
  }
});

// 组件挂载时加载数据
onMounted(async () => {
  await loadDatasources();
  await loadQueryData();
});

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

// 加载查询数据
const loadQueryData = async () => {
  const queryId = route.params.id;
  if (!queryId) {
    ElMessage.error('缺少查询ID');
    goBack();
    return;
  }

  loading.value = true;
  try {
    const response = await getDataQuery(queryId);
    if (response.success) {
      const data = response.data;
      queryInfo.id = data.id;
      queryInfo.datasource_id = data.datasource_id;
      queryInfo.title = data.title;
      queryInfo.description = data.description;
      
      // 加载查询配置
      await loadQueryConfig(queryId);
    } else {
      ElMessage.error(response.error?.message || '加载查询失败');
      goBack();
    }
  } catch (err) {
    ElMessage.error('网络错误，请稍后重试');
    goBack();
  } finally {
    loading.value = false;
  }
};

// 加载查询配置
const loadQueryConfig = async (savedQueryId) => {
  loadingQueryConfig.value = true;
  try {
    const response = await getQueryConfig(savedQueryId);
    if (response.success) {
      queryConfig.value = response.data;
      queryInfo.query_params = response.data.query_params || {};
      
      // 延迟加载查询参数到构建器，确保QueryBuilder已初始化
      const loadParamsToBuilder = () => {
        if (queryBuilderRef.value) {
          queryBuilderRef.value.loadQueryParams(response.data.query_params || {});
        } else {
          // 如果构建器还没初始化，100ms后重试
          setTimeout(loadParamsToBuilder, 100);
        }
      };
      loadParamsToBuilder();
    } else {
      // 如果没有查询配置，使用空配置
      queryConfig.value = null;
      queryInfo.query_params = {};
    }
  } catch (err) {
    console.error('加载查询配置失败:', err);
    queryConfig.value = null;
    queryInfo.query_params = {};
  } finally {
    loadingQueryConfig.value = false;
  }
};

// 基础信息编辑模式切换
const toggleEditBasicInfo = () => {
  if (isEditBasicInfo.value) {
    // 取消编辑，重新加载数据
    loadQueryData();
  }
  isEditBasicInfo.value = !isEditBasicInfo.value;
};

// 查询编辑模式切换
const toggleEditQuery = () => {
  if (isEditQuery.value) {
    // 取消编辑，重新加载查询参数
    if (queryBuilderRef.value) {
      queryBuilderRef.value.loadQueryParams(queryInfo.query_params);
    }
  }
  isEditQuery.value = !isEditQuery.value;
};

// 保存基础信息
const saveBasicInfo = async () => {
  // 表单验证
  if (!queryInfoRef.value) return;
  await queryInfoRef.value.validate(async (valid) => {
    if (valid) {
      saving.value = true;
      try {
        // 更新查询基本信息
        const response = await updateDataQuery(queryInfo.id, {
          datasource_id: queryInfo.datasource_id,
          title: queryInfo.title,
          description: queryInfo.description
        });
        
        if (response.success) {
          ElMessage.success('基础信息更新成功');
          isEditBasicInfo.value = false;
        } else {
          ElMessage.error(response.error?.message || '更新基础信息失败');
        }
      } catch (err) {
        ElMessage.error('网络错误，请稍后重试');
      } finally {
        saving.value = false;
      }
    }
  });
};

// 保存查询
const saveQuery = async () => {
  saving.value = true;
  try {
    // 获取查询参数
    if (queryBuilderRef.value) {
      queryInfo.query_params = queryBuilderRef.value.getQueryParams();
    }
    
    // 更新查询配置
    const queryConfigData = {
      query_params: queryInfo.query_params
    };
    
    let response;
    if (queryConfig.value) {
      // 更新现有配置
      response = await updateQueryConfig(queryInfo.id, queryConfigData);
    } else {
      // 创建新配置
      response = await createQueryConfig(queryInfo.id, queryConfigData);
    }
    
    if (response.success) {
      ElMessage.success('查询更新成功');
      isEditQuery.value = false;
      // 更新本地查询配置
      if (!queryConfig.value) {
        queryConfig.value = response.data;
      }
    } else {
      ElMessage.error(response.error?.message || '更新查询失败');
    }
  } catch (err) {
    console.error('保存查询失败:', err);
    ElMessage.error('网络错误，请稍后重试');
  } finally {
    saving.value = false;
  }
};

// 处理SQL生成
const handleSQLGenerated = (sql) => {
  // 可以在这里处理生成的SQL，比如显示或保存
  console.log('Generated SQL:', sql);
};

// 测试查询
const testQuery = async () => {
  // 获取查询参数
  if (!queryBuilderRef.value) {
    ElMessage.error('查询构建器未初始化');
    return;
  }
  
  if (queryInfo.datasource_id == null || queryInfo.datasource_id === '') {
    ElMessage.warning('请选择数据源');
    return;
  }
  
  const queryParams = queryBuilderRef.value.getQueryParams();
  
  try {
    const requestData = {
      datasource_id: queryInfo.datasource_id,
      query_params: queryParams
    };
    
    const response = await executeSQL(requestData);
    
    if (response.success) {
      const data = response.data || [];
      ElMessage.success(`测试查询成功，返回 ${data.length} 行数据`);
    } else {
      ElMessage.error(response.error?.message || '测试查询失败');
    }
  } catch (err) {
    console.error('测试查询失败:', err);
    ElMessage.error('测试查询失败');
  }
};

// 返回查询列表
const goBack = () => {
  router.push('/data-queries');
};
</script>

<style scoped>
.data-query-detail-container {
  padding: 20px;
  min-height: calc(100vh - 60px);
  background-color: #f5f7fa;
}

.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.detail-header h1 {
  margin: 0;
  font-size: 24px;
  color: #303133;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.detail-content {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.query-info-section {
  width: 100%;
}

.query-info-actions {
  margin-bottom: 10px;
  display: flex;
  justify-content: flex-end;
}

.query-editor-section {
  width: 100%;
}

.query-builder-actions {
  margin-bottom: 10px;
  display: flex;
  justify-content: flex-end;
}

.editor-header {
  margin-bottom: 20px;
}

.editor-header h3 {
  margin: 0;
  font-size: 18px;
  color: #303133;
}
</style>