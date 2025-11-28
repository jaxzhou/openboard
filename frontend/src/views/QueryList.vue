<template>
  <div class="query-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>查询列表</span>
        </div>
      </template>

      <!-- 筛选条件 -->
      <el-form :model="filterForm" inline class="filter-form">
        <el-form-item label="元数据">
          <el-select v-model="filterForm.metadataId" placeholder="请选择元数据" clearable style="min-width: 200px;">
            <el-option 
              v-for="metadata in metadataList" 
              :key="metadata.id"
              :label="metadata.name"
              :value="metadata.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="查询类型">
          <el-select v-model="filterForm.type" placeholder="请选择类型" clearable style="min-width: 120px;">
            <el-option label="简单查询" value="select" />
            <el-option label="聚合查询" value="aggregate" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button @click="loadQueries" type="primary">查询</el-button>
          <el-button @click="resetFilter">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 查询列表 -->
      <el-table v-loading="loading" :data="queryList" border stripe>
        <el-table-column prop="title" label="查询标题" min-width="150" />
        <el-table-column prop="description" label="描述" min-width="200" show-overflow-tooltip />
        <el-table-column prop="type" label="类型" width="100">
          <template #default="{ row }">
            <el-tag :type="row.type === 'select' ? 'primary' : 'success'" size="small">
              {{ row.type === 'select' ? '简单查询' : '聚合查询' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="metadata_name" label="关联元数据" min-width="150" />
        <el-table-column prop="created_at" label="创建时间" width="160">
          <template #default="{ row }">
            {{ formatDate(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button @click="executeQuery(row)" type="success" size="small">执行</el-button>
            <el-button @click="editQuery(row)" type="primary" size="small">编辑</el-button>
            <el-button @click="deleteQuery(row)" type="danger" size="small">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="pagination.total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="loadQueries"
          @current-change="loadQueries"
        />
      </div>
    </el-card>

    <!-- 查询结果对话框 -->
    <el-dialog v-model="resultDialogVisible" title="查询结果" width="80%" top="5vh">
      <div v-if="queryResult">
        <el-table :data="queryResult.data" border stripe max-height="400">
          <el-table-column 
            v-for="column in queryResult.columns" 
            :key="column"
            :prop="column"
            :label="column"
            min-width="120"
          />
        </el-table>
        <div class="result-info">
          <span>共 {{ queryResult.total }} 条记录</span>
          <span style="margin-left: 20px;">执行时间: {{ queryResult.executionTime }}ms</span>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { queryAPI, metadataAPI } from '../services/api'

const router = useRouter()

// 响应式数据
const loading = ref(false)
const queryList = ref([])
const metadataList = ref([])
const resultDialogVisible = ref(false)
const queryResult = ref(null)

// 筛选表单
const filterForm = reactive({
  metadataId: '',
  type: ''
})

// 分页
const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0
})

// 方法
const loadMetadataList = async () => {
  try {
    const response = await metadataAPI.getList({
      page: 1,
      page_size: 1000
    })
    metadataList.value = response.items || []
  } catch (error) {
    ElMessage.error('加载元数据列表失败')
  }
}

const loadQueries = async () => {
  try {
    loading.value = true
    const params = {
      page: pagination.page,
      page_size: pagination.pageSize,
      ...filterForm
    }
    
    // 移除空值
    Object.keys(params).forEach(key => {
      if (params[key] === '') {
        delete params[key]
      }
    })
    
    const response = await queryAPI.getList(params)
    queryList.value = response.items || []
    pagination.total = response.total || 0
  } catch (error) {
    ElMessage.error('加载查询列表失败')
  } finally {
    loading.value = false
  }
}

const refreshList = () => {
  pagination.page = 1
  loadQueries()
}

const resetFilter = () => {
  filterForm.metadataId = ''
  filterForm.type = ''
  pagination.page = 1
  loadQueries()
}

const executeQuery = async (query) => {
  try {
    // 从保存的查询中解析配置
    const config = JSON.parse(query.config)
    
    const response = await queryAPI.execute({
      config: config,
      metadata_id: query.metadata_id
    })
    
    queryResult.value = response
    resultDialogVisible.value = true
    ElMessage.success('查询执行成功')
  } catch (error) {
    ElMessage.error('执行查询失败')
  }
}

const editQuery = (query) => {
  router.push(`/main/queries/edit/${query.id}`)
}

const deleteQuery = async (query) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除查询 "${query.title}" 吗？`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await queryAPI.delete(query.id)
    ElMessage.success('删除成功')
    loadQueries()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除失败')
    }
  }
}



const formatDate = (dateString) => {
  if (!dateString) return ''
  return new Date(dateString).toLocaleString('zh-CN')
}

// 生命周期
onMounted(() => {
  loadMetadataList()
  loadQueries()
  
  // 监听来自面包屑的刷新事件
  window.addEventListener('refresh-query-list', refreshList)
})

onUnmounted(() => {
  // 移除事件监听
  window.removeEventListener('refresh-query-list', refreshList)
})
</script>

<style scoped>
.query-list {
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

.filter-form {
  margin-bottom: 20px;
}

.pagination {
  margin-top: 20px;
  text-align: right;
}

.result-info {
  margin-top: 15px;
  color: #666;
  text-align: center;
}
</style>