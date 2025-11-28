<template>
  <div class="chart-widget" :class="{ 'chart-loading': loading }">
    <!-- 图表头部 -->
    <div class="chart-header">
      <div class="chart-title">
        <h4>{{ chart.title }}</h4>
        <p v-if="chart.description">{{ chart.description }}</p>
      </div>
      <div class="chart-actions">
        <el-button 
          size="small" 
          text 
          @click="refreshChart"
          :loading="refreshing"
          title="刷新"
        >
          <el-icon><Refresh /></el-icon>
        </el-button>
        <el-button 
          size="small" 
          text 
          @click="$emit('edit', chart)"
          title="编辑"
        >
          <el-icon><Edit /></el-icon>
        </el-button>
        <el-button 
          size="small" 
          text 
          @click="$emit('delete', chart)"
          title="删除"
          type="danger"
        >
          <el-icon><Delete /></el-icon>
        </el-button>
      </div>
    </div>

    <!-- 图表内容 -->
    <div class="chart-content" ref="chartContainer">
      <!-- 加载状态 -->
      <div v-if="loading" class="chart-loading-overlay">
        <el-icon class="is-loading"><Loading /></el-icon>
        <span>加载中...</span>
      </div>

      <!-- 错误状态 -->
      <div v-else-if="error" class="chart-error">
        <el-icon><Warning /></el-icon>
        <span>{{ error }}</span>
        <el-button v-if="error !== '请配置图表数据源'" size="small" @click="loadData">重试</el-button>
        <el-button v-else size="small" type="primary" @click="$emit('edit', chart)">配置数据</el-button>
      </div>

      <!-- 图表渲染 -->
      <div v-else-if="chartData" class="chart-render">
        <!-- 折线图 -->
        <LineChart 
          v-if="chart.chart_type === 'line'"
          :data="chartData"
          :config="chart.chart_config"
          :container-size="containerSize"
        />

        <!-- 柱状图 -->
        <BarChart 
          v-else-if="chart.chart_type === 'bar'"
          :data="chartData"
          :config="chart.chart_config"
          :container-size="containerSize"
        />

        <!-- 饼图 -->
        <PieChart 
          v-else-if="chart.chart_type === 'pie'"
          :data="chartData"
          :config="chart.chart_config"
          :container-size="containerSize"
        />

        <!-- 表格 -->
        <TableChart 
          v-else-if="chart.chart_type === 'table'"
          :data="chartData"
          :config="chart.chart_config"
        />

        <!-- 指标卡 -->
        <CardChart 
          v-else-if="chart.chart_type === 'card'"
          :data="chartData"
          :config="chart.chart_config"
        />

        <!-- 仪表盘 -->
        <GaugeChart 
          v-else-if="chart.chart_type === 'gauge'"
          :data="chartData"
          :config="chart.chart_config"
          :container-size="containerSize"
        />

        <!-- 不支持的图表类型 -->
        <div v-else class="chart-unsupported">
          <el-icon><Warning /></el-icon>
          <span>不支持的图表类型：{{ chart.chart_type }}</span>
        </div>
      </div>

      <!-- 无数据状态 -->
      <div v-else class="chart-no-data">
        <el-empty description="暂无数据" />
      </div>
    </div>

    <!-- 图表底部信息 -->
    <div v-if="chartData && !loading" class="chart-footer">
      <div class="chart-stats">
        <span v-if="chartData.total" class="stat-item">
          共 {{ chartData.total }} 条数据
        </span>
        <span v-if="executionTime" class="stat-item">
          执行时间：{{ executionTime }}ms
        </span>
        <span v-if="fromCache" class="stat-item cache-hit">
          来自缓存
        </span>
      </div>
      <div class="chart-time">
        {{ formatDate(lastUpdateTime) }}
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, onUnmounted, nextTick, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh, Edit, Delete, Loading, Warning } from '@element-plus/icons-vue'
import { dashboardAPI } from '../services/api'

// 导入图表组件
import LineChart from './charts/LineChart.vue'
import BarChart from './charts/BarChart.vue'
import PieChart from './charts/PieChart.vue'
import TableChart from './charts/TableChart.vue'
import CardChart from './charts/CardChart.vue'
import GaugeChart from './charts/GaugeChart.vue'

const props = defineProps({
  chart: {
    type: Object,
    required: true
  },
  editMode: {
    type: Boolean,
    default: false
  },
  globalFilters: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['edit', 'delete', 'refresh', 'filter'])

// 响应式数据
const loading = ref(false)
const refreshing = ref(false)
const error = ref('')
const chartData = ref(null)
const executionTime = ref(0)
const fromCache = ref(false)
const lastUpdateTime = ref(null)
const chartContainer = ref(null)
const containerSize = reactive({ width: 0, height: 0 })

// 自动刷新定时器
let refreshTimer = null

// 计算属性
const chartHeight = computed(() => {
  return props.chart.height * 80 // 每个高度单位80px
})

// 方法
const loadData = async (isRefresh = false) => {
  try {
    if (isRefresh) {
      refreshing.value = true
    } else {
      loading.value = true
    }
    error.value = ''

    // 检查图表是否有有效的查询配置
    if (!props.chart.query_id && (!props.chart.query_config || Object.keys(props.chart.query_config).length === 0)) {
      // 新创建的图表，显示配置提示
      error.value = '请配置图表数据源'
      return
    }

    const response = await dashboardAPI.executeChartQuery(props.chart.id)
    
    chartData.value = response.data
    executionTime.value = response.execution_time || 0
    fromCache.value = response.from_cache || false
    lastUpdateTime.value = new Date()

  } catch (err) {
    console.error('加载图表数据失败:', err)
    error.value = err.response?.data?.error || '加载图表数据失败'
    // 只在刷新时显示错误消息，避免初始加载时的干扰
    if (isRefresh) {
      ElMessage.error('加载图表数据失败')
    }
  } finally {
    loading.value = false
    refreshing.value = false
  }
}

const refreshChart = () => {
  loadData(true)
  emit('refresh', props.chart)
}

const updateContainerSize = () => {
  if (chartContainer.value) {
    const rect = chartContainer.value.getBoundingClientRect()
    containerSize.width = rect.width
    containerSize.height = rect.height
  }
}

const formatDate = (date) => {
  if (!date) return ''
  return new Date(date).toLocaleString('zh-CN')
}

const setupAutoRefresh = () => {
  if (refreshTimer) {
    clearInterval(refreshTimer)
  }

  if (props.chart.refresh_interval > 0) {
    refreshTimer = setInterval(() => {
      loadData(true)
    }, props.chart.refresh_interval * 1000)
  }
}

// 生命周期
onMounted(async () => {
  await nextTick()
  updateContainerSize()
  loadData()
  setupAutoRefresh()

  // 监听窗口大小变化
  window.addEventListener('resize', updateContainerSize)
})

onUnmounted(() => {
  if (refreshTimer) {
    clearInterval(refreshTimer)
  }
  window.removeEventListener('resize', updateContainerSize)
})

// 监听图表配置变化
watch(() => props.chart.chart_type, () => {
  loadData()
})

watch(() => props.chart.refresh_interval, () => {
  setupAutoRefresh()
})
</script>

<style scoped>
.chart-widget {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: white;
  border-radius: 8px;
  overflow: hidden;
  position: relative;
}

.chart-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  padding: 12px 16px;
  border-bottom: 1px solid #f0f0f0;
  background: #fafafa;
}

.chart-title h4 {
  margin: 0 0 4px 0;
  font-size: 14px;
  font-weight: 600;
  color: #303133;
  line-height: 1.2;
}

.chart-title p {
  margin: 0;
  font-size: 12px;
  color: #909399;
  line-height: 1.3;
}

.chart-actions {
  display: flex;
  gap: 4px;
  opacity: 0;
  transition: opacity 0.3s ease;
}

.chart-widget:hover .chart-actions {
  opacity: 1;
}

.chart-content {
  flex: 1;
  padding: 16px;
  position: relative;
  min-height: 200px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.chart-loading-overlay {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  color: #909399;
}

.chart-loading-overlay .el-icon {
  font-size: 24px;
}

.chart-error {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  color: #f56c6c;
  text-align: center;
}

.chart-error .el-icon {
  font-size: 32px;
}

.chart-render {
  width: 100%;
  height: 100%;
}

.chart-unsupported,
.chart-no-data {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  color: #909399;
  text-align: center;
}

.chart-unsupported .el-icon {
  font-size: 32px;
}

.chart-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 16px;
  border-top: 1px solid #f0f0f0;
  background: #fafafa;
  font-size: 12px;
  color: #909399;
}

.chart-stats {
  display: flex;
  gap: 12px;
}

.stat-item {
  display: flex;
  align-items: center;
  gap: 4px;
}

.stat-item.cache-hit {
  color: #67c23a;
}

.chart-time {
  color: #909399;
}

.chart-loading {
  pointer-events: none;
}
</style>