<template>
  <div class="query-builder">
    <!-- 查询标题和数据源选择区域 -->
    <div class="query-header-section">
      <el-row :gutter="20">
        <el-col :span="12">
          <el-input 
            v-model="queryForm.title" 
            placeholder="查询标题" 
            size="large"
            style="width: 100%;"
          >
            <template #prefix>
              <el-icon><Edit /></el-icon>
            </template>
          </el-input>
        </el-col>
        <el-col :span="12">
          <el-select 
            v-model="queryForm.metadataId" 
            placeholder="选择数据源" 
            @change="onMetadataChange"
            size="large"
            style="width: 100%;"
          >
            <el-option 
              v-for="metadata in metadataList" 
              :key="metadata.id"
              :label="`${metadata.name} (${metadata.type})`"
              :value="metadata.id"
            />
          </el-select>
        </el-col>
      </el-row>
    </div>

      <!-- 主要查询构建区域 -->
      <div v-if="queryForm.metadataId" class="query-builder-main">
        <el-row :gutter="20">
          <!-- 左侧：可用字段 -->
          <el-col :span="6">
            <div class="fields-panel">
              <div class="panel-header">
                <h4><el-icon><List /></el-icon> 可用字段</h4>
                <el-input 
                  v-model="fieldSearchKeyword" 
                  placeholder="搜索字段..." 
                  size="small"
                  :prefix-icon="Search"
                />
              </div>
              <div class="fields-list">
                <div 
                  v-for="field in filteredFields" 
                  :key="field.name"
                  class="field-item"
                  draggable="true"
                  @dragstart="onDragStart($event, field)"
                  @dblclick="quickAddField(field)"
                >
                  <div class="field-info">
                    <span class="field-name">{{ field.name }}</span>
                    <span class="field-type">{{ field.type }}</span>
                  </div>
                  <div class="field-actions">
                    <el-button 
                      size="small" 
                      text 
                      @click="addToColumns(field)"
                      title="添加到列"
                    >
                      <el-icon><Plus /></el-icon>
                    </el-button>
                  </div>
                </div>
              </div>
            </div>
          </el-col>

          <!-- 中间：查询配置区域 -->
          <el-col :span="12">
            <div class="query-config-panel">
              <!-- 列配置 -->
              <div class="config-section">
                <div class="config-header">
                  <h4><el-icon><Grid /></el-icon> 列 (Columns)</h4>
                  <el-button 
                    size="small" 
                    text 
                    @click="clearColumns"
                    :disabled="queryForm.selectedFields.length === 0"
                  >
                    清空
                  </el-button>
                </div>
                <div 
                  class="drop-zone"
                  @drop="onDrop($event, 'columns')"
                  @dragover.prevent
                  @dragenter.prevent
                >
                  <div 
                    v-for="(field, index) in queryForm.selectedFields" 
                    :key="`col-${index}`"
                    class="dropped-field"
                    draggable="true"
                    @dragstart="onDragStart($event, field, 'columns', index)"
                  >
                    <div class="field-content">
                      <el-icon><Menu /></el-icon>
                      <span>{{ field.name }}</span>
                      <el-tag size="small" type="info">{{ field.type }}</el-tag>
                    </div>
                    <el-button 
                      size="small" 
                      text 
                      @click="removeFromColumns(index)"
                      class="remove-btn"
                    >
                      <el-icon><Close /></el-icon>
                    </el-button>
                  </div>
                  <div v-if="queryForm.selectedFields.length === 0" class="drop-hint">
                    拖拽字段到这里或双击字段快速添加
                  </div>
                </div>
              </div>

              <!-- 聚合指标配置 -->
              <div class="config-section">
                <div class="config-header">
                  <h4><el-icon><TrendCharts /></el-icon> 指标 (Metrics)</h4>
                  <el-button 
                    size="small" 
                    @click="showAggregateDialog = true"
                    type="primary"
                  >
                    添加指标
                  </el-button>
                </div>
                <div class="metrics-list">
                  <div 
                    v-for="(metric, index) in queryForm.aggregate.functions" 
                    :key="`metric-${index}`"
                    class="metric-item"
                  >
                    <div class="metric-content">
                      <el-tag type="success">{{ metric.function }}</el-tag>
                      <span>{{ metric.field }}</span>
                      <span v-if="metric.alias" class="metric-alias">({{ metric.alias }})</span>
                    </div>
                    <el-button 
                      size="small" 
                      text 
                      @click="removeMetric(index)"
                      class="remove-btn"
                    >
                      <el-icon><Close /></el-icon>
                    </el-button>
                  </div>
                  <div v-if="queryForm.aggregate.functions.length === 0" class="drop-hint">
                    点击"添加指标"创建聚合函数
                  </div>
                </div>
              </div>

              <!-- 分组配置 -->
              <div class="config-section">
                <div class="config-header">
                  <h4><el-icon><Operation /></el-icon> 分组 (Group By)</h4>
                  <el-button 
                    size="small" 
                    text 
                    @click="clearGroupBy"
                    :disabled="queryForm.aggregate.groupBy.length === 0"
                  >
                    清空
                  </el-button>
                </div>
                <div 
                  class="drop-zone"
                  @drop="onDrop($event, 'groupBy')"
                  @dragover.prevent
                  @dragenter.prevent
                >
                  <div 
                    v-for="(field, index) in queryForm.aggregate.groupBy" 
                    :key="`group-${index}`"
                    class="dropped-field"
                    draggable="true"
                    @dragstart="onDragStart($event, field, 'groupBy', index)"
                  >
                    <div class="field-content">
                      <el-icon><Menu /></el-icon>
                      <span>{{ field }}</span>
                      <el-tag size="small" type="warning">分组</el-tag>
                    </div>
                    <el-button 
                      size="small" 
                      text 
                      @click="removeFromGroupBy(index)"
                      class="remove-btn"
                    >
                      <el-icon><Close /></el-icon>
                    </el-button>
                  </div>
                  <div v-if="queryForm.aggregate.groupBy.length === 0" class="drop-hint">
                    拖拽字段到这里进行分组
                  </div>
                </div>
              </div>
            </div>
          </el-col>

          <!-- 右侧：过滤条件 -->
          <el-col :span="6">
            <div class="filters-panel">
              <div class="panel-header">
                <h4><el-icon><Filter /></el-icon> 过滤条件</h4>
                <el-button 
                  size="small" 
                  @click="showFilterDialog = true"
                  type="primary"
                >
                  添加过滤
                </el-button>
              </div>
              <div class="filters-list">
                <div 
                  v-for="(filter, index) in queryForm.filters" 
                  :key="`filter-${index}`"
                  class="filter-item"
                >
                  <div class="filter-content">
                    <div class="filter-field">{{ filter.field }}</div>
                    <div class="filter-operator">{{ getOperatorLabel(filter.operator) }}</div>
                    <div class="filter-value">{{ filter.value || '(空)' }}</div>
                  </div>
                  <el-button 
                    size="small" 
                    text 
                    @click="editFilter(index)"
                    class="edit-btn"
                  >
                    <el-icon><Edit /></el-icon>
                  </el-button>
                  <el-button 
                    size="small" 
                    text 
                    @click="removeFilter(index)"
                    class="remove-btn"
                  >
                    <el-icon><Close /></el-icon>
                  </el-button>
                </div>
                <div v-if="queryForm.filters.length === 0" class="drop-hint">
                  点击"添加过滤"创建过滤条件
                </div>
              </div>
            </div>
          </el-col>
        </el-row>
      </div>

      <!-- SQL预览和结果区域 -->
      <div v-if="queryForm.metadataId" class="results-section">
        <el-tabs v-model="activeTab" type="border-card">
          <el-tab-pane label="SQL预览" name="sql">
            <div class="sql-preview">
              <div class="sql-header">
                <h4>生成的SQL语句</h4>
                <el-button 
                  size="small" 
                  @click="copySQL"
                  :icon="DocumentIcon"
                >
                  复制
                </el-button>
              </div>
              <pre class="sql-content">{{ generatedSQL }}</pre>
            </div>
          </el-tab-pane>
          
          <el-tab-pane label="查询结果" name="results" :disabled="!queryResult">
            <div v-if="queryResult" class="query-result">
              <div class="result-header">
                <h4>查询结果</h4>
                <div class="result-stats">
                  <el-tag>共 {{ queryResult.total }} 条记录</el-tag>
                  <el-tag type="success">执行时间: {{ queryResult.executionTime }}ms</el-tag>
                </div>
              </div>
              <el-table :data="queryResult.data" border stripe max-height="400">
                <el-table-column 
                  v-for="column in queryResult.columns" 
                  :key="column.name"
                  :prop="column.name"
                  :label="column.name"
                  min-width="120"
                />
              </el-table>
            </div>
            <div v-else class="no-results">
              <el-empty description="暂无查询结果" />
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>

    <!-- 聚合指标对话框 -->
    <el-dialog v-model="showAggregateDialog" title="添加聚合指标" width="500px">
      <el-form :model="newMetric" label-width="80px">
        <el-form-item label="字段">
          <el-select v-model="newMetric.field" placeholder="选择字段" style="width: 100%;">
            <el-option 
              v-for="field in availableFields" 
              :key="field.name"
              :label="field.name"
              :value="field.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="聚合函数">
          <el-select v-model="newMetric.function" placeholder="选择聚合函数" style="width: 100%;">
            <el-option label="求和 (SUM)" value="SUM" />
            <el-option label="平均值 (AVG)" value="AVG" />
            <el-option label="计数 (COUNT)" value="COUNT" />
            <el-option label="去重计数 (COUNT DISTINCT)" value="COUNT_DISTINCT" />
            <el-option label="最大值 (MAX)" value="MAX" />
            <el-option label="最小值 (MIN)" value="MIN" />
          </el-select>
        </el-form-item>
        <el-form-item label="别名">
          <el-input v-model="newMetric.alias" placeholder="可选别名" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAggregateDialog = false">取消</el-button>
        <el-button type="primary" @click="addMetric">确定</el-button>
      </template>
    </el-dialog>

    <!-- 过滤条件对话框 -->
    <el-dialog v-model="showFilterDialog" title="添加过滤条件" width="500px">
      <el-form :model="newFilter" label-width="80px">
        <el-form-item label="字段">
          <el-select v-model="newFilter.field" placeholder="选择字段" style="width: 100%;">
            <el-option 
              v-for="field in availableFields" 
              :key="field.name"
              :label="field.name"
              :value="field.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="操作符">
          <el-select v-model="newFilter.operator" placeholder="选择操作符" style="width: 100%;">
            <el-option label="等于" value="=" />
            <el-option label="不等于" value="!=" />
            <el-option label="大于" value=">" />
            <el-option label="大于等于" value=">=" />
            <el-option label="小于" value="<" />
            <el-option label="小于等于" value="<=" />
            <el-option label="包含" value="LIKE" />
            <el-option label="不包含" value="NOT LIKE" />
            <el-option label="在范围内" value="IN" />
            <el-option label="不在范围内" value="NOT IN" />
            <el-option label="为空" value="IS NULL" />
            <el-option label="不为空" value="IS NOT NULL" />
          </el-select>
        </el-form-item>
        <el-form-item label="值">
          <el-input 
            v-model="newFilter.value" 
            placeholder="过滤值"
            :disabled="newFilter.operator === 'IS NULL' || newFilter.operator === 'IS NOT NULL'"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showFilterDialog = false">取消</el-button>
        <el-button type="primary" @click="addFilter">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { 
  Edit, List, Grid, TrendCharts, Operation, Filter, 
  Menu, Close, Plus, Search, Document as DocumentIcon
} from '@element-plus/icons-vue'
import { queryAPI, metadataAPI } from '../services/api'

const props = defineProps({
  isEdit: {
    type: Boolean,
    default: false
  },
  queryId: {
    type: String,
    default: ''
  }
})

// 响应式数据
const loading = ref(false)
const validating = ref(false)
const executing = ref(false)
const availableFields = ref([])
const queryResult = ref(null)
const metadataInfo = ref(null)
const metadataList = ref([])
const fieldSearchKeyword = ref('')
const activeTab = ref('sql')
const showAggregateDialog = ref(false)
const showFilterDialog = ref(false)
const editingFilterIndex = ref(-1)

// 拖拽相关
const draggedItem = ref(null)
const draggedFrom = ref(null)
const draggedIndex = ref(-1)

// 编辑查询
const queryData = ref(null);

// 查询表单
const queryForm = reactive({
  title: '',
  description: '',
  type: 'select',
  metadataId: '',
  selectedFields: [],
  filters: [],
  aggregate: {
    groupBy: [],
    functions: []
  }
})

// 新增指标表单
const newMetric = reactive({
  field: '',
  function: 'COUNT',
  alias: ''
})

// 新增过滤条件表单
const newFilter = reactive({
  field: '',
  operator: '=',
  value: ''
})

// 过滤后的字段列表
const filteredFields = computed(() => {
  if (!fieldSearchKeyword.value) return availableFields.value
  return availableFields.value.filter(field => 
    field.name.toLowerCase().includes(fieldSearchKeyword.value.toLowerCase())
  )
})

// 生成的SQL语句（从后端获取）
const generatedSQL = ref('-- 请选择字段或添加聚合指标')

// 前端生成的SQL语句（用于显示和对比）
const frontendSQL = computed(() => {
  if (queryForm.selectedFields.length === 0 && queryForm.aggregate.functions.length === 0) {
    return '-- 请选择字段或添加聚合指标'
  }
  
  let sql = 'SELECT '
  const selectParts = []
  
  // 处理列字段
  queryForm.selectedFields.forEach(field => {
    selectParts.push(field.name)
  })
  
  // 处理聚合指标
  queryForm.aggregate.functions.forEach(func => {
    const functionName = func.function === 'COUNT_DISTINCT' ? 'COUNT(DISTINCT' : func.function
    const closeParen = func.function === 'COUNT_DISTINCT' ? ')' : ''
    const alias = func.alias ? ` AS ${func.alias}` : ''
    selectParts.push(`${functionName}(${func.field}${closeParen})${alias}`)
  })
  
  // 处理分组字段（如果没有在SELECT中）
  queryForm.aggregate.groupBy.forEach(field => {
    if (!selectParts.some(part => part.includes(field))) {
      selectParts.push(field)
    }
  })
  
  sql += selectParts.join(', ')
  
  // 获取表名
  const tableName = getTableName()
  sql += `\nFROM ${tableName}`
  
  // 筛选条件
  if (queryForm.filters.length > 0) {
    sql += '\nWHERE '
    const conditions = queryForm.filters.map(filter => {
      if (filter.operator === 'IS NULL' || filter.operator === 'IS NOT NULL') {
        return `${filter.field} ${filter.operator}`
      }
      if (filter.operator === 'IN' || filter.operator === 'NOT IN') {
        return `${filter.field} ${filter.operator} (${filter.value})`
      }
      return `${filter.field} ${filter.operator} '${filter.value}'`
    })
    sql += conditions.join('\n  AND ')
  }
  
  // 分组
  if (queryForm.aggregate.groupBy.length > 0) {
    sql += `\nGROUP BY ${queryForm.aggregate.groupBy.join(', ')}`
  }
  
  return sql
})

// 从后端生成SQL
const generateSQL = async () => {
  if (!queryForm.metadataId) {
    generatedSQL.value = '-- 请先选择数据源'
    return
  }
  
  if (queryForm.selectedFields.length === 0 && queryForm.aggregate.functions.length === 0) {
    generatedSQL.value = '-- 请选择字段或添加聚合指标'
    return
  }
  
  try {
    const queryConfig = {
      type: queryForm.type,
      selectedFields: queryForm.selectedFields.map(field => field.name),
      filters: queryForm.filters,
      aggregate: queryForm.aggregate
    }
    
    const response = await queryAPI.build({
      config: queryConfig,
      metadata_id: queryForm.metadataId
    })
    
    generatedSQL.value = response?.sql || '-- SQL生成失败'
  } catch (error) {
    console.error('Generate SQL error:', error)
    generatedSQL.value = `-- SQL生成错误: ${error.message || error}`
  }
}

// 监听metadataId变化，自动加载字段
watch(() => queryForm.metadataId, async (newId, oldId) => {
  if (newId && newId !== oldId) {
    console.log('metadataId变化，重新加载字段:', oldId, '->', newId)
    await loadMetadataFields()
    // 清空已选择的字段
    if (queryData.value && queryData.value.metadata_id === newId) {
      const queryconfig = typeof queryData.value.config === 'string' ? JSON.parse(queryData.value.config) : queryData.value.config
      queryForm.filters = queryconfig.filters || []
      queryForm.selectedFields = []
      if (
        queryconfig.selectedFields &&
        queryconfig.selectedFields.length > 0
      ) {
        queryForm.selectedFields = availableFields.value.filter(field => queryconfig.selectedFields.includes(field.name))
      }
      queryForm.aggregate = queryconfig.aggregate || {
        functions: [],
        groupBy: []
      }
      queryForm.conditions = queryconfig.conditions || []
      queryForm.orderBy = queryconfig.order_by || []
      queryForm.limit = queryconfig.limit || 100
    } else {
      queryForm.filters = []
      queryForm.selectedFields = []
      queryForm.aggregate = {
        functions: [],
        groupBy: []
      }
      queryForm.conditions = []
      queryForm.orderBy = []
      queryForm.limit = 100
    }
  }
})

// 监听变化，自动更新SQL
watch(queryForm, () => {
  // 自动检测查询类型
  if (queryForm.aggregate.functions.length > 0 || queryForm.aggregate.groupBy.length > 0) {
    queryForm.type = 'aggregate'
  } else if (queryForm.selectedFields.length > 0) {
    queryForm.type = 'select'
  }
  
  // 自动生成SQL
  generateSQL()
}, { deep: true })

// 获取表名
const getTableName = () => {
  if (!metadataInfo.value) return 'unknown_table'
  
  // 如果有schema信息，使用schema.table格式
  if (metadataInfo.value.schema && metadataInfo.value.schema !== 'null') {
    return `${metadataInfo.value.schema}.${metadataInfo.value.name}`
  }
  
  return metadataInfo.value.name || 'unknown_table'
}

// 拖拽相关方法
const onDragStart = (event, field, from = 'fields', index = -1) => {
  draggedItem.value = field
  draggedFrom.value = from
  draggedIndex.value = index
  event.dataTransfer.effectAllowed = 'move'
}

const onDrop = (event, target) => {
  event.preventDefault()
  if (!draggedItem.value) return
  
  const field = draggedItem.value
  const from = draggedFrom.value
  
  if (target === 'columns') {
    if (from === 'fields' && !queryForm.selectedFields.some(f => f.name === field.name)) {
      queryForm.selectedFields.push(field)
    } else if (from === 'groupBy') {
      // 从分组移动到列
      removeFromGroupBy(draggedIndex.value)
      if (!queryForm.selectedFields.some(f => f.name === field)) {
        queryForm.selectedFields.push(field)
      }
    }
  } else if (target === 'groupBy') {
    if (from === 'fields' && !queryForm.aggregate.groupBy.includes(field.name)) {
      queryForm.aggregate.groupBy.push(field.name)
    } else if (from === 'columns') {
      // 从列移动到分组
      removeFromColumns(draggedIndex.value)
      if (!queryForm.aggregate.groupBy.includes(field.name)) {
        queryForm.aggregate.groupBy.push(field.name)
      }
    }
  }
  
  // 重置拖拽状态
  draggedItem.value = null
  draggedFrom.value = null
  draggedIndex.value = -1
}

// 字段操作方法
const quickAddField = (field) => {
  if (!queryForm.selectedFields.some(f => f.name === field.name)) {
    queryForm.selectedFields.push(field)
  }
}

const addToColumns = (field) => {
  if (!queryForm.selectedFields.some(f => f.name === field.name)) {
    queryForm.selectedFields.push(field)
  }
}

const removeFromColumns = (index) => {
  queryForm.selectedFields.splice(index, 1)
}

const clearColumns = () => {
  queryForm.selectedFields = []
}

const removeFromGroupBy = (index) => {
  queryForm.aggregate.groupBy.splice(index, 1)
}

const clearGroupBy = () => {
  queryForm.aggregate.groupBy = []
}

// 聚合指标相关方法
const addMetric = () => {
  if (!newMetric.field) {
    ElMessage.warning('请选择字段')
    return
  }
  
  queryForm.aggregate.functions.push({
    field: newMetric.field,
    function: newMetric.function,
    alias: newMetric.alias
  })
  
  // 重置表单
  newMetric.field = ''
  newMetric.function = 'COUNT'
  newMetric.alias = ''
  showAggregateDialog.value = false
  
  ElMessage.success('指标添加成功')
}

const removeMetric = (index) => {
  queryForm.aggregate.functions.splice(index, 1)
}

// 过滤条件相关方法
const addFilter = () => {
  if (!newFilter.field) {
    ElMessage.warning('请选择字段')
    return
  }
  
  if (!newFilter.operator) {
    ElMessage.warning('请选择操作符')
    return
  }
  
  if (editingFilterIndex.value >= 0) {
    // 编辑模式
    queryForm.filters[editingFilterIndex.value] = { ...newFilter }
    editingFilterIndex.value = -1
  } else {
    // 新增模式
    queryForm.filters.push({ ...newFilter })
  }
  
  // 重置表单
  newFilter.field = ''
  newFilter.operator = '='
  newFilter.value = ''
  showFilterDialog.value = false
  
  ElMessage.success(editingFilterIndex.value >= 0 ? '过滤条件更新成功' : '过滤条件添加成功')
}

const editFilter = (index) => {
  const filter = queryForm.filters[index]
  newFilter.field = filter.field
  newFilter.operator = filter.operator
  newFilter.value = filter.value
  editingFilterIndex.value = index
  showFilterDialog.value = true
}

const removeFilter = (index) => {
  queryForm.filters.splice(index, 1)
}

const getOperatorLabel = (operator) => {
  const labels = {
    '=': '等于',
    '!=': '不等于',
    '>': '大于',
    '>=': '大于等于',
    '<': '小于',
    '<=': '小于等于',
    'LIKE': '包含',
    'NOT LIKE': '不包含',
    'IN': '在范围内',
    'NOT IN': '不在范围内',
    'IS NULL': '为空',
    'IS NOT NULL': '不为空'
  }
  return labels[operator] || operator
}

const copySQL = async () => {
  try {
    // 确保复制的是后端生成的SQL，而不是提示文本
    const sqlToCopy = generatedSQL.value.includes('--') ? frontendSQL.value : generatedSQL.value
    await navigator.clipboard.writeText(sqlToCopy)
    ElMessage.success('SQL已复制到剪贴板')
  } catch (error) {
    ElMessage.error('复制失败')
  }
}

// 基础方法
const loadMetadataFields = async () => {
  try {
    loading.value = true
    const response = await metadataAPI.getDetail(queryForm.metadataId)
    const metadata = response // API拦截器已经提取了response.data，所以直接使用response
    
    // 检查metadata是否存在
    if (!metadata) {
      console.error('元数据为空:', response)
      ElMessage.error('元数据信息为空')
      return
    }
    // 保存元数据信息
    metadataInfo.value = metadata
    
    // 处理字段信息 - 根据实际API响应格式调整
    let fields = []
    // 优先检查columns字段（后端返回的主要格式）
    if (metadata.columns && Array.isArray(metadata.columns)) {
      // 格式1: { columns: [...] } - 后端标准格式
      fields = metadata.columns
    } else if (metadata.table_properties && metadata.table_properties.columns) {
      // 格式2: { table_properties: { columns: [...] } }
      fields = metadata.table_properties.columns
    } else if (metadata.fields) {
      // 格式3: { fields: [...] }
      fields = metadata.fields
    } else if (Array.isArray(metadata)) {
      // 格式4: 直接是字段数组
      fields = metadata
    } else {
      ElMessage.warning('未找到字段信息，可能该元数据类型不支持字段查询')
      availableFields.value = []
      return
    }
    
    // 标准化字段格式
    availableFields.value = fields.map((col, index) => {
      if (typeof col === 'string') {
        return { name: col, type: 'unknown', nullable: true }
      } else if (typeof col === 'object' && col !== null) {
        const normalizedField = {
          name: col.name || col.column_name || col.field || `unknown_${index}`,
          type: col.type || col.data_type || col.dataType || 'unknown',
          nullable: col.nullable !== undefined ? col.nullable : (col.is_nullable !== false)
        }
        return normalizedField
      }
      return { name: String(col), type: 'unknown', nullable: true }
    })
    if (availableFields.value.length === 0) {
      ElMessage.warning('未找到可用字段，请检查元数据配置')
    }
  } catch (error) {
    ElMessage.error(`加载元数据字段失败: ${error.message || error}`)
  } finally {
    loading.value = false
  }
}

const validateQuery = async () => {
  if (!queryForm.metadataId) {
    ElMessage.warning('请先选择数据源')
    return
  }
  
  if (generatedSQL.value.includes('-- 请选择字段') || generatedSQL.value.includes('-- 请先选择数据源')) {
    ElMessage.warning('请先选择字段或添加聚合指标')
    return
  }
  
  try {
    validating.value = true
    
    // 构建查询配置
    const queryConfig = {
      type: queryForm.type,
      selectedFields: queryForm.selectedFields.map(field => field.name),
      filters: queryForm.filters,
      aggregate: queryForm.aggregate
    }
    
    const response = await queryAPI.validate({
      config: queryConfig,
      metadata_id: queryForm.metadataId
    })
    
    const data = response
    if (data.valid) {
      ElMessage.success('查询语法正确')
      // 更新生成的SQL显示
      if (data.generatedSql) {
        generatedSQL.value = data.generatedSql
      }
    } else {
      ElMessage.error(`查询语法错误: ${data.error}`)
    }
  } catch (error) {
    console.error('Validate query error:', error)
    ElMessage.error(`验证查询失败: ${error.message || error}`)
  } finally {
    validating.value = false
  }
}

const executeQuery = async () => {
  if (!queryForm.metadataId) {
    ElMessage.warning('请先选择数据源')
    return
  }
  
  if (generatedSQL.value.includes('-- 请选择字段') || generatedSQL.value.includes('-- 请先选择数据源')) {
    ElMessage.warning('请先选择字段或添加聚合指标')
    return
  }
  
  try {
    executing.value = true
    
    // 构建查询配置
    const queryConfig = {
      type: queryForm.type,
      selectedFields: queryForm.selectedFields.map(field => field.name),
      filters: queryForm.filters,
      aggregate: queryForm.aggregate
    }
    
    const response = await queryAPI.execute({
      config: queryConfig,
      metadata_id: queryForm.metadataId
    })
    
    queryResult.value = response
    activeTab.value = 'results'
    ElMessage.success('查询执行成功')
  } catch (error) {
    console.error('Execute query error:', error)
    ElMessage.error(`执行查询失败: ${error.message || error}`)
  } finally {
    executing.value = false
  }
}

const saveQuery = async () => {
  if (!queryForm.title) {
    ElMessage.error('请输入查询标题')
    return
  }
  
  if (!queryForm.metadataId) {
    ElMessage.error('请选择数据源')
    return
  }
  
  if (queryForm.selectedFields.length === 0 && queryForm.aggregate.functions.length === 0) {
    ElMessage.error('请至少选择一个字段或添加聚合指标')
    return
  }
  
  try {
    // 确保SQL已生成
    if (generatedSQL.value.includes('-- 请选择字段') || generatedSQL.value.includes('-- 请先选择数据源')) {
      await generateSQL()
    }
    
    const queryData = {
      title: queryForm.title,
      description: queryForm.description,
      type: queryForm.type,
      metadata_id: queryForm.metadataId,
      config: {
        selectedFields: queryForm.selectedFields.map(field => field.name || field),
        filters: queryForm.filters,
        aggregate: queryForm.aggregate
      }
    }
    
    if (props.isEdit && props.queryId) {
      await queryAPI.update(props.queryId, queryData)
      ElMessage.success('查询更新成功')
    } else {
      await queryAPI.create(queryData)
      ElMessage.success('查询保存成功')
    }
  } catch (error) {
    console.error('Save query error:', error)
    ElMessage.error(`保存查询失败: ${error.message || error}`)
  }
}

// 加载元数据列表
const loadMetadataList = async () => {
  try {
    const response = await metadataAPI.getList()
    metadataList.value = response?.metadata || response || []
  } catch (error) {
    ElMessage.error('加载元数据列表失败')
  }
}

// 元数据变化时加载字段
const onMetadataChange = () => {
  if (queryForm.metadataId) {
    loadMetadataFields()
    // 清空之前的查询配置
    queryForm.selectedFields = []
    queryForm.filters = []
    queryForm.aggregate.groupBy = []
    queryForm.aggregate.functions = []
    queryResult.value = null
    generatedSQL.value = '-- 请选择字段或添加聚合指标'
  } else {
    availableFields.value = []
    metadataInfo.value = null
    generatedSQL.value = '-- 请先选择数据源'
  }
}

// 加载查询详情（编辑时使用）
const loadQueryDetail = async () => {
  if (!props.isEdit || !props.queryId) return
  
  try {
    loading.value = true
    const response = await queryAPI.getDetail(props.queryId)
    const query = response.data // 后端返回格式是{"data": query}，拦截器提取后仍需访问.data

    if (!query) {
      ElMessage.error('查询不存在')
      return
    }
    queryData.value = query;

    // 填充表单
    queryForm.title = query.title || ''
    queryForm.description = query.description || ''
    queryForm.type = query.type || 'select'
    queryForm.metadataId = query.metadata_id
    // 设置完ID后会重新加载字段，所以这里先不设置 
    
  } catch (error) {
    console.error('加载查询详情失败:', error)
    ElMessage.error('加载查询详情失败: ' + (error.response?.data?.error || error.message))
  } finally {
    loading.value = false
  }
}

// 生命周期
onMounted(async () => {
  await loadMetadataList()
  if (props.isEdit) {
    await loadQueryDetail()
  }
  
  // 监听来自面包屑的操作事件
  window.addEventListener('validate-query', validateQuery)
  window.addEventListener('execute-query', executeQuery)
  window.addEventListener('save-query', saveQuery)
})

onUnmounted(() => {
  // 移除事件监听
  window.removeEventListener('validate-query', validateQuery)
  window.removeEventListener('execute-query', executeQuery)
  window.removeEventListener('save-query', saveQuery)
})
</script>

<style scoped>
.query-builder {
  min-height: 100vh;
}

/* 查询标题和数据源选择区域 */
.query-header-section {
  background: white;
  padding: 20px;
  border-radius: 8px;
  margin-bottom: 20px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

/* 主要查询构建区域 */
.query-builder-main {
  background: white;
  padding: 20px;
  border-radius: 8px;
  margin-bottom: 20px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  min-height: 500px;
}

/* 左侧字段面板 */
.fields-panel {
  height: 100%;
  border: 1px solid #e4e7ed;
  border-radius: 6px;
  overflow: hidden;
}

.panel-header {
  background: #f8f9fa;
  padding: 15px;
  border-bottom: 1px solid #e4e7ed;
}

.panel-header h4 {
  margin: 0 0 10px 0;
  color: #303133;
  font-size: 14px;
  font-weight: 600;
  display: flex;
  align-items: center;
  gap: 6px;
}

.fields-list {
  height: calc(100% - 80px);
  overflow-y: auto;
  padding: 10px;
}

.field-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px;
  margin-bottom: 8px;
  background: #f8f9fa;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.field-item:hover {
  background: #e6f7ff;
  border-color: #409eff;
  transform: translateY(-1px);
  box-shadow: 0 2px 4px rgba(64, 158, 255, 0.2);
}

.field-item:active {
  transform: translateY(0);
}

.field-info {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.field-name {
  font-weight: 500;
  color: #303133;
}

.field-type {
  font-size: 12px;
  color: #909399;
}

.field-actions {
  opacity: 0;
  transition: opacity 0.3s ease;
}

.field-item:hover .field-actions {
  opacity: 1;
}

/* 中间配置面板 */
.query-config-panel {
  height: 100%;
  padding: 0 15px;
}

.config-section {
  margin-bottom: 20px;
  border: 1px solid #e4e7ed;
  border-radius: 6px;
  overflow: hidden;
}

.config-header {
  background: #f8f9fa;
  padding: 12px 15px;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.config-header h4 {
  margin: 0;
  color: #303133;
  font-size: 14px;
  font-weight: 600;
  display: flex;
  align-items: center;
  gap: 6px;
}

.drop-zone {
  min-height: 80px;
  padding: 15px;
  background: #fafbfc;
  border: 2px dashed #dcdfe6;
  border-radius: 4px;
  transition: all 0.3s ease;
}

.drop-zone:hover {
  border-color: #409eff;
  background: #f0f9ff;
}

.drop-zone.drag-over {
  border-color: #409eff;
  background: #e6f7ff;
}

.dropped-field {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px;
  margin-bottom: 8px;
  background: white;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  cursor: move;
  transition: all 0.3s ease;
}

.dropped-field:hover {
  border-color: #409eff;
  box-shadow: 0 2px 4px rgba(64, 158, 255, 0.2);
}

.field-content {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
}

.remove-btn {
  opacity: 0;
  transition: opacity 0.3s ease;
  color: #f56c6c;
}

.dropped-field:hover .remove-btn {
  opacity: 1;
}

.drop-hint {
  color: #909399;
  font-size: 14px;
  text-align: center;
  padding: 20px;
}

/* 指标列表 */
.metrics-list {
  padding: 15px;
  min-height: 80px;
}

.metric-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px;
  margin-bottom: 8px;
  background: #f0f9ff;
  border: 1px solid #b3d8ff;
  border-radius: 4px;
}

.metric-content {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
}

.metric-alias {
  color: #909399;
  font-size: 12px;
}

/* 右侧过滤面板 */
.filters-panel {
  height: 100%;
  border: 1px solid #e4e7ed;
  border-radius: 6px;
  overflow: hidden;
}

.filters-list {
  height: calc(100% - 80px);
  overflow-y: auto;
  padding: 15px;
}

.filter-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px;
  margin-bottom: 8px;
  background: #fff7e6;
  border: 1px solid #ffd591;
  border-radius: 4px;
}

.filter-content {
  display: flex;
  flex-direction: column;
  gap: 4px;
  flex: 1;
}

.filter-field {
  font-weight: 500;
  color: #303133;
}

.filter-operator {
  font-size: 12px;
  color: #409eff;
}

.filter-value {
  font-size: 12px;
  color: #606266;
}

.edit-btn {
  opacity: 0;
  transition: opacity 0.3s ease;
  color: #409eff;
  margin-right: 4px;
}

.filter-item:hover .edit-btn,
.filter-item:hover .remove-btn {
  opacity: 1;
}

/* 结果区域 */
.results-section {
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.sql-preview {
  padding: 20px;
}

.sql-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.sql-header h4 {
  margin: 0;
  color: #303133;
}

.sql-content {
  background: #f8f9fa;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  padding: 15px;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 13px;
  line-height: 1.5;
  color: #303133;
  overflow-x: auto;
  white-space: pre-wrap;
  margin: 0;
}

.query-result {
  padding: 20px;
}

.result-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.result-header h4 {
  margin: 0;
  color: #303133;
}

.result-stats {
  display: flex;
  gap: 10px;
}

.no-results {
  padding: 40px;
  text-align: center;
}

/* 加载状态 */
.loading-container {
  padding: 40px;
  text-align: center;
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .query-builder-main .el-col {
    margin-bottom: 20px;
  }
  
  .fields-panel,
  .filters-panel {
    height: 300px;
  }
  
  .query-config-panel {
    padding: 0;
  }
}

/* 动画效果 */
@keyframes fadeIn {
  from {
    opacity: 0;
    transform: translateY(10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.dropped-field,
.metric-item,
.filter-item {
  animation: fadeIn 0.3s ease;
}

/* 拖拽状态 */
.dragging {
  opacity: 0.5;
}

/* 滚动条样式 */
.fields-list::-webkit-scrollbar,
.filters-list::-webkit-scrollbar {
  width: 6px;
}

.fields-list::-webkit-scrollbar-track,
.filters-list::-webkit-scrollbar-track {
  background: #f1f1f1;
  border-radius: 3px;
}

.fields-list::-webkit-scrollbar-thumb,
.filters-list::-webkit-scrollbar-thumb {
  background: #c1c1c1;
  border-radius: 3px;
}

.fields-list::-webkit-scrollbar-thumb:hover,
.filters-list::-webkit-scrollbar-thumb:hover {
  background: #a8a8a8;
}
</style>>