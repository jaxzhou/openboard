<template>
  <div class="metadata-detail">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>元数据详情</span>
          <el-button @click="$router.back()">返回列表</el-button>
        </div>
      </template>
      
      <el-descriptions :column="1" border>
        <el-descriptions-item label="名称">{{ metadata.name }}</el-descriptions-item>
        <el-descriptions-item label="类型">
          <el-tag :type="getTypeColor(metadata.type)" size="small">
            {{ getTypeName(metadata.type) }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="数据源ID">{{ metadata.data_source_id }}</el-descriptions-item>
        <el-descriptions-item label="Schema">{{ metadata.schema || '无' }}</el-descriptions-item>
        <el-descriptions-item label="父级ID">{{ metadata.parent_id || '无' }}</el-descriptions-item>
        <el-descriptions-item label="描述">{{ metadata.description || '无' }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ formatDate(metadata.created_at) }}</el-descriptions-item>
        <el-descriptions-item label="更新时间">{{ formatDate(metadata.updated_at) }}</el-descriptions-item>
        <el-descriptions-item v-if="isTableOrView" label="基本信息">
          <div class="basic-info">
            <span>行数: {{ tableProperties.row_count || 0 }}</span>
            <span style="margin-left: 20px;">列数: {{ tableProperties.column_count || 0 }}</span>
          </div>
        </el-descriptions-item>
      </el-descriptions>

    <!-- 列信息表格 -->
    <div v-if="isTableOrView && tableProperties.columns && tableProperties.columns.length > 0" class="columns-section">
      <h3>字段信息</h3>
      <el-table :data="tableProperties.columns" border stripe size="small" class="columns-table">
        <el-table-column prop="name" label="字段名" min-width="120" />
        <el-table-column prop="data_type" label="数据类型" min-width="100" />
        <el-table-column prop="is_nullable" label="是否可为空" width="100">
          <template #default="{ row }">
            <el-tag :type="row.is_nullable ? 'warning' : 'success'" size="small">
              {{ row.is_nullable ? '是' : '否' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="is_primary_key" label="主键" width="80">
          <template #default="{ row }">
            <el-tag v-if="row.is_primary_key" type="danger" size="small">是</el-tag>
            <span v-else>-</span>
          </template>
        </el-table-column>
        <el-table-column prop="default_value" label="默认值" min-width="100" show-overflow-tooltip>
          <template #default="{ row }">
            {{ row.default_value || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="description" label="描述" min-width="120" show-overflow-tooltip>
          <template #default="{ row }">
            {{ row.description || '-' }}
          </template>
        </el-table-column>
      </el-table>
    </div>

    <!-- 其他类型元数据的属性展示 -->
    <div v-else-if="metadata.properties" class="properties-section">
      <h3>属性信息</h3>
      <pre class="properties-pre">{{ JSON.stringify(JSON.parse(metadata.properties || '{}'), null, 2) }}</pre>
    </div>

    <div class="detail-actions">
      <el-button @click="$router.back()">关闭</el-button>
    </div>
    </el-card>
  </div>
</template>

<script>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { metadataAPI } from '../services/api'

export default {
  name: 'MetadataDetail',
  setup() {
    const route = useRoute()
    const metadata = ref({})
    const loading = ref(false)
    const metadataTypes = {
      table: { name: '表', color: 'primary' },
      view: { name: '视图', color: 'success' },
      index: { name: '索引', color: 'warning' },
      relation: { name: '关系', color: 'danger' }
    }

    // 加载元数据详情
    const loadMetadata = async () => {
      loading.value = true
      try {
        const response = await metadataAPI.getDetail(route.params.id)
        metadata.value = response
      } catch (error) {
        ElMessage.error('获取元数据详情失败')
      } finally {
        loading.value = false
      }
    }

    // 解析properties字段
    const tableProperties = computed(() => {
      try {
        if (metadata.value.properties) {
          return JSON.parse(metadata.value.properties)
        }
      } catch (error) {
        console.error('解析properties失败:', error)
      }
      return {}
    })

    // 判断是否为表或视图
    const isTableOrView = computed(() => {
      return metadata.value.type === 'table' || metadata.value.type === 'view'
    })

    const getTypeName = (type) => {
      return metadataTypes[type]?.name || type
    }

    const getTypeColor = (type) => {
      return metadataTypes[type]?.color || ''
    }

    const formatDate = (dateString) => {
      if (!dateString) return ''
      return new Date(dateString).toLocaleString('zh-CN')
    }

    onMounted(() => {
      loadMetadata()
    })

    return {
      metadata,
      loading,
      tableProperties,
      isTableOrView,
      getTypeName,
      getTypeColor,
      formatDate
    }
  }
}
</script>

<style scoped>
.metadata-detail {
  padding: 10px 0;
}

.detail-actions {
  margin-top: 20px;
  text-align: center;
}

.basic-info {
  padding: 8px 0;
  font-size: 14px;
  color: #606266;
}

.columns-section {
  margin-top: 20px;
}

.columns-section h3 {
  margin-bottom: 15px;
  color: #303133;
  font-size: 16px;
  font-weight: 600;
}

.columns-table {
  margin-top: 10px;
}

.columns-table :deep(.el-table__header-wrapper) {
  background-color: #f5f7fa;
}

.columns-table :deep(.el-table__body) {
  font-size: 13px;
}

.properties-section {
  margin-top: 20px;
}

.properties-section h3 {
  margin-bottom: 15px;
  color: #303133;
  font-size: 16px;
  font-weight: 600;
}

.properties-pre {
  background: #f5f5f5;
  padding: 10px;
  border-radius: 4px;
  max-height: 200px;
  overflow: auto;
  font-family: 'Courier New', monospace;
  font-size: 12px;
}
</style>