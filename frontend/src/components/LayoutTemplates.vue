<template>
  <div class="layout-templates">
    <el-dialog 
      v-model="showDialog" 
      title="选择布局模板" 
      width="800px"
    >
      <div class="templates-grid">
        <div 
          v-for="template in templates" 
          :key="template.id"
          class="template-card"
          @click="selectTemplate(template)"
        >
          <div class="template-preview">
            <div class="mini-grid" :style="getTemplateStyle(template.layout)">
              <div 
                v-for="(item, index) in template.layout" 
                :key="index"
                class="mini-chart"
                :style="getChartStyle(item)"
              ></div>
            </div>
          </div>
          <div class="template-info">
            <h4>{{ template.name }}</h4>
            <p>{{ template.description }}</p>
            <div class="template-meta">
              <span class="chart-count">{{ template.layout.length }} 个图表</span>
              <span class="template-category">{{ template.category }}</span>
            </div>
          </div>
        </div>
      </div>

      <template #footer>
        <el-button @click="showDialog = false">取消</el-button>
        <el-button type="primary" @click="applyTemplate" :disabled="!selectedTemplate">
          应用模板
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { ElMessage } from 'element-plus'

const props = defineProps({
  charts: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['apply'])

// 响应式数据
const showDialog = ref(false)
const selectedTemplate = ref(null)

// 布局模板
const templates = ref([
  {
    id: 'overview',
    name: '总览布局',
    description: '适合展示关键指标和概览数据',
    category: '业务分析',
    layout: [
      { x: 0, y: 0, w: 12, h: 2 },  // 顶部大横幅
      { x: 0, y: 2, w: 4, h: 3 },   // 左上指标卡
      { x: 4, y: 2, w: 4, h: 3 },   // 中上指标卡
      { x: 8, y: 2, w: 4, h: 3 },   // 右上指标卡
      { x: 0, y: 5, w: 8, h: 4 },   // 左下大图表
      { x: 8, y: 5, w: 4, h: 4 },   // 右下小图表
    ]
  },
  {
    id: 'analytics',
    name: '分析布局',
    description: '适合数据分析和趋势展示',
    category: '数据分析',
    layout: [
      { x: 0, y: 0, w: 6, h: 4 },   // 左上图表
      { x: 6, y: 0, w: 6, h: 4 },   // 右上图表
      { x: 0, y: 4, w: 8, h: 4 },   // 左下大图表
      { x: 8, y: 4, w: 4, h: 4 },   // 右下图表
      { x: 0, y: 8, w: 12, h: 3 },  // 底部表格
    ]
  },
  {
    id: 'dashboard',
    name: '仪表盘布局',
    description: '经典仪表盘布局，突出重要指标',
    category: '监控面板',
    layout: [
      { x: 0, y: 0, w: 3, h: 2 },   // 指标1
      { x: 3, y: 0, w: 3, h: 2 },   // 指标2
      { x: 6, y: 0, w: 3, h: 2 },   // 指标3
      { x: 9, y: 0, w: 3, h: 2 },   // 指标4
      { x: 0, y: 2, w: 8, h: 5 },   // 主图表
      { x: 8, y: 2, w: 4, h: 5 },   // 侧边图表
      { x: 0, y: 7, w: 6, h: 3 },   // 底部左图表
      { x: 6, y: 7, w: 6, h: 3 },   // 底部右图表
    ]
  },
  {
    id: 'report',
    name: '报告布局',
    description: '适合生成数据报告',
    category: '数据报告',
    layout: [
      { x: 0, y: 0, w: 12, h: 2 },  // 标题区域
      { x: 0, y: 2, w: 4, h: 3 },   // 左侧指标
      { x: 4, y: 2, w: 8, h: 3 },   // 右侧图表
      { x: 0, y: 5, w: 6, h: 4 },   // 左下图表
      { x: 6, y: 5, w: 6, h: 4 },   // 右下图表
      { x: 0, y: 9, w: 12, h: 4 },  // 底部详细表格
    ]
  },
  {
    id: 'minimal',
    name: '简洁布局',
    description: '简洁清爽的布局方式',
    category: '简洁风格',
    layout: [
      { x: 0, y: 0, w: 12, h: 3 },  // 顶部图表
      { x: 0, y: 3, w: 6, h: 4 },   // 左下图表
      { x: 6, y: 3, w: 6, h: 4 },   // 右下图表
    ]
  },
  {
    id: 'grid',
    name: '网格布局',
    description: '均匀分布的网格布局',
    category: '均衡布局',
    layout: [
      { x: 0, y: 0, w: 6, h: 3 },   // 左上
      { x: 6, y: 0, w: 6, h: 3 },   // 右上
      { x: 0, y: 3, w: 6, h: 3 },   // 左下
      { x: 6, y: 3, w: 6, h: 3 },   // 右下
    ]
  }
])

// 方法
const getTemplateStyle = (layout) => {
  const maxX = Math.max(...layout.map(item => item.x + item.w))
  return {
    display: 'grid',
    gridTemplateColumns: `repeat(${maxX}, 1fr)`,
    gap: '2px',
    width: '100%',
    height: '100px'
  }
}

const getChartStyle = (item) => {
  return {
    gridColumn: `${item.x + 1} / span ${item.w}`,
    gridRow: `${item.y + 1} / span ${item.h}`,
    backgroundColor: '#e1f5fe',
    border: '1px solid #0288d1',
    borderRadius: '2px'
  }
}

const selectTemplate = (template) => {
  selectedTemplate.value = template
}

const applyTemplate = () => {
  if (!selectedTemplate.value) return
  
  const layout = selectedTemplate.value.layout
  const updatedCharts = props.charts.map((chart, index) => {
    if (index < layout.length) {
      return {
        ...chart,
        position_x: layout[index].x,
        position_y: layout[index].y,
        width: layout[index].w,
        height: layout[index].h
      }
    }
    return chart
  })

  emit('apply', updatedCharts)
  showDialog.value = false
  selectedTemplate.value = null
  ElMessage.success('布局模板应用成功')
}

const show = () => {
  showDialog.value = true
}

// 暴露方法给父组件
defineExpose({
  show
})
</script>

<style scoped>
.templates-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
  gap: 20px;
  max-height: 500px;
  overflow-y: auto;
  padding: 10px 0;
}

.template-card {
  border: 2px solid #e4e7ed;
  border-radius: 8px;
  padding: 16px;
  cursor: pointer;
  transition: all 0.3s ease;
  background: white;
}

.template-card:hover {
  border-color: #409eff;
  box-shadow: 0 4px 12px rgba(64, 158, 255, 0.15);
  transform: translateY(-2px);
}

.template-card.selected {
  border-color: #409eff;
  background: #f0f9ff;
}

.template-preview {
  height: 100px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  margin-bottom: 12px;
  overflow: hidden;
  background: #fafafa;
}

.mini-grid {
  padding: 8px;
}

.mini-chart {
  background: #e1f5fe;
  border: 1px solid #0288d1;
  border-radius: 2px;
}

.template-info h4 {
  margin: 0 0 4px 0;
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.template-info p {
  margin: 0 0 8px 0;
  font-size: 12px;
  color: #606266;
  line-height: 1.4;
  height: 32px;
  overflow: hidden;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.template-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 11px;
  color: #909399;
}

.template-category {
  background: #f0f2f5;
  padding: 2px 6px;
  border-radius: 3px;
}

/* 滚动条样式 */
.templates-grid::-webkit-scrollbar {
  width: 6px;
}

.templates-grid::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 3px;
}

.templates-grid::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 3px;
}

.templates-grid::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
}
</style>