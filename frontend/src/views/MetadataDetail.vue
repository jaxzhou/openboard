<template>
  <div class="metadata-detail-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>元数据详情</span>
          <div class="header-actions">
            <el-button 
              v-if="isTableOrView" 
              @click="goToQueryBuilder" 
              type="primary"
            >
              查询编辑器
            </el-button>
            <el-button @click="$router.push('/main/metadata')">返回列表</el-button>
          </div>
        </div>
      </template>
      
      <el-descriptions v-loading="loading" :column="1" border>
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
      <div v-if="isTableOrView && columns.length > 0" class="columns-section">
        <div class="columns-header">
          <h3>字段信息</h3>
          <el-button 
            v-if="columns.length > 0" 
            @click="refreshColumns" 
            :loading="columnsLoading"
            size="small"
            type="primary"
            plain
          >
            刷新字段信息
          </el-button>
        </div>
        <el-table 
          :data="columns" 
          border 
          stripe 
          size="small" 
          class="columns-table"
          row-key="id"
          :expand-row-keys="expandedRows"
          @expand-change="handleExpandChange"
        >
          <el-table-column type="expand" width="30">
            <template #default="{ row }">
              <ColumnDetail :column="row" />
            </template>
          </el-table-column>
          <el-table-column prop="name" label="字段名" min-width="120" />
          <el-table-column label="完整数据类型" min-width="120">
            <template #default="{ row }">
              {{ getFullDataType(row) }}
            </template>
          </el-table-column>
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
          <el-table-column prop="is_unique" label="唯一" width="80">
            <template #default="{ row }">
              <el-tag v-if="row.is_unique" type="warning" size="small">是</el-tag>
              <span v-else>-</span>
            </template>
          </el-table-column>
          <el-table-column prop="is_auto_increment" label="自增" width="80">
            <template #default="{ row }">
              <el-tag v-if="row.is_auto_increment" type="info" size="small">是</el-tag>
              <span v-else>-</span>
            </template>
          </el-table-column>
          <el-table-column prop="default_value" label="默认值" min-width="100" show-overflow-tooltip>
            <template #default="{ row }">
              {{ row.default_value || '-' }}
            </template>
          </el-table-column>
          <el-table-column prop="column_comment" label="描述" min-width="120" show-overflow-tooltip>
            <template #default="{ row }">
              {{ row.column_comment || '-' }}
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
        <el-button @click="$router.push('/main/metadata')">关闭</el-button>
      </div>
    </el-card>
  </div>
</template>

<script>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { metadataAPI } from '../services/api'
import ColumnDetail from '../components/ColumnDetail.vue'

export default {
  name: 'MetadataDetailPage',
  components: {
    ColumnDetail
  },
  setup() {
    const route = useRoute()
    const router = useRouter()
    const metadata = ref({})
    const columns = ref([])
    const loading = ref(false)
    const columnsLoading = ref(false)
    const expandedRows = ref([])

    const metadataTypes = {
      table: { name: '表', color: 'primary' },
      view: { name: '视图', color: 'success' },
      index: { name: '索引', color: 'warning' },
      relation: { name: '关系', color: 'danger' },
      database: { name: '数据库', color: 'info' },
      collection: { name: '集合', color: 'success' },
      field: { name: '字段', color: 'primary' },
      redis_instance: { name: 'Redis实例', color: 'danger' },
      redis_database: { name: 'Redis数据库', color: 'warning' },
      redis_key_type: { name: 'Redis键类型', color: 'info' }
    }

    // 加载元数据详情
    const loadMetadata = async () => {
      loading.value = true
      try {
        const response = await metadataAPI.getDetail(route.params.id)
        metadata.value = response
        
        // 如果是表或视图，加载列信息
        if (isTableOrView.value) {
          await loadColumns()
        }
      } catch (error) {
        ElMessage.error('获取元数据详情失败')
      } finally {
        loading.value = false
      }
    }

    // 加载列信息
    const loadColumns = async () => {
      columnsLoading.value = true
      try {
        const response = await metadataAPI.getColumns(route.params.id)
        columns.value = response.columns || []
      } catch (error) {
        ElMessage.error('获取列信息失败')
        columns.value = []
      } finally {
        columnsLoading.value = false
      }
    }

    // 刷新列信息
    const refreshColumns = async () => {
      await loadColumns()
    }

    // 处理行展开
    const handleExpandChange = (_, expanded) => {
      expandedRows.value = expanded.map(item => item.id)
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

    // 获取完整的数据类型
    const getFullDataType = (column) => {
      let dataType = column.data_type
      
      if (column.data_length) {
        dataType += `(${column.data_length})`
      } else if (column.data_precision) {
        if (column.data_scale && column.data_scale > 0) {
          dataType += `(${column.data_precision},${column.data_scale})`
        } else {
          dataType += `(${column.data_precision})`
        }
      }
      
      return dataType
    }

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

    const goToQueryBuilder = () => {
      router.push(`/main/metadata/query/${route.params.id}`)
    }

    // 动态设置页面标题
    const pageTitle = computed(() => {
      if (metadata.value.name) {
        return `${metadata.value.name} - 元数据详情`
      }
      return '元数据详情'
    })

    // 监听元数据变化，更新页面标题
    watch(metadata, (newMetadata) => {
      if (newMetadata.name) {
        document.title = pageTitle.value
      }
    })

    onMounted(() => {
      loadMetadata()
    })

    return {
      metadata,
      columns,
      loading,
      columnsLoading,
      expandedRows,
      tableProperties,
      isTableOrView,
      getFullDataType,
      getTypeName,
      getTypeColor,
      formatDate,
      goToQueryBuilder,
      refreshColumns,
      handleExpandChange
    }
  }
}
</script>

<style scoped>
.metadata-detail-page {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-actions {
  display: flex;
  gap: 10px;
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

.columns-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.columns-header h3 {
  margin: 0;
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

.columns-table :deep(.el-table__cell) {
  padding: 8px 12px;
}

.columns-table :deep(.el-tag) {
  font-size: 11px;
  padding: 2px 6px;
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