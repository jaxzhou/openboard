<template>
  <div class="datasource-container">
    <el-container>
      <el-main class="main-content">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>数据源列表</span>
            </div>
          </template>

          <el-table :data="dataSources" v-loading="loading" style="width: 100%">
            <el-table-column prop="name" label="名称" min-width="120">
              <template #default="{ row }">
                <el-tag :type="getTypeColor(row.type)" size="small">{{ getTypeName(row.type) }}</el-tag>
                {{ row.name }}
              </template>
            </el-table-column>
            <el-table-column prop="host" label="主机" min-width="120">
              <template #default="{ row }">
                {{ row.host }}:{{ row.port }}
              </template>
            </el-table-column>
            <el-table-column prop="db_name" label="数据库" min-width="100" />
            <el-table-column prop="description" label="描述" min-width="150" show-overflow-tooltip />
            <el-table-column prop="is_active" label="状态" width="80">
              <template #default="{ row }">
                <el-tag :type="row.is_active ? 'success' : 'danger'" size="small">
                  {{ row.is_active ? '激活' : '禁用' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="created_at" label="创建时间" width="160">
              <template #default="{ row }">
                {{ formatDate(row.created_at) }}
              </template>
            </el-table-column>
            <el-table-column label="操作" width="280" fixed="right">
              <template #default="{ row }">
                <el-button size="small" @click="$router.push(`/main/datasources/detail/${row.id}`)">查看</el-button>
                <el-button size="small" type="warning" @click="$router.push(`/main/datasources/edit/${row.id}`)">编辑</el-button>
                <el-button size="small" type="primary" @click="testConnection(row)">测试</el-button>
                <el-button size="small" type="danger" @click="deleteDataSource(row)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>

          <div class="pagination-container">
            <el-pagination
              v-model:current-page="currentPage"
              v-model:page-size="pageSize"
              :page-sizes="[10, 20, 50, 100]"
              :total="total"
              layout="total, sizes, prev, pager, next, jumper"
              @size-change="handleSizeChange"
              @current-change="handleCurrentChange"
            />
          </div>
        </el-card>
        
        <!-- 子路由视图 -->
        <router-view />
      </el-main>
    </el-container>

    <!-- 添加数据源对话框 -->
    <el-dialog v-model="showAddDialog" title="添加数据源" width="600px">
      <DataSourceForm 
        ref="addFormRef"
        @success="handleAddSuccess"
        @cancel="showAddDialog = false"
      />
    </el-dialog>

    <!-- 查看数据源对话框 -->
    <el-dialog v-model="showViewDialog" title="数据源详情" width="600px">
      <DataSourceDetail 
        v-if="currentDataSource"
        :data-source="currentDataSource"
        @close="showViewDialog = false"
      />
    </el-dialog>
  </div>
</template>

<script>
import { ref, onMounted, onUnmounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Plus } from '@element-plus/icons-vue'
import DataSourceForm from '../components/DataSourceForm.vue'
import DataSourceDetail from '../components/DataSourceDetail.vue'
import { datasourceAPI } from '../services/api'

export default {
  name: 'DataSourceList',
  components: {
    DataSourceForm,
    DataSourceDetail,
    Refresh,
    Plus
  },
  setup() {
    const loading = ref(false)
    const dataSources = ref([])
    const currentPage = ref(1)
    const pageSize = ref(10)
    const total = ref(0)
    const showAddDialog = ref(false)
    const showViewDialog = ref(false)
    const currentDataSource = ref(null)
    const addFormRef = ref(null)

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

    const loadDataSources = async () => {
      loading.value = true
      try {
        const response = await datasourceAPI.getList({
          page: currentPage.value,
          page_size: pageSize.value
        })
        dataSources.value = response.data_sources
        total.value = response.total
      } catch (error) {
        ElMessage.error('获取数据源列表失败')
      } finally {
        loading.value = false
      }
    }

    const refreshList = () => {
      currentPage.value = 1
      loadDataSources()
    }

    const handleSizeChange = (size) => {
      pageSize.value = size
      loadDataSources()
    }

    const handleCurrentChange = (page) => {
      currentPage.value = page
      loadDataSources()
    }

    const viewDataSource = (dataSource) => {
      currentDataSource.value = dataSource
      showViewDialog.value = true
    }

    const testConnection = async (dataSource) => {
      try {
        const response = await datasourceAPI.testConnection({ dataSourceId: dataSource.id })
        
        if (response.success) {
          ElMessage.success('连接测试成功')
        } else {
          ElMessage.error(`连接测试失败: ${response.message}`)
        }
      } catch (error) {
        ElMessage.error('连接测试失败')
      }
    }

    const deleteDataSource = async (dataSource) => {
      try {
        await ElMessageBox.confirm(
          `确定要删除数据源 "${dataSource.name}" 吗？此操作不可恢复。`,
          '确认删除',
          {
            confirmButtonText: '确定',
            cancelButtonText: '取消',
            type: 'warning'
          }
        )

        await datasourceAPI.delete(dataSource.id)
        ElMessage.success('删除成功')
        loadDataSources()
      } catch (error) {
        if (error !== 'cancel') {
          ElMessage.error('删除失败')
        }
      }
    }

    const handleAddSuccess = () => {
      showAddDialog.value = false
      ElMessage.success('添加成功')
      loadDataSources()
    }

    onMounted(() => {
      loadDataSources()
      
      // 监听来自面包屑的刷新事件
      window.addEventListener('refresh-datasource-list', refreshList)
    })

    onUnmounted(() => {
      // 移除事件监听
      window.removeEventListener('refresh-datasource-list', refreshList)
    })

    return {
      loading,
      dataSources,
      currentPage,
      pageSize,
      total,
      showAddDialog,
      showViewDialog,
      currentDataSource,
      addFormRef,
      getTypeName,
      getTypeColor,
      formatDate,
      refreshList,
      handleSizeChange,
      handleCurrentChange,
      viewDataSource,
      testConnection,
      deleteDataSource,
      handleAddSuccess
    }
  }
}
</script>

<style scoped>
.datasource-container {
  height: 100vh;
}

.header {
  background-color: #409eff;
  color: white;
  display: flex;
  align-items: center;
}

.header-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
}

.header-content h2 {
  margin: 0;
}

.main-content {
  padding: 20px;
  background-color: #f5f7fa;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-actions {
  display: flex;
  gap: 8px;
  align-items: center;
}

.pagination-container {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}

:deep(.el-table .cell) {
  white-space: nowrap;
}
</style>