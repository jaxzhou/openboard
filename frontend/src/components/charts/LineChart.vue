<template>
  <div class="line-chart">
    <canvas ref="chartCanvas"></canvas>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, watch, nextTick } from 'vue'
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

const defaultConfig = {
  responsive: true,
  maintainAspectRatio: false,
  plugins: {
    legend: {
      display: true,
      position: 'top'
    },
    tooltip: {
      mode: 'index',
      intersect: false
    }
  },
  scales: {
    x: {
      display: true,
      grid: {
        display: false
      }
    },
    y: {
      display: true,
      grid: {
        display: true
      }
    }
  }
}

const initChart = () => {
  if (!chartCanvas.value || !props.data) return

  // 销毁现有图表
  if (chartInstance) {
    chartInstance.destroy()
  }

  const ctx = chartCanvas.value.getContext('2d')
  
  // 准备图表数据
  const chartData = {
    labels: props.data.labels || [],
    datasets: props.data.datasets || []
  }

  // 合并配置
  const mergedConfig = {
    ...defaultConfig,
    ...props.config,
    data: chartData
  }

  chartInstance = new Chart(ctx, {
    type: 'line',
    ...mergedConfig
  })
}

const updateChart = () => {
  if (!chartInstance) return

  chartInstance.data.labels = props.data.labels || []
  chartInstance.data.datasets = props.data.datasets || []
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
.line-chart {
  width: 100%;
  height: 100%;
  position: relative;
}

canvas {
  width: 100% !important;
  height: 100% !important;
}
</style>