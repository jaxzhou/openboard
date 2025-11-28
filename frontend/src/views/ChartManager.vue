<template>
  <div class="chart-manager">
    <!-- 页面头部 -->
    <div class="manager-header">
      <div class="header-left">
        <h1>图表管理</h1>
        <p class="description">管理和创建可视化图表</p>
      </div>
      <div class="header-right">
        <el-button type="primary" @click="createNewChart">
          <el-icon><Plus /></el-icon>
          新建图表
        </el-button>
      </div>
    </div>

    <!-- 筛选和搜索 -->
    <div class="filter-section">
      <el-row :gutter="20">
        <el-col :span="8">
          <el-input
            v-model="searchQuery"
            placeholder="搜索图表名称..."
            clearable
            @input="handleSearch"
          >
            <template #prefix>
              <el-icon><Search /></el-icon>
            </template>
          </el-input>
        </el-col>
        <el-col :span="6">
          <el-select v-model="selectedChartType" placeholder="图表类型" clearable>
            <el-option label="全部" value="" />
            <el-option label="折线图" value="line" />
            <el-option label="柱状图" value="bar" />
            <el-option label="饼图" value="pie" />
            <el-option label="散点图" value="scatter" />
            <el-option label="表格" value="table" />
            <el-option label="指标卡" value="kpi" />
            <el-option label="仪表盘" value="gauge" />
            <el-option label="面积图" value="area" />
            <el-option label="雷达图" value="radar" />
          </el-select>
        </el-col>
        <el-col :span="6">
          <el-select v-model="sortBy" placeholder="排序方式">
            <el-option label="创建时间" value="created_at" />
            <el-option label="更新时间" value="updated_at" />
            <el-option label="名称" value="title" />
          </el-select>
        </el-col>
        <el-col :span="4">
          <el-button-group>
            <el-button :type="viewMode === 'grid' ? 'primary' : ''" @click="viewMode = 'grid'">
              <el-icon><Grid /></el-icon>
            </el-button>
            <el-button :type="viewMode === 'list' ? 'primary' : ''" @click="viewMode = 'list'">
              <el-icon><List /></el-icon>
            </el-button>
          </el-button-group>
        </el-col>
      </el-row>
    </div>

    <!-- 图表网格视图 -->
    <div v-if="viewMode === 'grid'" class="chart-grid" v-loading="loading">
      <div
        v-for="chart in filteredCharts"
        :key="chart.id"
        class="chart-card"
        @click="editChart(chart)"
      >
        <div class="chart-preview">
          <ChartPreview :chart="chart" :height="200" />
        </div>
        <div class="chart-info">
          <h3 class="chart-title">{{ chart.title }}</h3>
          <p class="chart-description">{{ chart.description || '暂无描述' }}</p>
          <div class="chart-meta">
            <el-tag size="small">{{ getChartTypeLabel(chart.chart_type) }}</el-tag>
            <span class="update-time">{{ formatDate(chart.updated_at) }}</span>
          </div>
        </div>
        <div class="chart-actions">
          <el-button size="small" type="primary" @click.stop="editChart(chart)">
            编辑
          </el-button>
          <el-button size="small" @click.stop="duplicateChart(chart)">
            复制
          </el-button>
          <el-dropdown @command="(cmd) => handleChartAction(cmd, chart)" @click.stop>
            <el-button size="small">
              更多<el-icon class="el-icon--right"><arrow-down /></el-icon>
            </el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="addToDashboard">添加到仪表盘</el-dropdown-item>
                <el-dropdown-item command="export">导出</el-dropdown-item>
                <el-dropdown-item command="share">分享</el-dropdown-item>
                <el-dropdown-item command="delete" divided>删除</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </div>

      <!-- 空状态 -->
      <div v-if="filteredCharts.length === 0" class="empty-state">
        <el-empty description="暂无图表">
          <el-button type="primary" @click="createNewChart">创建第一个图表</el-button>
        </el-empty>
      </div>
    </div>

    <!-- 图表列表视图 -->
    <div v-else class="chart-list" v-loading="loading">
      <el-table :data="filteredCharts" style="width: 100%">
        <el-table-column prop="title" label="图表名称" min-width="200">
          <template #default="{ row }">
            <div class="chart-name-cell">
              <div class="chart-title">{{ row.title }}</div>
              <div class="chart-description">{{ row.description || '暂无描述' }}</div>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="chart_type" label="类型" width="120">
          <template #default="{ row }">
            <el-tag size="small">{{ getChartTypeLabel(row.chart_type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="updated_at" label="更新时间" width="180">
          <template #default="{ row }">
            {{ formatDate(row.updated_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200">
          <template #default="{ row }">
            <el-button size="small" type="primary" @click="editChart(row)">编辑</el-button>
            <el-button size="small" @click="duplicateChart(row)">复制</el-button>
            <el-button size="small" type="danger" @click="deleteChart(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 空状态 -->
      <div v-if="filteredCharts.length === 0" class="empty-state">
        <el-empty description="暂无图表">
          <el-button type="primary" @click="createNewChart">创建第一个图表</el-button>
        </el-empty>
      </div>
    </div>



    <!-- 添加到仪表盘对话框 -->
    <el-dialog v-model="showAddToDashboard" title="添加到仪表盘" width="600px">
      <el-form :model="addToDashboardForm" label-width="100px">
        <el-form-item label="选择仪表盘">
          <el-select v-model="addToDashboardForm.dashboardId" placeholder="选择仪表盘" style="width: 100%">
            <el-option
              v-for="dashboard in dashboards"
              :key="dashboard.id"
              :label="dashboard.name"
              :value="dashboard.id"
            />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAddToDashboard = false">取消</el-button>
        <el-button type="primary" @click="confirmAddToDashboard">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Search, Grid, List, ArrowDown } from '@element-plus/icons-vue'
import ChartPreview from '../components/ChartPreview.vue'
import { chartAPI, dashboardAPI } from '../services/api'

// 响应式数据
const router = useRouter()
const loading = ref(false)
const charts = ref([])
const dashboards = ref([])
const searchQuery = ref('')
const selectedChartType = ref('')
const sortBy = ref('updated_at')
const viewMode = ref('grid')
const showAddToDashboard = ref(false)

const addToDashboardForm = reactive({
  chartId: null,
  dashboardId: null
})

// 计算属性
const filteredCharts = computed(() => {
  let result = Array.isArray(charts.value) ? charts.value : []

  // 搜索过滤
  if (searchQuery.value) {
    result = result.filter(chart =>
      chart && chart.title && chart.title.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
      (chart && chart.description && chart.description.toLowerCase().includes(searchQuery.value.toLowerCase()))
    )
  }

  // 类型过滤
  if (selectedChartType.value) {
    result = result.filter(chart => chart && chart.chart_type === selectedChartType.value)
  }

  // 排序
  result.sort((a, b) => {
    if (!a || !b) return 0
    switch (sortBy.value) {
      case 'title':
        return (a.title || '').localeCompare(b.title || '')
      case 'created_at':
        return new Date(b.created_at || 0) - new Date(a.created_at || 0)
      case 'updated_at':
      default:
        return new Date(b.updated_at || 0) - new Date(a.updated_at || 0)
    }
  })
  console.info(result);

  return result
})

// 方法
const loadCharts = async () => {
  try {
    loading.value = true
    const response = await chartAPI.getList({ page: 1, page_size: 1000 })
    console.log('API Response:', response) // 调试日志
    charts.value = Array.isArray(response.charts) ? response.charts : []
  } catch (error) {
    console.error('获取图表列表失败:', error)
    ElMessage.error('获取图表列表失败')
    charts.value = [] // 确保在错误时设置为空数组
  } finally {
    loading.value = false
  }
}

const loadDashboards = async () => {
  try {
    const response = await dashboardAPI.getList({ page: 1, page_size: 1000 })
    dashboards.value = response.dashboards || []
  } catch (error) {
    console.error('获取仪表盘列表失败:', error)
  }
}

const createNewChart = () => {
  // 使用路由导航到创建页面
  router.push('/main/charts/create')
}

const editChart = (chart) => {
  // 使用路由导航到编辑页面
  router.push(`/main/charts/${chart.id}/edit`)
}

const duplicateChart = async (chart) => {
  try {
    const newChart = {
      ...chart,
      title: `${chart.title} (副本)`,
      id: null
    }
    delete newChart.created_at
    delete newChart.updated_at
    
    await chartAPI.create(newChart)
    ElMessage.success('图表复制成功')
    loadCharts()
  } catch (error) {
    ElMessage.error('图表复制失败')
  }
}

const deleteChart = async (chart) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除图表 "${chart.title}" 吗？`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await chartAPI.delete(chart.id)
    ElMessage.success('图表删除成功')
    loadCharts()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('图表删除失败')
    }
  }
}

const handleChartAction = async (command, chart) => {
  switch (command) {
    case 'addToDashboard':
      addToDashboardForm.chartId = chart.id
      addToDashboardForm.dashboardId = null
      showAddToDashboard.value = true
      break
    case 'export':
      exportChart(chart)
      break
    case 'share':
      shareChart(chart)
      break
    case 'delete':
      deleteChart(chart)
      break
  }
}

const confirmAddToDashboard = async () => {
  try {
    await chartAPI.addToDashboard(addToDashboardForm.chartId, addToDashboardForm.dashboardId)
    ElMessage.success('图表已添加到仪表盘')
    showAddToDashboard.value = false
  } catch (error) {
    ElMessage.error('添加到仪表盘失败')
  }
}

const exportChart = (chart) => {
  const dataStr = JSON.stringify(chart, null, 2)
  const dataUri = 'data:application/json;charset=utf-8,'+ encodeURIComponent(dataStr)
  
  const exportFileDefaultName = `${chart.title}.json`
  
  const linkElement = document.createElement('a')
  linkElement.setAttribute('href', dataUri)
  linkElement.setAttribute('download', exportFileDefaultName)
  linkElement.click()
  
  ElMessage.success('图表导出成功')
}

const shareChart = (chart) => {
  const shareUrl = `${window.location.origin}/charts/${chart.id}`
  navigator.clipboard.writeText(shareUrl).then(() => {
    ElMessage.success('分享链接已复制到剪贴板')
  }).catch(() => {
    ElMessage.error('复制失败')
  })
}



const handleSearch = () => {
  // 搜索逻辑已在计算属性中处理
}

const getChartTypeLabel = (type) => {
  const typeMap = {
    line: '折线图',
    bar: '柱状图',
    pie: '饼图',
    scatter: '散点图',
    table: '表格',
    kpi: '指标卡',
    gauge: '仪表盘',
    area: '面积图',
    radar: '雷达图'
  }
  return typeMap[type] || type
}

const formatDate = (dateString) => {
  if (!dateString) return ''
  return new Date(dateString).toLocaleString('zh-CN')
}

// 生命周期
onMounted(() => {
  loadCharts()
  loadDashboards()
})
</script>

<style scoped>
.chart-manager {
  padding: 24px;
  background: #f5f7fa;
  min-height: 100vh;
}

.manager-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 24px;
}

.header-left h1 {
  margin: 0 0 8px 0;
  font-size: 28px;
  font-weight: 700;
  color: #1f2937;
}

.description {
  margin: 0;
  color: #6b7280;
  font-size: 16px;
}

.filter-section {
  background: white;
  padding: 20px;
  border-radius: 12px;
  margin-bottom: 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.chart-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
  gap: 20px;
}

.chart-card {
  background: white;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  transition: all 0.3s ease;
  cursor: pointer;
}

.chart-card:hover {
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.12);
  transform: translateY(-2px);
}

.chart-preview {
  height: 200px;
  background: #f9fafb;
  border-bottom: 1px solid #e5e7eb;
}

.chart-info {
  padding: 16px;
}

.chart-title {
  margin: 0 0 8px 0;
  font-size: 16px;
  font-weight: 600;
  color: #1f2937;
}

.chart-description {
  margin: 0 0 12px 0;
  font-size: 14px;
  color: #6b7280;
  line-height: 1.4;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.chart-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.update-time {
  font-size: 12px;
  color: #9ca3af;
}

.chart-actions {
  padding: 0 16px 16px 16px;
  display: flex;
  gap: 8px;
}

.chart-list {
  background: white;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.chart-name-cell .chart-title {
  font-weight: 600;
  color: #1f2937;
}

.chart-name-cell .chart-description {
  font-size: 12px;
  color: #6b7280;
  margin-top: 4px;
}

.empty-state {
  grid-column: 1 / -1;
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 300px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .chart-manager {
    padding: 16px;
  }
  
  .manager-header {
    flex-direction: column;
    gap: 16px;
  }
  
  .filter-section .el-row {
    --el-row-gutter: 12px;
  }
  
  .chart-grid {
    grid-template-columns: 1fr;
  }
}
</style>