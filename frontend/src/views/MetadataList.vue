<template>
  <div class="metadata-container">
    <el-container>
      <el-main>
        <!-- 元数据列表（包含筛选条件） -->
        <el-card class="metadata-card">
          <template #header>
            <div class="card-header">
              <span>元数据列表</span>
            </div>
          </template>

          <!-- 筛选条件 -->
          <el-form :model="filterForm" inline class="filter-form">
            <el-form-item label="数据源">
              <el-select 
                v-model="filterForm.dataSourceId" 
                placeholder="请选择数据源" 
                clearable
                style="min-width: 180px"
                v-loading="datasourceLoading"
              >
                <el-option label="全部数据源" value="" />
                <el-option 
                  v-for="datasource in datasourceList" 
                  :key="datasource.id"
                  :label="datasource.name"
                  :value="datasource.id"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="类型">
              <el-select 
                v-model="filterForm.type" 
                placeholder="请选择类型" 
                clearable
                style="min-width: 120px"
              >
                <el-option label="表" value="table" />
                <el-option label="视图" value="view" />
                <el-option label="列" value="column" />
                <el-option label="索引" value="index" />
                <el-option label="关系" value="relation" />
              </el-select>
            </el-form-item>
            <el-form-item label="Schema">
              <el-input v-model="filterForm.schema" placeholder="请输入Schema" clearable />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="handleSearch">查询</el-button>
              <el-button @click="resetFilter">重置</el-button>
            </el-form-item>
          </el-form>

          <el-table :data="metadataList" v-loading="metadataLoading" style="width: 100%">
            <el-table-column prop="name" label="名称" min-width="150" />
            <el-table-column prop="type" label="类型" width="100">
              <template #default="{ row }">
                <el-tag :type="getMetadataTypeColor(row.type)" size="small">
                  {{ getMetadataTypeName(row.type) }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="schema" label="Schema" width="120" />
            <el-table-column prop="description" label="描述" min-width="200" show-overflow-tooltip />
            <el-table-column prop="created_at" label="创建时间" width="160">
              <template #default="{ row }">
                {{ formatDate(row.created_at) }}
              </template>
            </el-table-column>
            <el-table-column label="操作" width="120" fixed="right">
              <template #default="{ row }">
                <el-button size="small" @click="$router.push(`/main/metadata/detail/${row.id}`)">详情</el-button>
              </template>
            </el-table-column>
          </el-table>

          <!-- 分页 -->
          <div class="pagination">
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

    <!-- 属性查看对话框 -->
    <el-dialog v-model="showPropertiesDialog" title="属性详情" width="500px">
      <div v-if="currentMetadata">
        <pre class="properties-pre">{{ JSON.stringify(JSON.parse(currentMetadata.properties || '{}'), null, 2) }}</pre>
      </div>
    </el-dialog>

    <!-- 元数据详情对话框 -->
    <el-dialog v-model="showDetailDialog" title="元数据详情" width="600px">
      <MetadataDetail 
        v-if="currentMetadata"
        :metadata="currentMetadata"
        @close="showDetailDialog = false"
      />
    </el-dialog>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Refresh, Plus } from '@element-plus/icons-vue'
import MetadataDetail from '../components/MetadataDetail.vue'
import { metadataAPI, datasourceAPI } from '../services/api'

export default {
  name: 'MetadataList',
  components: {
    MetadataDetail,
    Refresh,
    Plus
  },
  setup() {
    const metadataLoading = ref(false)
    const metadataList = ref([])
    const currentMetadata = ref(null)
    
    const currentPage = ref(1)
    const pageSize = ref(10)
    const total = ref(0)

    const showPropertiesDialog = ref(false)
    const showDetailDialog = ref(false)

    // 数据源相关
    const datasourceLoading = ref(false)
    const datasourceList = ref([])

    const filterForm = ref({
      dataSourceId: '',
      type: '',
      schema: ''
    })

    const databaseTypes = {
      mysql: { name: 'MySQL', color: 'primary' },
      postgres: { name: 'PostgreSQL', color: 'success' },
      sqlite3: { name: 'SQLite', color: 'info' },
      sqlserver: { name: 'SQL Server', color: 'warning' },
      oracle: { name: 'Oracle', color: 'danger' },
      mongodb: { name: 'MongoDB', color: '' },
      redis: { name: 'Redis', color: '' }
    }

    const metadataTypes = {
      table: { name: '表', color: 'primary' },
      view: { name: '视图', color: 'success' },
      column: { name: '列', color: 'info' },
      index: { name: '索引', color: 'warning' },
      relation: { name: '关系', color: 'danger' }
    }

    const getTypeName = (type) => {
      return databaseTypes[type]?.name || type
    }

    const getTypeColor = (type) => {
      return databaseTypes[type]?.color || ''
    }

    const getMetadataTypeName = (type) => {
      return metadataTypes[type]?.name || type
    }

    const getMetadataTypeColor = (type) => {
      return metadataTypes[type]?.color || ''
    }

    const formatDate = (dateString) => {
      if (!dateString) return ''
      return new Date(dateString).toLocaleString('zh-CN')
    }

    // 加载数据源列表
    const loadDataSources = async () => {
      datasourceLoading.value = true
      try {
  
        const response = await datasourceAPI.getList({
          page: 1,
          page_size: 100  // 获取更多数据源用于筛选
        })

        datasourceList.value = response.data_sources || []

      } catch (error) {
        console.error('加载数据源失败:', error)
        console.error('错误详情:', error.response?.data)
        ElMessage.error(`获取数据源列表失败: ${error.response?.data?.error || error.message}`)
      } finally {
        datasourceLoading.value = false
      }
    }



    const loadMetadata = async () => {
      metadataLoading.value = true
      try {
        const params = {
          page: currentPage.value,
          page_size: pageSize.value
        }

        if (filterForm.value.dataSourceId) params.data_source_id = filterForm.value.dataSourceId
        if (filterForm.value.type) params.type = filterForm.value.type
        if (filterForm.value.schema) params.schema = filterForm.value.schema

        const response = await metadataAPI.getList(params)
        metadataList.value = response.metadata
        total.value = response.total
      } catch (error) {
        ElMessage.error('获取元数据列表失败')
      } finally {
        metadataLoading.value = false
      }
    }

    const viewMetadata = (dataSource) => {
      currentDataSource.value = dataSource
      filterForm.value.dataSourceId = dataSource.id
      loadMetadata()
    }

    const scanMetadata = async (dataSource) => {
      try {
        await ElMessageBox.confirm(
          `确定要扫描数据源 "${dataSource.name}" 的元数据吗？这将清除之前的扫描结果。`,
          '确认扫描',
          { type: 'warning' }
        )

        const response = await metadataAPI.scan({
          data_source_id: dataSource.id
        })

        if (response.success) {
          ElMessage.success(`扫描完成，共发现 ${response.count} 个元数据对象`)
          if (currentDataSource.value?.id === dataSource.id) {
            loadMetadata()
          }
        } else {
          ElMessage.error(response.message)
        }
      } catch (error) {
        if (error !== 'cancel') {
          ElMessage.error('扫描失败')
        }
      }
    }

    const viewProperties = (metadata) => {
      currentMetadata.value = metadata
      showPropertiesDialog.value = true
    }

    const viewMetadataDetail = (metadata) => {
      currentMetadata.value = metadata
      showDetailDialog.value = true
    }

    const handleSearch = () => {
      currentPage.value = 1
      loadMetadata()
    }

    const resetFilter = () => {
      filterForm.value = {
        dataSourceId: '',
        type: '',
        schema: ''
      }
      currentDataSource.value = null
      handleSearch()
    }

    const refreshList = () => {
      loadDataSources()
      loadMetadata()
    }

    const handleSizeChange = (size) => {
      pageSize.value = size
      loadMetadata()
    }

    const handleCurrentChange = (page) => {
      currentPage.value = page
      loadMetadata()
    }

    onMounted(() => {

      loadDataSources()
      loadMetadata()
    })

    return {
      metadataLoading,
      metadataList,
      currentMetadata,
      currentPage,
      pageSize,
      total,
      showPropertiesDialog,
      showDetailDialog,
      filterForm,
      datasourceLoading,
      datasourceList,
      getMetadataTypeName,
      getMetadataTypeColor,
      formatDate,
      viewProperties,
      viewMetadataDetail,
      handleSearch,
      resetFilter,
      handleSizeChange,
      handleCurrentChange
    }
  }
}
</script>

<style scoped>
.metadata-container {
  height: 100vh;
}

.header {
  background: #fff;
  border-bottom: 1px solid #e6e6e6;
  padding: 0 20px;
}

.header-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
  height: 100%;
}

.filter-form {
  margin-bottom: 20px;
}

.metadata-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.pagination {
  margin-top: 20px;
  text-align: right;
}

.properties-pre {
  background: #f5f5f5;
  padding: 10px;
  border-radius: 4px;
  max-height: 400px;
  overflow: auto;
  font-family: 'Courier New', monospace;
  font-size: 12px;
}
</style>