<template>
  <div class="card-chart">
    <div class="card-content" :class="cardTheme">
      <div class="card-icon">
        <el-icon :size="32">
          <component :is="iconComponent" />
        </el-icon>
      </div>
      <div class="card-info">
        <div class="card-title">{{ title }}</div>
        <div class="card-value">{{ formattedValue }}</div>
        <div class="card-trend" v-if="showTrend">
          <span :class="trendClass">
            <el-icon><ArrowUp v-if="trend > 0" /><ArrowDown v-else /></el-icon>
            {{ Math.abs(trend) }}%
          </span>
          <span class="trend-label">{{ trendLabel }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { 
  ArrowUp, 
  ArrowDown, 
  TrendCharts, 
  DataBoard, 
  User, 
  Money,
  ShoppingCart,
  Document
} from '@element-plus/icons-vue'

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

// 图标映射
const iconMap = {
  trend: TrendCharts,
  data: DataBoard,
  user: User,
  money: Money,
  cart: ShoppingCart,
  document: Document
}

// 计算标题
const title = computed(() => {
  return props.config.title || props.data.title || '统计卡片'
})

// 计算数值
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
  if (typeof value.value === 'number') {
    return value.value.toLocaleString()
  }
  return value.value
})

// 计算趋势
const trend = computed(() => {
  return props.data.trend || props.config.trend || 0
})

// 趋势标签
const trendLabel = computed(() => {
  return props.config.trendLabel || '较上期'
})

// 是否显示趋势
const showTrend = computed(() => {
  return props.config.showTrend !== false && trend.value !== 0
})

// 趋势样式类
const trendClass = computed(() => {
  return {
    'trend-up': trend.value > 0,
    'trend-down': trend.value < 0
  }
})

// 图标组件
const iconComponent = computed(() => {
  const iconName = props.config.icon || 'data'
  return iconMap[iconName] || DataBoard
})

// 卡片主题
const cardTheme = computed(() => {
  return `card-theme-${props.config.theme || 'default'}`
})
</script>

<style scoped>
.card-chart {
  width: 100%;
  height: 100%;
  padding: 16px;
}

.card-content {
  display: flex;
  align-items: center;
  height: 100%;
  padding: 20px;
  border-radius: 8px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  position: relative;
  overflow: hidden;
}

.card-content::before {
  content: '';
  position: absolute;
  top: 0;
  right: 0;
  width: 100px;
  height: 100px;
  background: rgba(255, 255, 255, 0.1);
  border-radius: 50%;
  transform: translate(30px, -30px);
}

.card-icon {
  margin-right: 16px;
  opacity: 0.8;
}

.card-info {
  flex: 1;
}

.card-title {
  font-size: 14px;
  opacity: 0.9;
  margin-bottom: 8px;
}

.card-value {
  font-size: 28px;
  font-weight: bold;
  margin-bottom: 8px;
}

.card-trend {
  display: flex;
  align-items: center;
  font-size: 12px;
}

.trend-up {
  color: #67c23a;
}

.trend-down {
  color: #f56c6c;
}

.trend-label {
  margin-left: 8px;
  opacity: 0.8;
}

/* 不同主题样式 */
.card-theme-blue {
  background: linear-gradient(135deg, #409eff 0%, #337ecc 100%);
}

.card-theme-green {
  background: linear-gradient(135deg, #67c23a 0%, #529b2e 100%);
}

.card-theme-orange {
  background: linear-gradient(135deg, #e6a23c 0%, #cf9236 100%);
}

.card-theme-red {
  background: linear-gradient(135deg, #f56c6c 0%, #dd6161 100%);
}

.card-theme-default {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}
</style>