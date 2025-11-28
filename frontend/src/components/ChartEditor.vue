<template>
  <div class="chart-editor">
    <el-row :gutter="20">
      <!-- 左侧配置面板 -->
      <el-col :span="8">
        <div class="config-panel">
          <el-tabs v-model="activeTab" type="border-card">
            <!-- 基础配置 -->
            <el-tab-pane label="基础配置" name="basic">
              <el-form :model="chartForm" :rules="rules" ref="formRef" label-width="100px">
                <el-form-item label="图表标题" prop="title">
                  <el-input v-model="chartForm.title" placeholder="请输入图表标题" />
                </el-form-item>
                
                <el-form-item label="图表类型" prop="chart_type">
                  <el-select v-model="chartForm.chart_type" placeholder="选择图表类型" style="width: 100%">
                    <el-option-group label="基础图表">
                      <el-option label="折线图" value="line" />
                      <el-option label="垂直柱状图" value="vertical_bar" />
                      <el-option label="横向柱状图" value="horizontal_bar" />
                      <el-option label="饼图" value="pie" />
                      <el-option label="面积图" value="area" />
                    </el-option-group>
                    <el-option-group label="高级图表">
                      <el-option label="散点图" value="scatter" />
                      <el-option label="雷达图" value="radar" />
                      <el-option label="仪表盘" value="gauge" />
                    </el-option-group>
                    <el-option-group label="其他">
                      <el-option label="表格" value="table" />
                      <el-option label="指标卡" value="kpi" />
                    </el-option-group>
                  </el-select>
                </el-form-item>
                
                <el-form-item label="描述">
                  <el-input 
                    v-model="chartForm.description" 
                    type="textarea" 
                    :rows="3"
                    placeholder="请输入图表描述"
                  />
                </el-form-item>
              </el-form>
            </el-tab-pane>
            
            <!-- 数据配置 -->
            <el-tab-pane label="数据配置" name="data">
              <el-form :model="chartForm" label-width="100px">
                <el-form-item label="数据来源">
                  <el-radio-group v-model="dataSourceType">
                    <el-radio label="saved">使用保存的查询</el-radio>
                    <el-radio label="custom">自定义查询</el-radio>
                    <el-radio label="mock">模拟数据</el-radio>
                  </el-radio-group>
                </el-form-item>
                
                <!-- 保存的查询 -->
                <el-form-item v-if="dataSourceType === 'saved'" label="选择查询">
                  <el-select v-model="chartForm.query_id" placeholder="选择查询" style="width: 100%">
                    <el-option 
                      v-for="query in queryList" 
                      :key="query.id"
                      :label="query.title"
                      :value="query.id"
                    />
                  </el-select>
                </el-form-item>
                
                <!-- 自定义查询 -->
                <template v-if="dataSourceType === 'custom'">
                  <el-form-item label="数据源">
                    <el-select v-model="chartForm.query_config.metadata_id" placeholder="选择数据源" style="width: 100%">
                      <el-option 
                        v-for="metadata in metadataList" 
                        :key="metadata.id"
                        :label="metadata.name"
                        :value="metadata.id"
                      />
                    </el-select>
                  </el-form-item>
                  
                  <el-form-item label="查询配置">
                    <el-button @click="showQueryBuilder = true" type="primary">
                      配置查询
                    </el-button>
                    <span v-if="chartForm.query_config.selectedFields" class="query-info">
                      已选择 {{ chartForm.query_config.selectedFields.length }} 个字段
                    </span>
                  </el-form-item>
                </template>
                
                <!-- 字段映射 -->
                <el-form-item v-if="showFieldMapping" label="字段映射">
                  <div class="field-mapping">
                    <div v-for="(mapping, index) in fieldMappings" :key="index" class="mapping-item">
                      <el-select v-model="mapping.field" placeholder="数据字段" size="small">
                        <el-option 
                          v-for="field in availableFields" 
                          :key="field"
                          :label="field"
                          :value="field"
                        />
                      </el-select>
                      <el-select v-model="mapping.type" placeholder="映射类型" size="small">
                        <el-option label="X轴" value="x" />
                        <el-option label="Y轴" value="y" />
                        <el-option label="系列" value="series" />
                        <el-option label="数值" value="value" />
                        <el-option label="标签" value="label" />
                      </el-select>
                      <el-button size="small" type="danger" @click="removeMapping(index)">删除</el-button>
                    </div>
                    <el-button size="small" type="primary" @click="addMapping">添加映射</el-button>
                  </div>
                </el-form-item>
              </el-form>
            </el-tab-pane>
            
            <!-- 样式配置 -->
            <el-tab-pane label="样式配置" name="style">
              <ChartStyleConfig 
                :chart-type="chartForm.chart_type"
                :config="chartForm.chart_config"
                @update="updateStyleConfig"
              />
            </el-tab-pane>
          </el-tabs>
        </div>
      </el-col>
      
      <!-- 右侧预览面板 -->
      <el-col :span="16">
        <div class="preview-panel">
          <div class="preview-header">
            <h3>实时预览</h3>
            <div class="preview-actions">
              <el-button size="small" @click="refreshPreview">
                <el-icon><Refresh /></el-icon>
                刷新
              </el-button>
              <el-button size="small" @click="toggleFullscreen">
                <el-icon><FullScreen /></el-icon>
                全屏
              </el-button>
            </div>
          </div>
          
          <div class="preview-content" ref="previewContainer">
            <ChartPreview 
              :chart="chartForm" 
              :height="previewHeight"
              :preview-mode="true"
            />
          </div>
        </div>
      </el-col>
    </el-row>
    
    <!-- 底部操作按钮 -->
    <div class="editor-footer">
      <el-button @click="$emit('cancel')">取消</el-button>
      <el-button @click="saveAsDraft">保存草稿</el-button>
      <el-button type="primary" @click="saveChart" :loading="saving">
        {{ isEditing ? '更新图表' : '创建图表' }}
      </el-button>
    </div>
    
    <!-- 查询构建器对话框 -->
    <el-dialog 
      v-model="showQueryBuilder" 
      title="配置查询" 
      width="1200px"
      :close-on-click-modal="false"
    >
      <QueryBuilder 
        v-if="showQueryBuilder"
        :is-edit="false"
        :query-config="chartForm.query_config"
        :metadata-id="chartForm.query_config.metadata_id"
        @save="handleQuerySave"
        @cancel="showQueryBuilder = false"
      />
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted, nextTick } from 'vue'
import { ElMessage } from 'element-plus'
import { Refresh, FullScreen } from '@element-plus/icons-vue'
import ChartPreview from './ChartPreview.vue'
import ChartStyleConfig from './ChartStyleConfig.vue'
import QueryBuilder from './QueryBuilder.vue'
import { chartAPI, queryAPI, metadataAPI } from '../services/api'

const props = defineProps({
  chart: {
    type: Object,
    default: null
  },
  isEditing: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['save', 'cancel'])

// 响应式数据
const formRef = ref()
const previewContainer = ref()
const saving = ref(false)
const activeTab = ref('basic')
const dataSourceType = ref('mock')
const showQueryBuilder = ref(false)
const queryList = ref([])
const metadataList = ref([])
const availableFields = ref([])
const fieldMappings = ref([])

const chartForm = reactive({
  id: null,
  title: '',
  description: '',
  chart_type: 'line',
  query_id: null,
  query_config: {},
  chart_config: {
    theme: '',
    colors: ['#1f77b4', '#ff7f0e', '#2ca02c', '#d62728', '#9467bd'],
    responsive: true,
    animation: true
  }
})

// 表单验证规则
const rules = {
  title: [
    { required: true, message: '请输入图表标题', trigger: 'blur' }
  ],
  chart_type: [
    { required: true, message: '请选择图表类型', trigger: 'change' }
  ]
}

// 计算属性
const showFieldMapping = computed(() => {
  return dataSourceType.value !== 'mock' && 
         ['line', 'bar', 'area', 'scatter', 'radar'].includes(chartForm.chart_type)
})

const previewHeight = computed(() => {
  const containerHeight = previewContainer.value?.clientHeight || 400
  return Math.max(300, containerHeight - 60)
})

// 方法
const initializeForm = () => {
  if (props.chart) {
    Object.assign(chartForm, {
      ...props.chart,
      query_config: props.chart.query_config || {},
      chart_config: props.chart.chart_config || {}
    })
    
    // 设置数据源类型
    if (props.chart.query_id) {
      dataSourceType.value = 'saved'
    } else if (props.chart.query_config && Object.keys(props.chart.query_config).length > 0) {
      dataSourceType.value = 'custom'
    } else {
      dataSourceType.value = 'mock'
    }
  }
}

const loadQueryList = async () => {
  try {
    const response = await queryAPI.getList({ page: 1, page_size: 1000 })
    queryList.value = response.items || []
  } catch (error) {
    console.error('获取查询列表失败:', error)
  }
}

const loadMetadataList = async () => {
  try {
    const response = await metadataAPI.getList({ page: 1, page_size: 1000 })
    metadataList.value = response.metadata || []
  } catch (error) {
    console.error('获取元数据列表失败:', error)
  }
}

const updateStyleConfig = (config) => {
  chartForm.chart_config = { ...chartForm.chart_config, ...config }
}

const handleQuerySave = (queryConfig) => {
  chartForm.query_config = queryConfig
  showQueryBuilder.value = false
  
  // 更新可用字段
  if (queryConfig.selectedFields) {
    availableFields.value = queryConfig.selectedFields.map(field => field.name)
    initializeFieldMappings()
  }
}

const initializeFieldMappings = () => {
  fieldMappings.value = []
  const chartType = chartForm.chart_type
  
  if (['line', 'bar', 'area'].includes(chartType)) {
    fieldMappings.value = [
      { field: '', type: 'x' },
      { field: '', type: 'y' }
    ]
  } else if (chartType === 'scatter') {
    fieldMappings.value = [
      { field: '', type: 'x' },
      { field: '', type: 'y' }
    ]
  } else if (chartType === 'pie') {
    fieldMappings.value = [
      { field: '', type: 'label' },
      { field: '', type: 'value' }
    ]
  } else if (chartType === 'radar') {
    fieldMappings.value = [
      { field: '', type: 'label' },
      { field: '', type: 'value' }
    ]
  }
}

const addMapping = () => {
  fieldMappings.value.push({ field: '', type: 'value' })
}

const removeMapping = (index) => {
  fieldMappings.value.splice(index, 1)
}

const refreshPreview = () => {
  // 触发预览刷新
  const timestamp = Date.now()
  chartForm.chart_config = { ...chartForm.chart_config, timestamp }
}

const toggleFullscreen = () => {
  if (!document.fullscreenElement) {
    previewContainer.value?.requestFullscreen()
  } else {
    document.exitFullscreen()
  }
}

const saveAsDraft = async () => {
  try {
    const data = { ...chartForm, is_draft: true }
    
    if (props.isEditing) {
      await chartAPI.update(props.chart.id, data)
    } else {
      await chartAPI.create(data)
    }
    
    ElMessage.success('草稿保存成功')
  } catch (error) {
    ElMessage.error('草稿保存失败')
  }
}

const saveChart = async () => {
  try {
    await formRef.value.validate()
    
    saving.value = true
    
    const data = { ...chartForm, is_draft: false }
    
    // 处理数据源类型
    if (dataSourceType.value === 'saved') {
      data.query_config = null
    } else if (dataSourceType.value === 'custom') {
      data.query_id = null
    } else {
      data.query_id = null
      data.query_config = {}
    }
    
    // 添加字段映射
    if (fieldMappings.value.length > 0) {
      data.field_mappings = fieldMappings.value
    }
    
    emit('save', data)
  } catch (error) {
    console.error('保存图表失败:', error)
    ElMessage.error('请检查表单配置')
  } finally {
    saving.value = false
  }
}

// 监听图表类型变化
watch(() => chartForm.chart_type, (newType, oldType) => {
  console.log('Chart type changed from', oldType, 'to', newType)
  if (showFieldMapping.value) {
    initializeFieldMappings()
  }
  // 触发预览刷新
  refreshPreview()
  // 强制重新生成数据
  nextTick(() => {
    console.log('NextTick: chart type update completed')
  })
})

// 监听数据源类型变化
watch(dataSourceType, (newType) => {
  if (newType === 'mock') {
    chartForm.query_id = null
    chartForm.query_config = {}
  } else if (newType === 'saved') {
    chartForm.query_config = {}
  } else {
    chartForm.query_id = null
  }
})

// 生命周期
onMounted(() => {
  initializeForm()
  loadQueryList()
  loadMetadataList()
})
</script>

<style scoped>
.chart-editor {
  height: calc(100vh - 120px);
  min-height: 600px;
}

.config-panel {
  height: 100%;
  overflow-y: auto;
}

.preview-panel {
  height: 100%;
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  display: flex;
  flex-direction: column;
}

.preview-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border-bottom: 1px solid #e5e7eb;
}

.preview-header h3 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
  color: #1f2937;
}

.preview-actions {
  display: flex;
  gap: 8px;
}

.preview-content {
  flex: 1;
  padding: 20px;
  overflow: auto;
}

.field-mapping {
  border: 1px solid #e5e7eb;
  border-radius: 6px;
  padding: 12px;
}

.mapping-item {
  display: flex;
  gap: 8px;
  margin-bottom: 8px;
  align-items: center;
}

.mapping-item .el-select {
  flex: 1;
}

.editor-footer {
  margin-top: 20px;
  padding-top: 16px;
  border-top: 1px solid #e5e7eb;
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}

.query-info {
  margin-left: 12px;
  font-size: 12px;
  color: #909399;
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .chart-editor :deep(.el-col-8) {
    width: 100%;
    margin-bottom: 20px;
  }
  
  .chart-editor :deep(.el-col-16) {
    width: 100%;
  }
}
</style>