<template>
  <div class="chart-preview" :style="{ height: height + 'px' }">
    <div v-if="loading" class="loading-container">
      <el-skeleton animated />
    </div>
    <div v-else-if="error" class="error-container">
      <el-result icon="warning" title="加载失败" :sub-title="error">
      </el-result>
    </div>
    <div v-else-if="!hasData" class="no-data-container">
      <el-empty description="暂无数据" :image-size="60">
      </el-empty>
    </div>
    <div v-else class="chart-container">
      <!-- 折线图 -->
      <VueUiXy
        v-if="chart?.chart_type === 'line'"
        :key="`line-${chart?.chart_config?.timestamp || Date.now()}`"
        :config="chartConfig"
        :dataset="chartData"
      />
      
      <!-- 垂直柱状图 -->
      <VueUiXy
        v-else-if="chart?.chart_type === 'bar' || chart?.chart_type === 'vertical_bar'"
        :key="`bar-${chart?.chart_config?.timestamp || Date.now()}`"
        :config="chartConfig"
        :dataset="chartData"
      />
      
      <!-- 水平柱状图 -->
      <VueUiHorizontalBar
        v-else-if="chart?.chart_type === 'horizontal_bar'"
        :key="`horizontal-bar-${chart?.chart_config?.timestamp || Date.now()}`"
        :config="chartConfig"
        :dataset="chartData"
      />
      
      <!-- 饼图 -->
      <VueUiDonut
        v-else-if="chart?.chart_type === 'pie'"
        :key="`pie-${chart?.chart_config?.timestamp || Date.now()}`"
        :config="chartConfig"
        :dataset="chartData"
      />
      
      <!-- 散点图 -->
      <VueUiScatter
        v-else-if="chart?.chart_type === 'scatter'"
        :key="`scatter-${chart?.chart_config?.timestamp || Date.now()}`"
        :config="chartConfig"
        :dataset="chartData"
      />
      
      <!-- 面积图 -->
      <VueUiXy
        v-else-if="chart?.chart_type === 'area'"
        :key="`area-${chart?.chart_config?.timestamp || Date.now()}`"
        :config="chartConfig"
        :dataset="chartData"
      />
      
      <!-- 雷达图 -->
      <VueUiRadar
        v-else-if="chart?.chart_type === 'radar'"
        :key="`radar-${chart?.chart_config?.timestamp || Date.now()}`"
        :config="chartConfig"
        :dataset="chartData"
      />
      
      <!-- 仪表盘 -->
      <VueUiGauge
        v-else-if="chart?.chart_type === 'gauge'"
        :key="`gauge-${chart?.chart_config?.timestamp || Date.now()}`"
        :config="chartConfig"
        :dataset="chartData"
      />
      
      <!-- 指标卡 -->
      <div v-else-if="chart?.chart_type === 'kpi'" class="kpi-container">
        <div class="kpi-value">{{ kpiValue }}</div>
        <div class="kpi-title">{{ chart?.title || 'KPI' }}</div>
        <div v-if="kpiTrend" class="kpi-trend" :class="kpiTrendClass">
          <el-icon><ArrowUp v-if="kpiTrend > 0" /><ArrowDown v-else /></el-icon>
          {{ Math.abs(kpiTrend) }}%
        </div>
      </div>
      
      <!-- 表格 -->
      <div v-else-if="chart?.chart_type === 'table'" class="table-container">
        <el-table :data="chartData" size="small" max-height="300">
          <el-table-column
            v-for="column in tableColumns"
            :key="column.prop"
            :prop="column.prop"
            :label="column.label"
            :width="column.width"
          />
        </el-table>
      </div>
      
      <!-- 默认占位 -->
      <div v-else class="placeholder">
        <el-icon size="48"><Picture /></el-icon>
        <p>不支持的图表类型</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { 
  VueUiXy, 
  VueUiHorizontalBar,
  VueUiDonut, 
  VueUiScatter,
  VueUiRadar,
  VueUiGauge
} from 'vue-data-ui'
import { ArrowUp, ArrowDown, Picture } from '@element-plus/icons-vue'
import { chartAPI } from '../services/api'
import { getChartConfigByType } from '../utils/chartConfigFactory.js'
import { getChartDataByType } from '../data/chartMockData.js'

const props = defineProps({
  chart: {
    type: Object,
    default: () => ({})
  },
  height: {
    type: Number,
    default: 300
  },
  previewMode: {
    type: Boolean,
    default: true
  }
})

const loading = ref(false)
const error = ref('')
const chartData = ref([])

// 计算属性
const hasData = computed(() => {
  if (!chartData.value) return false
  
  // 对于雷达图，数据是对象格式
  if (props.chart?.chart_type === 'radar') {
    return chartData.value.categories && chartData.value.series && 
           chartData.value.categories.length > 0 && chartData.value.series.length > 0
  }
  
  // 对于仪表盘，数据是对象格式
  if (props.chart?.chart_type === 'gauge') {
    return chartData.value.series && Array.isArray(chartData.value.series) && 
           chartData.value.series.length > 0 && typeof chartData.value.value === 'number'
  }
  
  // 对于其他图表，数据是数组格式
  return Array.isArray(chartData.value) && chartData.value.length > 0
})

const kpiValue = computed(() => {
  if (!hasData.value || !chartData.value[0]) return '0'
  const firstData = chartData.value[0]
  const valueKey = Object.keys(firstData).find(key => typeof firstData[key] === 'number')
  return valueKey ? firstData[valueKey].toLocaleString() : '0'
})

const kpiTrend = computed(() => {
  if (!hasData.value || chartData.value.length < 2) return null
  const current = chartData.value[0]
  const previous = chartData.value[1]
  const valueKey = Object.keys(current).find(key => typeof current[key] === 'number')
  if (!valueKey) return null
  
  const currentValue = current[valueKey]
  const previousValue = previous[valueKey]
  if (previousValue === 0) return null
  
  return ((currentValue - previousValue) / previousValue * 100).toFixed(1)
})

const kpiTrendClass = computed(() => {
  const trend = kpiTrend.value
  if (!trend) return ''
  return trend > 0 ? 'trend-up' : 'trend-down'
})

const tableColumns = computed(() => {
  if (!hasData.value || !chartData.value[0]) return []
  return Object.keys(chartData.value[0]).map(key => ({
    prop: key,
    label: key,
    width: 120
  }))
})

// 统一的图表配置
const chartConfig = computed(() => {
  return getChartConfigByType(
    props.chart?.chart_type || 'line',
    props.height,
    props.previewMode,
    props.chart?.chart_config || {}
  )
})

// 方法
const loadChartData = async () => {
  if (!props.chart?.id || props.previewMode) {
    // 预览模式使用模拟数据
   console.info('Chart changed, reloading data...', props.chart)
    generateMockData()
    return
  }

  try {
    loading.value = true
    error.value = ''
    
    const response = await chartAPI.executeChart(props.chart.id)
    chartData.value = response.data || []
  } catch (err) {
    console.error('加载图表数据失败:', err)
    error.value = '数据加载失败'
    // 在错误时也使用模拟数据
    generateMockData()
  } finally {
    loading.value = false
  }
}

const generateMockData = () => {
  const chartType = props.chart?.chart_type || 'line'
  chartData.value = getChartDataByType(chartType)
}

// 监听图表变化
watch(() => props.chart, () => {
  loadChartData()
}, { immediate: true, deep: true })

// 监听图表类型变化
watch(() => props.chart?.chart_type, (newType, oldType) => {
  if (newType !== oldType) {
    console.log('Chart type changed from', oldType, 'to', newType)
    loadChartData()
  }
})

// 监听图表配置变化
watch(() => props.chart?.chart_config, () => {
  console.log('Chart config changed')
}, { deep: true })

// 生命周期
onMounted(() => {
  loadChartData()
})
</script>

<style scoped>
.chart-preview {
  width: 100%;
  position: relative;
}

.loading-container,
.error-container,
.no-data-container {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
}

.chart-container {
  width: 100%;
  height: 100%;
  overflow: hidden;
  /* display: flex; */
  /* align-items: center;
  justify-content: center; */
}

/* 确保vue-data-ui图表组件正确适应容器 */
.chart-container :deep(div) {

  max-width: 100% !important;
  max-height: 100% !important;
}

.chart-container :deep(svg) {
  width: 100% !important;
  height: 100% !important;
  max-width: 100% !important;
  max-height: 100% !important;
}

.kpi-container {
  text-align: center;
  padding: 20px;
}

.kpi-value {
  font-size: 36px;
  font-weight: 700;
  color: #1f2937;
  margin-bottom: 8px;
}

.kpi-title {
  font-size: 16px;
  color: #6b7280;
  margin-bottom: 12px;
}

.kpi-trend {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 14px;
  font-weight: 600;
  padding: 4px 8px;
  border-radius: 4px;
}

.trend-up {
  color: #10b981;
  background: #10b98110;
}

.trend-down {
  color: #ef4444;
  background: #ef444410;
}

.table-container {
  width: 100%;
  height: 100%;
  overflow: auto;
}

.placeholder {
  text-align: center;
  color: #9ca3af;
}

.placeholder p {
  margin-top: 12px;
  font-size: 14px;
}
</style>