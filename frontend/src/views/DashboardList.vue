<template>
  <div class="dashboard-list">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>数据表盘</span>
        </div>
      </template>

      <!-- 筛选条件 -->
      <el-form :model="filterForm" inline class="filter-form">
        <el-form-item label="搜索">
          <el-input 
            v-model="filterForm.search" 
            placeholder="搜索表盘名称或描述" 
            clearable
            style="min-width: 200px"
            @keyup.enter="handleSearch"
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">查询</el-button>
          <el-button @click="resetFilter">重置</el-button>
        </el-form-item>
      </el-form>

      <!-- 表盘列表 -->
      <div class="dashboard-grid" v-loading="loading">
        <div 
          v-for="dashboard in dashboardList" 
          :key="dashboard.id"
          class="dashboard-card"
          @click="openDashboard(dashboard)"
        >
          <div class="dashboard-cover">
            <el-icon class="dashboard-icon"><DataBoard /></el-icon>
          </div>
          <div class="dashboard-info">
            <h3 class="dashboard-title">{{ dashboard.name }}</h3>
            <p class="dashboard-description">{{ dashboard.description || '暂无描述' }}</p>
            <div class="dashboard-meta">
              <span class="dashboard-charts">{{ dashboard.charts?.length || 0 }} 个图表</span>
              <span class="dashboard-time">{{ formatDate(dashboard.updated_at) }}</span>
            </div>
            <div class="dashboard-footer">
              <span class="dashboard-author">{{ dashboard.user?.username }}</span>
              <el-tag v-if="dashboard.is_public" type="success" size="small">公开</el-tag>
            </div>
          </div>
          <div class="dashboard-actions">
            <el-button 
              type="primary" 
              size="small" 
              @click.stop="editDashboard(dashboard)"
            >
              编辑
            </el-button>
            <el-button 
              type="danger" 
              size="small" 
              @click.stop="deleteDashboard(dashboard)"
            >
              删除
            </el-button>
          </div>
        </div>

        <!-- 新建表盘卡片 -->
        <div class="dashboard-card create-card" @click="createDashboard">
          <div class="create-content">
            <el-icon class="create-icon"><Plus /></el-icon>
            <h3>新建表盘</h3>
            <p>创建一个新的数据表盘</p>
          </div>
        </div>
      </div>

      <!-- 分页 -->
      <div class="pagination">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[12, 24, 48]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <!-- 创建/编辑表盘对话框 -->
    <el-dialog 
      v-model="showDialog" 
      :title="isEdit ? '编辑表盘' : '新建表盘'" 
      width="500px"
    >
      <el-form :model="dashboardForm" :rules="formRules" ref="formRef" label-width="80px">
        <el-form-item label="表盘名称" prop="name">
          <el-input v-model="dashboardForm.name" placeholder="请输入表盘名称" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input 
            v-model="dashboardForm.description" 
            type="textarea" 
            :rows="3"
            placeholder="请输入表盘描述"
          />
        </el-form-item>
        <el-form-item label="公开设置">
          <el-switch 
            v-model="dashboardForm.is_public"
            active-text="公开"
            inactive-text="私有"
          />
          <div class="form-tip">
            公开表盘可以被所有用户查看，私有表盘只有创建者可以访问
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showDialog = false">取消</el-button>
        <el-button type="primary" @click="saveDashboard" :loading="saving">
          {{ isEdit ? '更新' : '创建' }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { DataBoard, Plus } from '@element-plus/icons-vue'
import { dashboardAPI } from '../services/api'

const router = useRouter()

// 响应式数据
const loading = ref(false)
const saving = ref(false)
const dashboardList = ref([])
const showDialog = ref(false)
const isEdit = ref(false)
const formRef = ref()

// 分页
const currentPage = ref(1)
const pageSize = ref(12)
const total = ref(0)

// 筛选表单
const filterForm = reactive({
  search: ''
})

// 表盘表单
const dashboardForm = reactive({
  id: null,
  name: '',
  description: '',
  is_public: false
})

// 表单验证规则
const formRules = {
  name: [
    { required: true, message: '请输入表盘名称', trigger: 'blur' },
    { min: 1, max: 100, message: '长度在 1 到 100 个字符', trigger: 'blur' }
  ]
}

// 方法
const loadDashboardList = async () => {
  try {
    loading.value = true
    const params = {
      page: currentPage.value,
      page_size: pageSize.value
    }

    if (filterForm.search) {
      params.search = filterForm.search
    }

    const response = await dashboardAPI.getList(params)
    dashboardList.value = response.dashboards || []
    total.value = response.total || 0
  } catch (error) {
    ElMessage.error('获取表盘列表失败')
  } finally {
    loading.value = false
  }
}

const handleSearch = () => {
  currentPage.value = 1
  loadDashboardList()
}

const resetFilter = () => {
  filterForm.search = ''
  handleSearch()
}

const handleSizeChange = (size) => {
  pageSize.value = size
  loadDashboardList()
}

const handleCurrentChange = (page) => {
  currentPage.value = page
  loadDashboardList()
}

const createDashboard = () => {
  isEdit.value = false
  dashboardForm.id = null
  dashboardForm.name = ''
  dashboardForm.description = ''
  dashboardForm.is_public = false
  showDialog.value = true
}

const editDashboard = (dashboard) => {
  isEdit.value = true
  dashboardForm.id = dashboard.id
  dashboardForm.name = dashboard.name
  dashboardForm.description = dashboard.description
  dashboardForm.is_public = dashboard.is_public
  showDialog.value = true
}

const saveDashboard = async () => {
  try {
    await formRef.value.validate()
    saving.value = true

    const data = {
      name: dashboardForm.name,
      description: dashboardForm.description,
      is_public: dashboardForm.is_public
    }

    if (isEdit.value) {
      await dashboardAPI.update(dashboardForm.id, data)
      ElMessage.success('表盘更新成功')
    } else {
      await dashboardAPI.create(data)
      ElMessage.success('表盘创建成功')
    }

    showDialog.value = false
    loadDashboardList()
  } catch (error) {
    if (error.response?.data?.error) {
      ElMessage.error(error.response.data.error)
    } else {
      ElMessage.error(isEdit.value ? '更新表盘失败' : '创建表盘失败')
    }
  } finally {
    saving.value = false
  }
}

const deleteDashboard = async (dashboard) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除表盘 "${dashboard.name}" 吗？此操作不可恢复。`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await dashboardAPI.delete(dashboard.id)
    ElMessage.success('表盘删除成功')
    loadDashboardList()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除表盘失败')
    }
  }
}

const openDashboard = (dashboard) => {
  router.push(`/main/dashboards/${dashboard.id}`)
}

const formatDate = (dateString) => {
  if (!dateString) return ''
  return new Date(dateString).toLocaleString('zh-CN')
}

// 生命周期
onMounted(() => {
  loadDashboardList()
})
</script>

<style scoped>
.dashboard-list {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.filter-form {
  margin-bottom: 20px;
}

.dashboard-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 20px;
  margin-bottom: 20px;
}

.dashboard-card {
  background: white;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  overflow: hidden;
  cursor: pointer;
  transition: all 0.3s ease;
  position: relative;
}

.dashboard-card:hover {
  border-color: #409eff;
  box-shadow: 0 4px 12px rgba(64, 158, 255, 0.15);
  transform: translateY(-2px);
}

.dashboard-cover {
  height: 120px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
}

.dashboard-icon {
  font-size: 48px;
  color: white;
}

.dashboard-info {
  padding: 16px;
}

.dashboard-title {
  margin: 0 0 8px 0;
  font-size: 16px;
  font-weight: 600;
  color: #303133;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.dashboard-description {
  margin: 0 0 12px 0;
  font-size: 14px;
  color: #606266;
  line-height: 1.4;
  height: 40px;
  overflow: hidden;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.dashboard-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  font-size: 12px;
  color: #909399;
}

.dashboard-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding-top: 12px;
  border-top: 1px solid #f0f0f0;
}

.dashboard-author {
  font-size: 12px;
  color: #606266;
}

.dashboard-actions {
  position: absolute;
  top: 8px;
  right: 8px;
  display: flex;
  gap: 4px;
  opacity: 0;
  transition: opacity 0.3s ease;
}

.dashboard-card:hover .dashboard-actions {
  opacity: 1;
}

.create-card {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 280px;
  border: 2px dashed #dcdfe6;
  background: #fafafa;
}

.create-card:hover {
  border-color: #409eff;
  background: #f0f9ff;
}

.create-content {
  text-align: center;
  color: #909399;
}

.create-icon {
  font-size: 48px;
  margin-bottom: 16px;
}

.create-content h3 {
  margin: 0 0 8px 0;
  color: #606266;
}

.create-content p {
  margin: 0;
  font-size: 14px;
}

.pagination {
  text-align: right;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}
</style>