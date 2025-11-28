<template>
  <div class="dashboard-detail">
    <!-- 表盘头部信息 -->
    <div class="dashboard-header">
      <div class="header-info">
        <h1 class="dashboard-title">{{ dashboard?.name }}</h1>
        <p class="dashboard-description">{{ dashboard?.description || '暂无描述' }}</p>
        <div class="dashboard-meta">
          <span class="author">创建者：{{ dashboard?.user?.username }}</span>
          <span class="time">更新时间：{{ formatDate(dashboard?.updated_at) }}</span>
          <el-tag v-if="dashboard?.is_public" type="success" size="small">公开</el-tag>
        </div>
      </div>
      <div class="header-actions">
        <el-button @click="showChartSelector = true" type="primary">
          <el-icon><Plus /></el-icon>
          添加图表
        </el-button>
        <el-button @click="editDashboard">
          <el-icon><Edit /></el-icon>
          编辑表盘
        </el-button>
      </div>
    </div>

    <!-- 增强的图表网格布局 -->
    <div class="dashboard-content" v-loading="loading">
      <!-- 仪表盘工具栏 -->
      <div class="dashboard-toolbar">
        <div class="toolbar-left">
          <el-button-group>
            <el-button 
              :type="editMode ? 'primary' : 'default'"
              @click="toggleEditMode"
              :icon="editMode ? View : Edit"
            >
              {{ editMode ? '预览模式' : '编辑模式' }}
            </el-button>
            <el-button @click="refreshAllCharts" :loading="refreshingAll">
              <el-icon><Refresh /></el-icon>
              刷新全部
            </el-button>
            <el-button @click="showFilterDialog = true">
              <el-icon><Filter /></el-icon>
              全局过滤器
            </el-button>
          </el-button-group>
        </div>
        <div class="toolbar-right">
          <el-dropdown @command="handleToolbarCommand">
            <el-button>
              更多操作<el-icon class="el-icon--right"><arrow-down /></el-icon>
            </el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="export">导出图表</el-dropdown-item>
                <el-dropdown-item command="share">分享表盘</el-dropdown-item>
                <el-dropdown-item command="theme">主题设置</el-dropdown-item>
                <el-dropdown-item command="layout" divided>布局模板</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </div>

      <!-- 全局过滤器 -->
      <div v-if="globalFilters.length > 0" class="global-filters">
        <el-tag
          v-for="filter in globalFilters"
          :key="filter.key"
          closable
          @close="removeGlobalFilter(filter)"
          class="filter-tag"
        >
          {{ filter.label }}: {{ filter.value }}
        </el-tag>
      </div>

      <!-- Vue Grid Layout 图表布局 -->
      <div 
        class="chart-grid-container"
        :class="{ 'edit-mode': editMode }"
      >
        <grid-layout
          v-model:layout="layout"
          :col-num="12"
          :row-height="80"
          :is-draggable="editMode"
          :is-resizable="editMode"
          :is-mirrored="false"
          :vertical-compact="true"
          :margin="[16, 16]"
          :use-css-transforms="true"
          @layout-updated="layoutUpdated"
          @breakpoint-changed="breakpointChanged"
        >
          <grid-item
            v-for="item in layout"
            :key="item.i"
            :x="item.x"
            :y="item.y"
            :w="item.w"
            :h="item.h"
            :i="item.i"
            :class="{ 'chart-selected': selectedChartId === item.i }"
            @click="selectChart(item.chart)"
          >
            <div class="chart-widget-container">
              <!-- 编辑模式下的操作按钮 -->
              <div v-if="editMode" class="chart-widget-actions">
                <el-button-group size="small">
                  <el-button @click.stop="editChart(item.chart)" type="primary">
                    <el-icon><Edit /></el-icon>
                  </el-button>
                  <el-button @click.stop="refreshChart(item.chart)">
                    <el-icon><Refresh /></el-icon>
                  </el-button>
                  <el-button @click.stop="removeChart(item.chart)" type="danger">
                    <el-icon><Delete /></el-icon>
                  </el-button>
                </el-button-group>
              </div>

              <!-- 图表组件 -->
              <ChartWidget 
                :chart="item.chart"
                :edit-mode="editMode"
                :global-filters="globalFilters"
                @edit="editChart"
                @delete="removeChart"
                @refresh="refreshChart"
                @filter="handleChartFilter"
              />
            </div>
          </grid-item>
        </grid-layout>

        <!-- 空状态 -->
        <div v-if="layout.length === 0" class="empty-state">
          <el-empty description="暂无图表">
            <el-button type="primary" @click="showChartSelector = true">
              添加第一个图表
            </el-button>
          </el-empty>
        </div>
      </div>
    </div>

    <!-- 图表选择器对话框 -->
    <el-dialog 
      v-model="showChartSelector" 
      title="选择要添加的图表" 
      width="1200px"
      :close-on-click-modal="false"
    >
      <div class="chart-selector">
        <!-- 搜索和筛选 -->
        <div class="selector-filters">
          <el-row :gutter="20">
            <el-col :span="8">
              <el-input
                v-model="chartSearchQuery"
                placeholder="搜索图表名称..."
                clearable
                @input="handleChartSearch"
              >
                <template #prefix>
                  <el-icon><Search /></el-icon>
                </template>
              </el-input>
            </el-col>
            <el-col :span="6">
              <el-select v-model="selectedChartType" placeholder="图表类型" clearable @change="handleChartSearch">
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
              <el-select v-model="chartSortBy" placeholder="排序方式" @change="handleChartSearch">
                <el-option label="创建时间" value="created_at" />
                <el-option label="更新时间" value="updated_at" />
                <el-option label="名称" value="title" />
              </el-select>
            </el-col>
          </el-row>
        </div>

        <!-- 图表网格 -->
        <div class="chart-selector-grid" v-loading="chartsLoading">
          <div
            v-for="chart in filteredAvailableCharts"
            :key="chart.id"
            class="chart-selector-card"
            :class="{ 'chart-selected': selectedCharts.has(chart.id) }"
            @click="toggleChartSelection(chart)"
          >
            <div class="chart-preview">
              <ChartPreview :chart="chart" :height="150" />
            </div>
            <div class="chart-info">
              <h4 class="chart-title">{{ chart.title }}</h4>
              <p class="chart-description">{{ chart.description || '暂无描述' }}</p>
              <div class="chart-meta">
                <el-tag size="small">{{ getChartTypeLabel(chart.chart_type) }}</el-tag>
                <span class="update-time">{{ formatDate(chart.updated_at) }}</span>
              </div>
            </div>
            <div class="chart-selector-actions">
              <el-button 
                size="small" 
                type="primary" 
                @click.stop="addChartToDashboard(chart)"
                :disabled="isChartInDashboard(chart.id)"
              >
                {{ isChartInDashboard(chart.id) ? '已添加' : '添加' }}
              </el-button>
            </div>
          </div>

          <!-- 空状态 -->
          <div v-if="filteredAvailableCharts.length === 0" class="empty-state">
            <el-empty description="暂无可添加的图表">
              <el-button type="primary" @click="createNewChart">
                创建新图表
              </el-button>
            </el-empty>
          </div>
        </div>

        <!-- 批量操作 -->
        <div class="chart-selector-footer">
          <div class="selected-info">
            已选择 {{ selectedCharts.size }} 个图表
          </div>
          <div class="selector-actions">
            <el-button @click="showChartSelector = false">取消</el-button>
            <el-button 
              type="primary" 
              @click="addSelectedChartsToDashboard"
              :disabled="selectedCharts.size === 0"
              :loading="addingCharts"
            >
              批量添加 ({{ selectedCharts.size }})
            </el-button>
          </div>
        </div>
      </div>
    </el-dialog>

    <!-- 布局模板对话框 -->
    <LayoutTemplates 
      ref="layoutTemplatesRef"
      :charts="charts"
      @apply="applyLayoutTemplate"
    />

    <!-- 主题配置对话框 -->
    <ThemeConfig 
      ref="themeConfigRef"
      @apply="applyTheme"
    />
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, watch, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { GridLayout, GridItem } from 'grid-layout-plus'
import { Plus, Edit, View, Refresh, Filter, ArrowDown, Delete, Search } from '@element-plus/icons-vue'
import ChartWidget from '../components/ChartWidget.vue'
import ChartPreview from '../components/ChartPreview.vue'
import ChartConfig from '../components/ChartConfig.vue'
import LayoutTemplates from '../components/LayoutTemplates.vue'
import ThemeConfig from '../components/ThemeConfig.vue'
import { dashboardAPI, queryAPI, metadataAPI, chartAPI } from '../services/api'

const route = useRoute()
const router = useRouter()

// 响应式数据
const loading = ref(false)
const refreshingAll = ref(false)
const dashboard = ref(null)
const charts = ref([])
const showFilterDialog = ref(false)
const queryList = ref([])
const metadataList = ref([])
const layoutTemplatesRef = ref()
const themeConfigRef = ref()

// Vue Grid Layout 相关
const layout = ref([])
const colNum = ref(12)
const rowHeight = ref(80)

// 编辑模式相关
const editMode = ref(false)
const selectedChartId = ref(null)
const globalFilters = ref([])

// 图表选择器相关
const showChartSelector = ref(false)
const chartsLoading = ref(false)
const addingCharts = ref(false)
const availableCharts = ref([])
const selectedCharts = new Set()
const chartSearchQuery = ref('')
const selectedChartType = ref('')
const chartSortBy = ref('updated_at')

// 计算属性
const filteredAvailableCharts = computed(() => {
  let result = Array.isArray(availableCharts.value) ? availableCharts.value : []

  // 过滤已添加到仪表盘的图表
  result = result.filter(chart => !isChartInDashboard(chart.id))

  // 搜索过滤
  if (chartSearchQuery.value) {
    result = result.filter(chart =>
      chart && chart.title && chart.title.toLowerCase().includes(chartSearchQuery.value.toLowerCase()) ||
      (chart && chart.description && chart.description.toLowerCase().includes(chartSearchQuery.value.toLowerCase()))
    )
  }

  // 类型过滤
  if (selectedChartType.value) {
    result = result.filter(chart => chart && chart.chart_type === selectedChartType.value)
  }

  // 排序
  result.sort((a, b) => {
    if (!a || !b) return 0
    switch (chartSortBy.value) {
      case 'title':
        return (a.title || '').localeCompare(b.title || '')
      case 'created_at':
        return new Date(b.created_at || 0) - new Date(a.created_at || 0)
      case 'updated_at':
      default:
        return new Date(b.updated_at || 0) - new Date(a.updated_at || 0)
    }
  })

  return result
})

// 方法
const loadDashboard = async () => {
  try {
    loading.value = true
    const response = await dashboardAPI.getDetail(route.params.id)
    dashboard.value = response.dashboard
    charts.value = response.dashboard.charts || []
    
    // 转换图表数据为 Vue Grid Layout 格式
    updateLayoutFromCharts()
  } catch (error) {
    ElMessage.error('获取表盘详情失败')
  } finally {
    loading.value = false
  }
}

const updateLayoutFromCharts = () => {
  layout.value = charts.value.map(chart => ({
    i: chart.id.toString(),
    x: chart.position_x || 0,
    y: chart.position_y || 0,
    w: chart.width || 6,
    h: chart.height || 4,
    chart: chart
  }))
}

const layoutUpdated = async (newLayout) => {
  try {
    // 更新本地图表数据
    newLayout.forEach(item => {
      const chart = charts.value.find(c => c.id.toString() === item.i)
      if (chart) {
        chart.position_x = item.x
        chart.position_y = item.y
        chart.width = item.w
        chart.height = item.h
      }
    })

    // 批量更新到后端
    const updates = newLayout.map(item => ({
      id: parseInt(item.i),
      position_x: item.x,
      position_y: item.y,
      width: item.w,
      height: item.h
    }))
    
    await dashboardAPI.batchUpdateCharts({ updates })
  } catch (error) {
    ElMessage.error('更新布局失败')
  }
}

const breakpointChanged = (newBreakpoint) => {
  console.log('Breakpoint changed:', newBreakpoint)
}

const isChartInDashboard = (chartId) => {
  return charts.value.some(chart => chart.id === chartId)
}

const loadAvailableCharts = async () => {
  try {
    chartsLoading.value = true
    const response = await chartAPI.getList({ page: 1, page_size: 1000 })
    availableCharts.value = Array.isArray(response.charts) ? response.charts : []
  } catch (error) {
    ElMessage.error('获取图表列表失败')
    availableCharts.value = []
  } finally {
    chartsLoading.value = false
  }
}

const toggleChartSelection = (chart) => {
  if (selectedCharts.has(chart.id)) {
    selectedCharts.delete(chart.id)
  } else {
    selectedCharts.add(chart.id)
  }
}

const addChartToDashboard = async (chart) => {
  try {
    // 计算新图表的位置
    let newX = 0
    let newY = 0
    
    // 查找空闲位置
    const occupied = new Set()
    layout.value.forEach(item => {
      for (let x = item.x; x < item.x + item.w; x++) {
        for (let y = item.y; y < item.y + item.h; y++) {
          occupied.add(`${x},${y}`)
        }
      }
    })
    
    // 找到第一个空闲位置
    for (let y = 0; y < 20; y++) {
      for (let x = 0; x < 12; x++) {
        if (!occupied.has(`${x},${y}`)) {
          newX = x
          newY = y
          break
        }
      }
      if (newX > 0 || newY > 0) break
    }

    // 添加图表到仪表盘
    await chartAPI.addToDashboard(chart.id, dashboard.value.id)
    
    // 重新加载仪表盘数据
    await loadDashboard()
    
    ElMessage.success('图表添加成功')
  } catch (error) {
    ElMessage.error('添加图表失败')
  }
}

const addSelectedChartsToDashboard = async () => {
  try {
    addingCharts.value = true
    
    for (const chartId of selectedCharts) {
      const chart = availableCharts.value.find(c => c.id === chartId)
      if (chart) {
        await addChartToDashboard(chart)
      }
    }
    
    // 清空选择
    selectedCharts.clear()
    
    // 关闭对话框
    showChartSelector.value = false
    
    ElMessage.success(`成功添加 ${selectedCharts.size} 个图表`)
  } catch (error) {
    ElMessage.error('批量添加图表失败')
  } finally {
    addingCharts.value = false
  }
}

const handleChartSearch = () => {
  // 搜索逻辑已在计算属性中处理
}

const createNewChart = () => {
  router.push('/main/charts/create')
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

const toggleEditMode = () => {
  editMode.value = !editMode.value
  if (!editMode.value) {
    selectedChartId.value = null
  }
}

const selectChart = (chart) => {
  if (editMode.value) {
    selectedChartId.value = selectedChartId.value === chart.id ? null : chart.id
  }
}

const refreshAllCharts = async () => {
  refreshingAll.value = true
  try {
    const promises = charts.value.map(chart => 
      dashboardAPI.executeChartQuery(chart.id).catch(error => {
        console.error(`刷新图表 ${chart.title} 失败:`, error)
      })
    )
    await Promise.all(promises)
    ElMessage.success('所有图表刷新完成')
  } catch (error) {
    ElMessage.error('批量刷新失败')
  } finally {
    refreshingAll.value = false
  }
}

const handleChartFilter = (filterData) => {
  // 处理图表过滤器，实现图表联动
  const existingFilterIndex = globalFilters.value.findIndex(f => f.key === filterData.key)
  if (existingFilterIndex >= 0) {
    globalFilters.value[existingFilterIndex] = filterData
  } else {
    globalFilters.value.push(filterData)
  }
}

const removeGlobalFilter = (filter) => {
  const index = globalFilters.value.indexOf(filter)
  if (index > -1) {
    globalFilters.value.splice(index, 1)
  }
}

const handleToolbarCommand = (command) => {
  switch (command) {
    case 'export':
      exportDashboard()
      break
    case 'share':
      shareDashboard()
      break
    case 'theme':
      showThemeDialog()
      break
    case 'layout':
      showLayoutTemplates()
      break
  }
}

const exportDashboard = () => {
  // 导出功能实现
  ElMessage.info('导出功能开发中...')
}

const shareDashboard = () => {
  // 分享功能实现
  const shareUrl = `${window.location.origin}/main/dashboards/${dashboard.value.id}`
  navigator.clipboard.writeText(shareUrl).then(() => {
    ElMessage.success('分享链接已复制到剪贴板')
  }).catch(() => {
    ElMessage.error('复制失败')
  })
}

const showThemeDialog = () => {
  themeConfigRef.value?.show()
}

const applyTheme = (themeData) => {
  // 保存主题配置到本地存储或后端
  localStorage.setItem('dashboard-theme', JSON.stringify(themeData))
  
  // 如果需要，可以发送到后端保存
  // dashboardAPI.saveTheme(dashboard.value.id, themeData)
}

const showLayoutTemplates = () => {
  layoutTemplatesRef.value?.show()
}

const applyLayoutTemplate = async (updatedCharts) => {
  try {
    // 批量更新图表位置
    const updates = updatedCharts.map(chart => ({
      id: chart.id,
      position_x: chart.position_x,
      position_y: chart.position_y,
      width: chart.width,
      height: chart.height
    }))
    
    await dashboardAPI.batchUpdateCharts({ updates })
    
    // 更新本地数据
    charts.value = updatedCharts
    
    ElMessage.success('布局模板应用成功')
  } catch (error) {
    ElMessage.error('应用布局模板失败')
  }
}

const loadQueryList = async () => {
  try {
    const response = await queryAPI.getList({ page: 1, page_size: 1000 })
    queryList.value = response.items || []
  } catch (error) {
    ElMessage.error('获取查询列表失败')
  }
}

const loadMetadataList = async () => {
  try {
    const response = await metadataAPI.getList({ page: 1, page_size: 1000 })
    metadataList.value = response.metadata || []
  } catch (error) {
    ElMessage.error('获取元数据列表失败')
  }
}

const editDashboard = () => {
  router.push(`/main/dashboards/${dashboard.value.id}/edit`)
}

const editChart = (chart) => {
  router.push(`/main/charts/${chart.id}/edit`)
}

const removeChart = async (chart) => {
  try {
    await ElMessageBox.confirm(
      `确定要从仪表盘中移除图表 "${chart.title}" 吗？`,
      '确认移除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )

    await dashboardAPI.deleteChart(chart.id)
    ElMessage.success('图表移除成功')
    loadDashboard()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('移除图表失败')
    }
  }
}

const refreshChart = async (chart) => {
  try {
    await dashboardAPI.executeChartQuery(chart.id)
    ElMessage.success('图表刷新成功')
  } catch (error) {
    ElMessage.error('图表刷新失败')
  }
}

const formatDate = (dateString) => {
  if (!dateString) return ''
  return new Date(dateString).toLocaleString('zh-CN')
}

// 生命周期
onMounted(() => {
  loadDashboard()
  loadQueryList()
  loadMetadataList()
  loadAvailableCharts()
})
</script>

<style scoped>
.dashboard-detail {
  padding: 20px;
  min-height: 100vh;
  background: #f5f7fa;
}

.dashboard-header {
  background: white;
  padding: 24px;
  border-radius: 12px;
  margin-bottom: 20px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.05);
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
}

.header-info {
  flex: 1;
}

.dashboard-title {
  margin: 0 0 8px 0;
  font-size: 28px;
  font-weight: 700;
  color: #1f2937;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.dashboard-description {
  margin: 0 0 16px 0;
  font-size: 16px;
  color: #6b7280;
  line-height: 1.6;
}

.dashboard-meta {
  display: flex;
  gap: 20px;
  align-items: center;
  font-size: 14px;
  color: #9ca3af;
}

.header-actions {
  display: flex;
  gap: 12px;
}

.dashboard-content {
  background: white;
  border-radius: 12px;
  min-height: 600px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.05);
  overflow: hidden;
}

.dashboard-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border-bottom: 1px solid #e5e7eb;
  background: #fafbfc;
}

.toolbar-left {
  display: flex;
  gap: 12px;
}

.toolbar-right {
  display: flex;
  gap: 12px;
}

.global-filters {
  padding: 12px 20px;
  border-bottom: 1px solid #e5e7eb;
  background: #f9fafb;
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.filter-tag {
  margin: 2px;
}

.chart-grid-container {
  padding: 20px;
  position: relative;
  min-height: 600px;
}

.chart-grid-container.edit-mode {
  background-image: 
    linear-gradient(rgba(0, 0, 0, 0.03) 1px, transparent 1px),
    linear-gradient(90deg, rgba(0, 0, 0, 0.03) 1px, transparent 1px);
  background-size: 20px 20px;
}

/* Vue Grid Layout 样式 */
.vue-grid-layout {
  background: transparent;
}

.vue-grid-item {
  transition: all 200ms ease;
  background: white;
  border: 2px solid transparent;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.vue-grid-item:hover {
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.12);
  transform: translateY(-2px);
}

.vue-grid-item.chart-selected {
  border-color: #3b82f6;
  box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.1);
}

.vue-grid-item.vue-draggable-dragging {
  transition: none;
  z-index: 1000;
}

.vue-grid-item.resizing {
  transition: none;
  z-index: 1000;
  opacity: 0.8;
}

.vue-grid-item .vue-resizable-handle {
  position: absolute;
  width: 20px;
  height: 20px;
  bottom: 0;
  right: 0;
  background: url('data:image/svg+xml;base64,PHN2ZyB3aWR0aD0iNiIgaGVpZ2h0PSI2IiB2aWV3Qm94PSIwIDAgNiA2IiBmaWxsPSJub25lIiB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciPgo8ZG90IGN4PSIxIiBjeT0iNSIgcj0iMSIgZmlsbD0iIzNiODJmNiIvPgo8ZG90IGN4PSI1IiBjeT0iMSIgcj0iMSIgZmlsbD0iIzNiODJmNiIvPgo8L3N2Zz4K');
  background-position: bottom right;
  padding: 0 3px 3px 0;
  background-repeat: no-repeat;
  background-origin: content-box;
  box-sizing: border-box;
  cursor: se-resize;
}

.chart-widget-container {
  width: 100%;
  height: 100%;
  position: relative;
}

.chart-widget-actions {
  position: absolute;
  top: 8px;
  right: 8px;
  z-index: 10;
  opacity: 0;
  transition: opacity 0.3s ease;
}

.vue-grid-item:hover .chart-widget-actions {
  opacity: 1;
}

/* 图表选择器样式 */
.chart-selector {
  max-height: 70vh;
  display: flex;
  flex-direction: column;
}

.selector-filters {
  padding: 16px 0;
  border-bottom: 1px solid #e5e7eb;
  margin-bottom: 16px;
}

.chart-selector-grid {
  flex: 1;
  overflow-y: auto;
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
  padding: 16px 0;
}

.chart-selector-card {
  background: white;
  border: 2px solid transparent;
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
  cursor: pointer;
  transition: all 0.3s ease;
}

.chart-selector-card:hover {
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.12);
  transform: translateY(-2px);
}

.chart-selector-card.chart-selected {
  border-color: #3b82f6;
  box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.1);
}

.chart-selector-card .chart-preview {
  height: 150px;
  background: #f9fafb;
  border-bottom: 1px solid #e5e7eb;
}

.chart-selector-card .chart-info {
  padding: 12px;
}

.chart-selector-card .chart-title {
  margin: 0 0 6px 0;
  font-size: 14px;
  font-weight: 600;
  color: #1f2937;
}

.chart-selector-card .chart-description {
  margin: 0 0 8px 0;
  font-size: 12px;
  color: #6b7280;
  line-height: 1.4;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.chart-selector-card .chart-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.chart-selector-card .update-time {
  font-size: 10px;
  color: #9ca3af;
}

.chart-selector-actions {
  padding: 0 12px 12px 12px;
}

.chart-selector-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 0 0 0;
  border-top: 1px solid #e5e7eb;
  margin-top: 16px;
}

.selected-info {
  font-size: 14px;
  color: #6b7280;
}

.empty-state {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 400px;
  grid-column: 1 / -1;
}

.query-info {
  margin-left: 12px;
  font-size: 12px;
  color: #909399;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .dashboard-detail {
    padding: 12px;
  }
  
  .dashboard-header {
    flex-direction: column;
    gap: 16px;
    padding: 20px;
  }
  
  .dashboard-title {
    font-size: 24px;
  }
  
  .dashboard-toolbar {
    flex-direction: column;
    gap: 12px;
    padding: 12px;
  }
  
  .chart-grid-container {
    padding: 12px;
  }
  
  .chart-grid {
    gap: 12px;
  }
}

/* 动画效果 */
@keyframes slideIn {
  from {
    opacity: 0;
    transform: translateY(20px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.chart-item {
  animation: slideIn 0.3s ease-out;
}

/* 深色主题支持 */
@media (prefers-color-scheme: dark) {
  .dashboard-detail {
    background: #1f2937;
  }
  
  .dashboard-header,
  .dashboard-content {
    background: #374151;
    color: #f9fafb;
  }
  
  .dashboard-title {
    color: #f9fafb;
  }
  
  .dashboard-toolbar {
    background: #4b5563;
    border-bottom-color: #6b7280;
  }
  
  .chart-item {
    background: #374151;
    border-color: #4b5563;
  }
}
</style>