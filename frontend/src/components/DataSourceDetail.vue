<template>
  <div class="datasource-detail">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>数据源详情</span>
          <el-button @click="$router.back()">返回列表</el-button>
        </div>
      </template>
      
      <el-descriptions :column="1" border>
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

      <div class="detail-actions">
        <el-button type="primary" :loading="testing" @click="handleTestConnection">
          测试连接
        </el-button>
        <el-button @click="$router.back()">关闭</el-button>
      </div>
    </el-card>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { datasourceAPI } from '../services/api'

export default {
  name: 'DataSourceDetail',
  setup() {
    const route = useRoute()
    const testing = ref(false)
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
        const response = await datasourceAPI.testConnection({
          type: dataSource.value.type,
          host: dataSource.value.host,
          port: dataSource.value.port,
          username: dataSource.value.username,
          password: dataSource.value.password,
          dbName: dataSource.value.db_name
        })
        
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

    onMounted(() => {
      loadDataSource()
    })

    return {
      dataSource,
      testing,
      loading,
      getTypeName,
      getTypeColor,
      formatDate,
      handleTestConnection
    }
  }
}
</script>

<style scoped>
.datasource-detail {
  padding: 10px 0;
}

.detail-actions {
  margin-top: 20px;
  text-align: center;
}

:deep(.el-descriptions) {
  margin-bottom: 20px;
}

:deep(.el-descriptions__label) {
  width: 100px;
  font-weight: bold;
}
</style>