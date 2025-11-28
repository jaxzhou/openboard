<template>
  <div class="theme-config">
    <el-dialog 
      v-model="showDialog" 
      title="主题设置" 
      width="600px"
    >
      <el-tabs v-model="activeTab">
        <!-- 预设主题 -->
        <el-tab-pane label="预设主题" name="presets">
          <div class="theme-presets">
            <div 
              v-for="theme in presetThemes" 
              :key="theme.id"
              class="theme-card"
              :class="{ active: selectedTheme?.id === theme.id }"
              @click="selectTheme(theme)"
            >
              <div class="theme-preview">
                <div class="preview-chart" :style="getPreviewStyle(theme)">
                  <div class="preview-title">{{ theme.name }}</div>
                  <div class="preview-content">
                    <div class="preview-bar" v-for="i in 4" :key="i"></div>
                  </div>
                </div>
              </div>
              <div class="theme-info">
                <h4>{{ theme.name }}</h4>
                <p>{{ theme.description }}</p>
              </div>
            </div>
          </div>
        </el-tab-pane>

        <!-- 自定义主题 -->
        <el-tab-pane label="自定义主题" name="custom">
          <el-form :model="customTheme" label-width="100px">
            <el-form-item label="主题名称">
              <el-input v-model="customTheme.name" placeholder="输入主题名称" />
            </el-form-item>
            
            <el-form-item label="主色调">
              <el-color-picker v-model="customTheme.primaryColor" show-alpha />
            </el-form-item>
            
            <el-form-item label="背景色">
              <el-color-picker v-model="customTheme.backgroundColor" show-alpha />
            </el-form-item>
            
            <el-form-item label="文字颜色">
              <el-color-picker v-model="customTheme.textColor" show-alpha />
            </el-form-item>
            
            <el-form-item label="边框颜色">
              <el-color-picker v-model="customTheme.borderColor" show-alpha />
            </el-form-item>
            
            <el-form-item label="图表配色">
              <div class="color-series">
                <el-color-picker 
                  v-for="(color, index) in customTheme.chartColors" 
                  :key="index"
                  v-model="customTheme.chartColors[index]"
                  show-alpha
                />
                <el-button size="small" @click="addChartColor">添加</el-button>
              </div>
            </el-form-item>
          </el-form>
        </el-tab-pane>

        <!-- 高级设置 -->
        <el-tab-pane label="高级设置" name="advanced">
          <el-form :model="advancedSettings" label-width="120px">
            <el-form-item label="圆角大小">
              <el-slider v-model="advancedSettings.borderRadius" :min="0" :max="20" />
            </el-form-item>
            
            <el-form-item label="阴影强度">
              <el-slider v-model="advancedSettings.shadowIntensity" :min="0" :max="20" />
            </el-form-item>
            
            <el-form-item label="间距大小">
              <el-slider v-model="advancedSettings.spacing" :min="8" :max="32" :step="4" />
            </el-form-item>
            
            <el-form-item label="动画效果">
              <el-switch v-model="advancedSettings.animations" />
            </el-form-item>
            
            <el-form-item label="深色模式">
              <el-switch v-model="advancedSettings.darkMode" />
            </el-form-item>
            
            <el-form-item label="紧凑模式">
              <el-switch v-model="advancedSettings.compactMode" />
            </el-form-item>
          </el-form>
        </el-tab-pane>
      </el-tabs>

      <template #footer>
        <el-button @click="showDialog = false">取消</el-button>
        <el-button @click="resetTheme">重置</el-button>
        <el-button type="primary" @click="applyTheme">应用主题</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, watch } from 'vue'
import { ElMessage } from 'element-plus'

const emit = defineEmits(['apply'])

// 响应式数据
const showDialog = ref(false)
const activeTab = ref('presets')
const selectedTheme = ref(null)

// 预设主题
const presetThemes = ref([
  {
    id: 'default',
    name: '默认主题',
    description: '简洁清爽的默认主题',
    primaryColor: '#409EFF',
    backgroundColor: '#FFFFFF',
    textColor: '#303133',
    borderColor: '#E4E7ED',
    chartColors: ['#409EFF', '#67C23A', '#E6A23C', '#F56C6C', '#909399']
  },
  {
    id: 'business',
    name: '商务主题',
    description: '专业稳重的商务风格',
    primaryColor: '#2C5282',
    backgroundColor: '#F7FAFC',
    textColor: '#2D3748',
    borderColor: '#CBD5E0',
    chartColors: ['#2C5282', '#38A169', '#D69E2E', '#E53E3E', '#718096']
  },
  {
    id: 'dark',
    name: '深色主题',
    description: '护眼的深色主题',
    primaryColor: '#60A5FA',
    backgroundColor: '#1F2937',
    textColor: '#F9FAFB',
    borderColor: '#4B5563',
    chartColors: ['#60A5FA', '#34D399', '#FBBF24', '#F87171', '#A78BFA']
  },
  {
    id: 'colorful',
    name: '多彩主题',
    description: '活泼鲜艳的多彩风格',
    primaryColor: '#8B5CF6',
    backgroundColor: '#FEF3C7',
    textColor: '#1F2937',
    borderColor: '#FDE68A',
    chartColors: ['#8B5CF6', '#EC4899', '#10B981', '#F59E0B', '#EF4444']
  },
  {
    id: 'minimal',
    name: '极简主题',
    description: '极简主义设计风格',
    primaryColor: '#6B7280',
    backgroundColor: '#FFFFFF',
    textColor: '#374151',
    borderColor: '#E5E7EB',
    chartColors: ['#6B7280', '#9CA3AF', '#D1D5DB', '#F3F4F6', '#F9FAFB']
  },
  {
    id: 'nature',
    name: '自然主题',
    description: '清新自然的绿色调',
    primaryColor: '#059669',
    backgroundColor: '#ECFDF5',
    textColor: '#064E3B',
    borderColor: '#A7F3D0',
    chartColors: ['#059669', '#10B981', '#34D399', '#6EE7B7', '#A7F3D0']
  }
])

// 自定义主题
const customTheme = reactive({
  name: '自定义主题',
  primaryColor: '#409EFF',
  backgroundColor: '#FFFFFF',
  textColor: '#303133',
  borderColor: '#E4E7ED',
  chartColors: ['#409EFF', '#67C23A', '#E6A23C', '#F56C6C']
})

// 高级设置
const advancedSettings = reactive({
  borderRadius: 8,
  shadowIntensity: 4,
  spacing: 16,
  animations: true,
  darkMode: false,
  compactMode: false
})

// 方法
const getPreviewStyle = (theme) => {
  return {
    backgroundColor: theme.backgroundColor,
    color: theme.textColor,
    borderColor: theme.borderColor,
    '--primary-color': theme.primaryColor
  }
}

const selectTheme = (theme) => {
  selectedTheme.value = theme
  // 同步到自定义主题表单
  Object.assign(customTheme, theme)
}

const addChartColor = () => {
  customTheme.chartColors.push('#' + Math.floor(Math.random()*16777215).toString(16))
}

const resetTheme = () => {
  selectedTheme.value = presetThemes.value[0]
  Object.assign(customTheme, presetThemes.value[0])
  Object.assign(advancedSettings, {
    borderRadius: 8,
    shadowIntensity: 4,
    spacing: 16,
    animations: true,
    darkMode: false,
    compactMode: false
  })
}

const applyTheme = () => {
  const themeData = {
    ...customTheme,
    ...advancedSettings,
    isCustom: activeTab.value === 'custom'
  }
  
  emit('apply', themeData)
  showDialog.value = false
  ElMessage.success('主题应用成功')
  
  // 应用CSS变量
  applyCSSVariables(themeData)
}

const applyCSSVariables = (theme) => {
  const root = document.documentElement
  
  // 设置CSS变量
  root.style.setProperty('--primary-color', theme.primaryColor)
  root.style.setProperty('--background-color', theme.backgroundColor)
  root.style.setProperty('--text-color', theme.textColor)
  root.style.setProperty('--border-color', theme.borderColor)
  root.style.setProperty('--border-radius', `${theme.borderRadius}px`)
  root.style.setProperty('--shadow-intensity', theme.shadowIntensity)
  root.style.setProperty('--spacing', `${theme.spacing}px`)
  
  // 设置图表颜色
  theme.chartColors.forEach((color, index) => {
    root.style.setProperty(`--chart-color-${index + 1}`, color)
  })
  
  // 应用深色模式
  if (theme.darkMode) {
    document.body.classList.add('dark-mode')
  } else {
    document.body.classList.remove('dark-mode')
  }
  
  // 应用紧凑模式
  if (theme.compactMode) {
    document.body.classList.add('compact-mode')
  } else {
    document.body.classList.remove('compact-mode')
  }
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
.theme-presets {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 16px;
  max-height: 400px;
  overflow-y: auto;
}

.theme-card {
  border: 2px solid #e4e7ed;
  border-radius: 8px;
  padding: 12px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.theme-card:hover {
  border-color: #409eff;
  transform: translateY(-2px);
}

.theme-card.active {
  border-color: #409eff;
  background: #f0f9ff;
}

.theme-preview {
  margin-bottom: 12px;
}

.preview-chart {
  height: 80px;
  border: 1px solid var(--border-color, #e4e7ed);
  border-radius: 4px;
  padding: 8px;
  background: var(--background-color, #ffffff);
  color: var(--text-color, #303133);
}

.preview-title {
  font-size: 12px;
  font-weight: 600;
  margin-bottom: 8px;
  color: var(--primary-color, #409eff);
}

.preview-content {
  display: flex;
  gap: 4px;
  align-items: flex-end;
  height: 40px;
}

.preview-bar {
  flex: 1;
  background: var(--primary-color, #409eff);
  border-radius: 2px;
}

.preview-bar:nth-child(1) { height: 60%; }
.preview-bar:nth-child(2) { height: 80%; }
.preview-bar:nth-child(3) { height: 40%; }
.preview-bar:nth-child(4) { height: 90%; }

.theme-info h4 {
  margin: 0 0 4px 0;
  font-size: 14px;
  font-weight: 600;
  color: #303133;
}

.theme-info p {
  margin: 0;
  font-size: 12px;
  color: #606266;
  line-height: 1.4;
}

.color-series {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
  align-items: center;
}

/* 滚动条样式 */
.theme-presets::-webkit-scrollbar {
  width: 6px;
}

.theme-presets::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 3px;
}

.theme-presets::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 3px;
}

.theme-presets::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
}
</style>