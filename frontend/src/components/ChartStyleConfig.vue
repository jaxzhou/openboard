<template>
  <div class="style-config">
    <!-- 主题配置 -->
    <el-form-item label="主题">
      <el-select v-model="localConfig.theme" placeholder="选择主题" @change="updateConfig">
        <el-option label="默认" value="" />
        <el-option label="深色" value="dark" />
        <el-option label="浅色" value="light" />
        <el-option label="彩色" value="colorful" />
        <el-option label="简约" value="minimal" />
      </el-select>
    </el-form-item>
    
    <!-- 颜色配置 -->
    <el-form-item label="配色方案">
      <div class="color-scheme">
        <div class="preset-colors">
          <el-button-group>
            <el-button 
              v-for="(scheme, index) in colorSchemes" 
              :key="index"
              size="small"
              @click="applyColorScheme(scheme)"
            >
              {{ scheme.name }}
            </el-button>
          </el-button-group>
        </div>
        
        <div class="custom-colors">
          <div class="color-list">
            <div 
              v-for="(color, index) in localConfig.colors" 
              :key="index"
              class="color-item"
            >
              <el-color-picker 
                v-model="localConfig.colors[index]" 
                size="small"
                @change="updateConfig"
              />
              <el-button 
                size="small" 
                type="danger" 
                @click="removeColor(index)"
                :disabled="localConfig.colors.length <= 1"
              >
                删除
              </el-button>
            </div>
          </div>
          <el-button size="small" type="primary" @click="addColor">添加颜色</el-button>
        </div>
      </div>
    </el-form-item>
    
    <!-- 通用样式配置 -->
    <el-form-item label="动画效果">
      <el-switch 
        v-model="localConfig.animation" 
        @change="updateConfig"
      />
    </el-form-item>
    
    <el-form-item label="响应式">
      <el-switch 
        v-model="localConfig.responsive" 
        @change="updateConfig"
      />
    </el-form-item>
    
    <el-form-item label="显示图例">
      <el-switch 
        v-model="localConfig.showLegend" 
        @change="updateConfig"
      />
    </el-form-item>
    
    <el-form-item label="显示工具提示">
      <el-switch 
        v-model="localConfig.showTooltip" 
        @change="updateConfig"
      />
    </el-form-item>
    
    <!-- 图表特定配置 -->
    <template v-if="showAxisConfig">
      <el-divider content-position="left">坐标轴配置</el-divider>
      
      <el-form-item label="X轴标题">
        <el-input 
          v-model="localConfig.xAxis.title" 
          placeholder="X轴标题"
          @input="updateConfig"
        />
      </el-form-item>
      
      <el-form-item label="Y轴标题">
        <el-input 
          v-model="localConfig.yAxis.title" 
          placeholder="Y轴标题"
          @input="updateConfig"
        />
      </el-form-item>
      
      <el-form-item label="网格线">
        <el-switch 
          v-model="localConfig.showGrid" 
          @change="updateConfig"
        />
      </el-form-item>
    </template>
    
    <!-- 饼图特定配置 -->
    <template v-if="chartType === 'pie' || chartType === 'donut'">
      <el-divider content-position="left">饼图配置</el-divider>
      
      <el-form-item label="内半径">
        <el-slider 
          v-model="localConfig.innerRadius" 
          :min="0"
          :max="90"
          @change="updateConfig"
        />
      </el-form-item>
      
      <el-form-item label="显示百分比">
        <el-switch 
          v-model="localConfig.showPercentage" 
          @change="updateConfig"
        />
      </el-form-item>
      
      <el-form-item label="标签位置">
        <el-select v-model="localConfig.labelPosition" @change="updateConfig">
          <el-option label="内部" value="inside" />
          <el-option label="外部" value="outside" />
          <el-option label="中心" value="center" />
        </el-select>
      </el-form-item>
    </template>
    
    <!-- 仪表盘特定配置 -->
    <template v-if="chartType === 'gauge'">
      <el-divider content-position="left">仪表盘配置</el-divider>
      
      <el-form-item label="最小值">
        <el-input-number 
          v-model="localConfig.min" 
          @change="updateConfig"
        />
      </el-form-item>
      
      <el-form-item label="最大值">
        <el-input-number 
          v-model="localConfig.max" 
          @change="updateConfig"
        />
      </el-form-item>
      
      <el-form-item label="刻度数量">
        <el-input-number 
          v-model="localConfig.ticks" 
          :min="2"
          :max="20"
          @change="updateConfig"
        />
      </el-form-item>
      
      <el-form-item label="指针样式">
        <el-select v-model="localConfig.needleStyle" @change="updateConfig">
          <el-option label="箭头" value="arrow" />
          <el-option label="线条" value="line" />
          <el-option label="三角形" value="triangle" />
        </el-select>
      </el-form-item>
    </template>
    
    <!-- 表格特定配置 -->
    <template v-if="chartType === 'table'">
      <el-divider content-position="left">表格配置</el-divider>
      
      <el-form-item label="表格大小">
        <el-select v-model="localConfig.size" @change="updateConfig">
          <el-option label="大" value="large" />
          <el-option label="默认" value="default" />
          <el-option label="小" value="small" />
        </el-select>
      </el-form-item>
      
      <el-form-item label="斑马纹">
        <el-switch 
          v-model="localConfig.stripe" 
          @change="updateConfig"
        />
      </el-form-item>
      
      <el-form-item label="边框">
        <el-switch 
          v-model="localConfig.border" 
          @change="updateConfig"
        />
      </el-form-item>
      
      <el-form-item label="显示序号">
        <el-switch 
          v-model="localConfig.showIndex" 
          @change="updateConfig"
        />
      </el-form-item>
    </template>
    
    <!-- KPI特定配置 -->
    <template v-if="chartType === 'kpi'">
      <el-divider content-position="left">KPI配置</el-divider>
      
      <el-form-item label="数值格式">
        <el-select v-model="localConfig.numberFormat" @change="updateConfig">
          <el-option label="原始数值" value="raw" />
          <el-option label="千分位" value="thousands" />
          <el-option label="万" value="wan" />
          <el-option label="百万" value="million" />
          <el-option label="百分比" value="percentage" />
        </el-select>
      </el-form-item>
      
      <el-form-item label="字体大小">
        <el-slider 
          v-model="localConfig.fontSize" 
          :min="20"
          :max="60"
          @change="updateConfig"
        />
      </el-form-item>
      
      <el-form-item label="显示趋势">
        <el-switch 
          v-model="localConfig.showTrend" 
          @change="updateConfig"
        />
      </el-form-item>
      
      <el-form-item label="对比周期">
        <el-select v-model="localConfig.comparePeriod" @change="updateConfig">
          <el-option label="日环比" value="day" />
          <el-option label="周环比" value="week" />
          <el-option label="月环比" value="month" />
          <el-option label="年同比" value="year" />
        </el-select>
      </el-form-item>
    </template>
    
    <!-- 高级配置 -->
    <el-divider content-position="left">高级配置</el-divider>
    
    <el-form-item label="自定义CSS">
      <el-input 
        v-model="localConfig.customCSS" 
        type="textarea" 
        :rows="4"
        placeholder="输入自定义CSS样式"
        @input="updateConfig"
      />
    </el-form-item>
    
    <el-form-item label="JSON配置">
      <el-input 
        v-model="jsonConfig" 
        type="textarea" 
        :rows="6"
        placeholder="输入JSON格式的配置"
        @blur="applyJsonConfig"
      />
      <el-button size="small" type="primary" @click="formatJson">格式化JSON</el-button>
    </el-form-item>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'

const props = defineProps({
  chartType: {
    type: String,
    required: true
  },
  config: {
    type: Object,
    default: () => ({})
  }
})

const emit = defineEmits(['update'])

// 响应式数据
const localConfig = reactive({
  theme: '',
  colors: ['#1f77b4', '#ff7f0e', '#2ca02c', '#d62728', '#9467bd'],
  animation: true,
  responsive: true,
  showLegend: true,
  showTooltip: true,
  showGrid: true,
  xAxis: { title: '' },
  yAxis: { title: '' },
  innerRadius: 0,
  showPercentage: true,
  labelPosition: 'outside',
  min: 0,
  max: 100,
  ticks: 10,
  needleStyle: 'arrow',
  size: 'default',
  stripe: true,
  border: false,
  showIndex: false,
  numberFormat: 'thousands',
  fontSize: 36,
  showTrend: true,
  comparePeriod: 'month',
  customCSS: '',
  ...props.config
})

const jsonConfig = ref('')

// 预设配色方案
const colorSchemes = [
  {
    name: '默认',
    colors: ['#1f77b4', '#ff7f0e', '#2ca02c', '#d62728', '#9467bd']
  },
  {
    name: '商务',
    colors: ['#2c3e50', '#34495e', '#7f8c8d', '#95a5a6', '#bdc3c7']
  },
  {
    name: '活力',
    colors: ['#e74c3c', '#f39c12', '#f1c40f', '#2ecc71', '#3498db']
  },
  {
    name: '自然',
    colors: ['#27ae60', '#2ecc71', '#16a085', '#1abc9c', '#3498db']
  },
  {
    name: '温暖',
    colors: ['#e67e22', '#d35400', '#c0392b', '#e74c3c', '#f39c12']
  }
]

// 计算属性
const showAxisConfig = computed(() => {
  return ['line', 'bar', 'area', 'scatter'].includes(props.chartType)
})

// 方法
const updateConfig = () => {
  emit('update', { ...localConfig })
  updateJsonConfig()
}

const applyColorScheme = (scheme) => {
  localConfig.colors = [...scheme.colors]
  updateConfig()
}

const addColor = () => {
  localConfig.colors.push('#000000')
  updateConfig()
}

const removeColor = (index) => {
  localConfig.colors.splice(index, 1)
  updateConfig()
}

const updateJsonConfig = () => {
  jsonConfig.value = JSON.stringify(localConfig, null, 2)
}

const applyJsonConfig = () => {
  try {
    const config = JSON.parse(jsonConfig.value)
    Object.assign(localConfig, config)
    updateConfig()
    ElMessage.success('JSON配置应用成功')
  } catch (error) {
    ElMessage.error('JSON格式错误')
  }
}

const formatJson = () => {
  try {
    const config = JSON.parse(jsonConfig.value)
    jsonConfig.value = JSON.stringify(config, null, 2)
    ElMessage.success('JSON格式化成功')
  } catch (error) {
    ElMessage.error('JSON格式错误，无法格式化')
  }
}

// 监听props变化
watch(() => props.config, (newConfig) => {
  Object.assign(localConfig, { ...localConfig, ...newConfig })
  updateJsonConfig()
}, { deep: true })

// 初始化
updateJsonConfig()
</script>

<style scoped>
.style-config {
  padding: 16px;
}

.color-scheme {
  width: 100%;
}

.preset-colors {
  margin-bottom: 16px;
}

.custom-colors {
  border-top: 1px solid #e5e7eb;
  padding-top: 12px;
}

.color-list {
  margin-bottom: 12px;
}

.color-item {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.color-item .el-color-picker {
  margin-right: 8px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .style-config {
    padding: 12px;
  }
  
  .preset-colors :deep(.el-button-group) {
    display: flex;
    flex-direction: column;
  }
  
  .preset-colors :deep(.el-button) {
    margin-bottom: 4px;
  }
}
</style>