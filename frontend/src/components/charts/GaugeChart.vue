<template>
  <div class="gauge-chart">
    <canvas ref="chartCanvas"></canvas>
    <div class="gauge-center">
      <div class="gauge-value">{{ formattedValue }}</div>
      <div class="gauge-label">{{ label }}</div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, watch, nextTick, computed } from 'vue'
import { Chart, registerables } from 'chart.js'

Chart.register(...registerables)

const props = defineProps({
  data: {
    type: Object,
    required: true
  },
  config: {
    type: Object,
    default: () => ({})
  }
})

const chartCanvas = ref(null)
let chartInstance = null

// 计算仪表盘数值
const value = computed(() => {
  if (props.data.value !== undefined) {
    return props.data.value
  }
  if (props.data.data && props.data.data.length > 0) {
    const firstRow = props.data.data[0]
    const numericFields = Object.keys(firstRow).filter(key => 
      typeof firstRow[key] === 'number'
    )
    if (numericFields.length > 0) {
      return firstRow[numericFields[0]]
    }
  }
  return 0
})

// 格式化数值
const formattedValue = computed(() => {
  const val = value.value
  if (typeof val === 'number') {
    return val.toFixed(1)
  }
  return val
})

// 标签
const label = computed(() => {
  return props.config.label || props.data.label || '数值'
})

// 最大值
const maxValue = computed(() => {
  return props.config.max || props.data.max || 100
})

// 最小值
const minValue = computed(() => {
  return props.config.min || props.data.min || 0
})

// 颜色配置
const getColor = (value) => {
  const percentage = (value - minValue.value) / (maxValue.value - minValue.value)
  
  if (props.config.colors) {
    const colors = props.config.colors
    if (percentage < 0.3) return colors.low || '#67c23a'
    if (percentage < 0.7) return colors.medium || '#e6a23c'
    return colors.high || '#f56c6c'
  }
  
  // 默认颜色
  if (percentage < 0.3) return '#67c23a'
  if (percentage < 0.7) return '#e6a23c'
  return '#f56c6c'
}

const initChart = () => {
  if (!chartCanvas.value) return

  // 销毁现有图表
  if (chartInstance) {
    chartInstance.destroy()
  }

  const ctx = chartCanvas.value.getContext('2d')
  const val = value.value
  const max = maxValue.value
  const min = minValue.value
  
  // 计算角度
  const percentage = (val - min) / (max - min)
  const angle = percentage * 270 - 135 // 从-135度到135度
  
  // 创建仪表盘数据
  const data = {
    datasets: [{
      data: [val, max - val],
      backgroundColor: [getColor(val), '#e0e0e0'],
      borderWidth: 0,
      circumference: 270,
      rotation: 225
    }]
  }

  chartInstance = new Chart(ctx, {
    type: 'doughnut',
    data: data,
    options: {
      responsive: true,
      maintainAspectRatio: false,
      cutout: '75%',
      plugins: {
        legend: {
          display: false
        },
        tooltip: {
          enabled: false
        }
      },
      animation: {
        animateRotate: true,
        animateScale: false
      }
    }
  })
}

const updateChart = () => {
  if (!chartInstance) return

  const val = value.value
  const max = maxValue.value
  const min = minValue.value
  
  chartInstance.data.datasets[0].data = [val, max - val]
  chartInstance.data.datasets[0].backgroundColor = [getColor(val), '#e0e0e0']
  chartInstance.update()
}

watch(() => props.data, updateChart, { deep: true })
watch(() => props.config, () => {
  initChart()
}, { deep: true })

onMounted(() => {
  nextTick(() => {
    initChart()
  })
})

onUnmounted(() => {
  if (chartInstance) {
    chartInstance.destroy()
  }
})
</script>

<style scoped>
.gauge-chart {
  width: 100%;
  height: 100%;
  position: relative;
  display: flex;
  align-items: center;
  justify-content: center;
}

canvas {
  width: 100% !important;
  height: 100% !important;
}

.gauge-center {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  text-align: center;
  pointer-events: none;
}

.gauge-value {
  font-size: 24px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 4px;
}

.gauge-label {
  font-size: 12px;
  color: #909399;
}
</style>