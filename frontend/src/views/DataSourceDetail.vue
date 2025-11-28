<template>
  <div class="datasource-detail-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>数据源详情</span>
          <div class="header-actions">
            <el-button 
              type="warning" 
              @click="handleEdit"
              size="small"
            >
              编辑
            </el-button>
            <el-button 
              type="success" 
              :loading="testing" 
              @click="handleTestConnection"
              size="small"
            >
              测试连接
            </el-button>
            <el-button 
              type="primary" 
              :loading="scanning" 
              @click="handleScanMetadata"
              size="small"
            >
              扫描元数据
            </el-button>
          </div>
        </div>
      </template>
      
      <el-descriptions v-loading="loading" :column="1" border>
        <el-descriptions-item label="数据源名称">{{ dataSource.name }}</el-descriptions-item>
        <el-descriptions-item label="数据库类型">
          <el-tag :type="getTypeColor(dataSource.type)" size="small">
            {{ getTypeName(dataSource.type) }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="主机地址">{{ dataSource.host }}:{{ dataSource.port }}</el-descriptions-item>
        <el-descriptions-item label="用户名">{{ dataSource.username }}</el-descriptions-item>
        <el-descriptions-item label="数据库名">{{ dataSource.db_name }}</el-descriptions-item>
        <el-descriptions-item label="描述">{{ dataSource.description || '无' }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="dataSource.is_active ? 'success' : 'danger'" size="small">
            {{ dataSource.is_active ? '激活' : '禁用' }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ formatDate(dataSource.created_at) }}</el-descriptions-item>
        <el-descriptions-item label="更新时间">{{ formatDate(dataSource.updated_at) }}</el-descriptions-item>
      </el-descriptions>

    </el-card>
  </div>
</template>

<script>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { datasourceAPI, metadataAPI } from '../services/api'

export default {
  name: 'DataSourceDetailPage',
  setup() {
    const route = useRoute()
    const router = useRouter()
    const testing = ref(false)
    const scanning = ref(false)
    const dataSource = ref({})
    const loading = ref(false)

    const databaseTypes = {
      mysql: { name: 'MySQL', color: 'primary' },
      postgres: { name: 'PostgreSQL', color: 'success' },
      sqlite3: { name: 'SQLite', color: 'warning' },
      sqlserver: { name: 'SQL Server', color: 'info' },
      oracle: { name: 'Oracle', color: 'danger' },
      mongodb: { name: 'MongoDB', color: '' },
      redis: { name: 'Redis', color: 'danger' }
    }

    const getTypeName = (type) => {
      return databaseTypes[type]?.name || type
    }

    const getTypeColor = (type) => {
      return databaseTypes[type]?.color || ''
    }

    const formatDate = (dateString) => {
      if (!dateString) return ''
      return new Date(dateString).toLocaleString('zh-CN')
    }

    const handleTestConnection = async () => {
      try {
        testing.value = true
        // 使用 dataSourceId 来测试已保存的数据源连接
        const response = await datasourceAPI.testConnection({ dataSourceId: dataSource.value.id })
        
        if (response.success) {
          ElMessage.success('连接测试成功')
        } else {
          ElMessage.error(`连接测试失败: ${response.message}`)
        }
      } catch (error) {
        ElMessage.error('连接测试失败')
      } finally {
        testing.value = false
      }
    }

    const handleScanMetadata = async () => {
      try {
        scanning.value = true
        const response = await metadataAPI.scan({
          data_source_id: dataSource.value.id
        })
        
        if (response.success) {
          ElMessage.success(`元数据扫描成功，发现 ${response.count || 0} 个元数据对象`)
        } else {
          ElMessage.error(`元数据扫描失败: ${response.message}`)
        }
      } catch (error) {
        ElMessage.error('元数据扫描失败')
      } finally {
        scanning.value = false
      }
    }

    const handleEdit = () => {
      router.push(`/main/datasources/edit/${route.params.id}`)
    }

    const loadDataSource = async () => {
      loading.value = true
      try {
        const response = await datasourceAPI.getDetail(route.params.id)
        dataSource.value = response
      } catch (error) {
        ElMessage.error('获取数据源详情失败')
      } finally {
        loading.value = false
      }
    }

    // 动态设置页面标题
    const pageTitle = computed(() => {
      if (dataSource.value.name) {
        return `${dataSource.value.name} - 数据源详情`
      }
      return '数据源详情'
    })

    // 监听数据源变化，更新页面标题
    watch(dataSource, (newDataSource) => {
      if (newDataSource.name) {
        document.title = pageTitle.value
      }
    })

    onMounted(() => {
      loadDataSource()
    })

    return {
      dataSource,
      testing,
      scanning,
      loading,
      getTypeName,
      getTypeColor,
      formatDate,
      handleTestConnection,
      handleScanMetadata,
      handleEdit
    }
  }
}
</script>

<style scoped>
.datasource-detail-page {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-actions {
  display: flex;
  gap: 8px;
}

:deep(.el-descriptions) {
  margin-bottom: 20px;
}

:deep(.el-descriptions__label) {
  width: 100px;
  font-weight: bold;
}
</style>