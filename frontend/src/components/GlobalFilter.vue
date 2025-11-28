<template>
  <div class="global-filter">
    <el-card class="filter-card">
      <template #header>
        <div class="filter-header">
          <span>全局过滤器</span>
          <el-button size="small" text @click="showAddFilter = true">
            <el-icon><Plus /></el-icon>
            添加过滤器
          </el-button>
        </div>
      </template>

      <div class="filter-list">
        <div 
          v-for="filter in filters" 
          :key="filter.id"
          class="filter-item"
        >
          <div class="filter-info">
            <el-tag :type="getFilterType(filter.type)" size="small">
              {{ getFilterLabel(filter.type) }}
            </el-tag>
            <span class="filter-field">{{ filter.field }}</span>
            <span class="filter-operator">{{ getOperatorLabel(filter.operator) }}</span>
            <span class="filter-value">{{ formatFilterValue(filter) }}</span>
          </div>
          <div class="filter-actions">
            <el-button size="small" text @click="editFilter(filter)">
              <el-icon><Edit /></el-icon>
            </el-button>
            <el-button size="small" text type="danger" @click="removeFilter(filter)">
              <el-icon><Delete /></el-icon>
            </el-button>
          </div>
        </div>

        <div v-if="filters.length === 0" class="empty-filters">
          <el-empty description="暂无过滤器" :image-size="80">
            <el-button type="primary" @click="showAddFilter = true">
              添加第一个过滤器
            </el-button>
          </el-empty>
        </div>
      </div>
    </el-card>

    <!-- 添加/编辑过滤器对话框 -->
    <el-dialog 
      v-model="showAddFilter" 
      :title="editingFilter ? '编辑过滤器' : '添加过滤器'" 
      width="600px"
    >
      <el-form :model="filterForm" :rules="filterRules" ref="filterFormRef" label-width="100px">
        <el-form-item label="字段名称" prop="field">
          <el-select v-model="filterForm.field" placeholder="选择字段" style="width: 100%">
            <el-option 
              v-for="field in availableFields" 
              :key="field.name"
              :label="`${field.name} (${field.type})`"
              :value="field.name"
            />
          </el-select>
        </el-form-item>

        <el-form-item label="过滤类型" prop="type">
          <el-select v-model="filterForm.type" placeholder="选择过滤类型" style="width: 100%">
            <el-option label="等于" value="equals" />
            <el-option label="不等于" value="not_equals" />
            <el-option label="大于" value="greater_than" />
            <el-option label="大于等于" value="greater_equal" />
            <el-option label="小于" value="less_than" />
            <el-option label="小于等于" value="less_equal" />
            <el-option label="包含" value="contains" />
            <el-option label="不包含" value="not_contains" />
            <el-option label="开始于" value="starts_with" />
            <el-option label="结束于" value="ends_with" />
            <el-option label="为空" value="is_null" />
            <el-option label="不为空" value="is_not_null" />
            <el-option label="在范围内" value="in" />
            <el-option label="不在范围内" value="not_in" />
          </el-select>
        </el-form-item>

        <el-form-item 
          v-if="!['is_null', 'is_not_null'].includes(filterForm.type)" 
          label="过滤值" 
          prop="value"
        >
          <!-- 日期类型 -->
          <el-date-picker
            v-if="selectedFieldType === 'date' || selectedFieldType === 'datetime'"
            v-model="filterForm.value"
            :type="filterForm.type === 'in' || filterForm.type === 'not_in' ? 'dates' : 'datetime'"
            placeholder="选择日期"
            style="width: 100%"
          />
          <!-- 数字类型 -->
          <el-input-number
            v-else-if="['number', 'integer', 'float'].includes(selectedFieldType)"
            v-model="filterForm.value"
            :controls="filterForm.type === 'in' || filterForm.type === 'not_in'"
            placeholder="输入数值"
            style="width: 100%"
          />
          <!-- 多选类型 -->
          <el-select
            v-else-if="filterForm.type === 'in' || filterForm.type === 'not_in'"
            v-model="filterForm.value"
            multiple
            filterable
            allow-create
            placeholder="输入或选择值"
            style="width: 100%"
          >
            <!-- 这里可以根据字段类型提供选项 -->
          </el-select>
          <!-- 文本类型 -->
          <el-input
            v-else
            v-model="filterForm.value"
            placeholder="输入过滤值"
            style="width: 100%"
          />
        </el-form-item>

        <el-form-item label="应用范围">
          <el-checkbox-group v-model="filterForm.scope">
            <el-checkbox label="all">所有图表</el-checkbox>
            <el-checkbox label="selected">指定图表</el-checkbox>
          </el-checkbox-group>
        </el-form-item>

        <el-form-item v-if="filterForm.scope.includes('selected')" label="选择图表">
          <el-select v-model="filterForm.charts" multiple placeholder="选择要应用过滤器的图表">
            <el-option 
              v-for="chart in charts" 
              :key="chart.id"
              :label="chart.title"
              :value="chart.id"
            />
          </el-select>
        </el-form-item>
      </el-form>

      <template #footer>
        <el-button @click="showAddFilter = false">取消</el-button>
        <el-button type="primary" @click="saveFilter">
          {{ editingFilter ? '更新' : '添加' }}
        </el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { Plus, Edit, Delete } from '@element-plus/icons-vue'

const props = defineProps({
  filters: {
    type: Array,
    default: () => []
  },
  availableFields: {
    type: Array,
    default: () => []
  },
  charts: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['add', 'update', 'remove', 'change'])

// 响应式数据
const showAddFilter = ref(false)
const editingFilter = ref(null)
const filterFormRef = ref()

// 过滤器表单
const filterForm = reactive({
  id: null,
  field: '',
  type: 'equals',
  value: null,
  scope: ['all'],
  charts: []
})

// 表单验证规则
const filterRules = {
  field: [
    { required: true, message: '请选择字段', trigger: 'change' }
  ],
  type: [
    { required: true, message: '请选择过滤类型', trigger: 'change' }
  ],
  value: [
    { required: true, message: '请输入过滤值', trigger: 'blur' }
  ]
}

// 计算属性
const selectedFieldType = computed(() => {
  const field = props.availableFields.find(f => f.name === filterForm.field)
  return field?.type || 'string'
})

// 方法
const getFilterType = (type) => {
  const typeMap = {
    'equals': '',
    'not_equals': 'warning',
    'greater_than': 'success',
    'greater_equal': 'success',
    'less_than': 'danger',
    'less_equal': 'danger',
    'contains': 'info',
    'not_contains': 'warning',
    'starts_with': 'info',
    'ends_with': 'info',
    'is_null': 'warning',
    'is_not_null': 'success',
    'in': 'primary',
    'not_in': 'warning'
  }
  return typeMap[type] || ''
}

const getFilterLabel = (type) => {
  const labelMap = {
    'equals': '等于',
    'not_equals': '不等于',
    'greater_than': '大于',
    'greater_equal': '大于等于',
    'less_than': '小于',
    'less_equal': '小于等于',
    'contains': '包含',
    'not_contains': '不包含',
    'starts_with': '开始于',
    'ends_with': '结束于',
    'is_null': '为空',
    'is_not_null': '不为空',
    'in': '在范围内',
    'not_in': '不在范围内'
  }
  return labelMap[type] || type
}

const getOperatorLabel = (operator) => {
  const operatorMap = {
    'equals': '=',
    'not_equals': '≠',
    'greater_than': '>',
    'greater_equal': '≥',
    'less_than': '<',
    'less_equal': '≤',
    'contains': '∋',
    'not_contains': '∌',
    'starts_with': '^',
    'ends_with': '$',
    'is_null': 'IS NULL',
    'is_not_null': 'IS NOT NULL',
    'in': '∈',
    'not_in': '∉'
  }
  return operatorMap[operator] || operator
}

const formatFilterValue = (filter) => {
  if (filter.value === null || filter.value === undefined) {
    return ''
  }
  
  if (Array.isArray(filter.value)) {
    return `[${filter.value.join(', ')}]`
  }
  
  if (typeof filter.value === 'object' && filter.value instanceof Date) {
    return filter.value.toLocaleDateString()
  }
  
  return String(filter.value)
}

const editFilter = (filter) => {
  editingFilter.value = filter
  Object.assign(filterForm, {
    id: filter.id,
    field: filter.field,
    type: filter.type,
    value: filter.value,
    scope: filter.scope || ['all'],
    charts: filter.charts || []
  })
  showAddFilter.value = true
}

const removeFilter = (filter) => {
  emit('remove', filter)
}

const saveFilter = async () => {
  try {
    await filterFormRef.value.validate()
    
    const filterData = {
      id: filterForm.id || Date.now().toString(),
      field: filterForm.field,
      type: filterForm.type,
      value: filterForm.value,
      scope: filterForm.scope,
      charts: filterForm.charts
    }

    if (editingFilter.value) {
      emit('update', filterData)
      ElMessage.success('过滤器更新成功')
    } else {
      emit('add', filterData)
      ElMessage.success('过滤器添加成功')
    }

    showAddFilter.value = false
    resetForm()
  } catch (error) {
    console.error('保存过滤器失败:', error)
  }
}

const resetForm = () => {
  editingFilter.value = null
  Object.assign(filterForm, {
    id: null,
    field: '',
    type: 'equals',
    value: null,
    scope: ['all'],
    charts: []
  })
  filterFormRef.value?.resetFields()
}

// 监听字段变化，重置过滤值
watch(() => filterForm.field, () => {
  filterForm.value = null
})

// 监听过滤类型变化，重置过滤值
watch(() => filterForm.type, (newType) => {
  if (['is_null', 'is_not_null'].includes(newType)) {
    filterForm.value = null
  } else if (['in', 'not_in'].includes(newType)) {
    filterForm.value = []
  } else {
    filterForm.value = null
  }
})
</script>

<style scoped>
.global-filter {
  width: 100%;
}

.filter-card {
  margin-bottom: 20px;
}

.filter-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.filter-list {
  max-height: 400px;
  overflow-y: auto;
}

.filter-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px;
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  margin-bottom: 8px;
  transition: all 0.3s ease;
}

.filter-item:hover {
  border-color: #409eff;
  background-color: #f0f9ff;
}

.filter-info {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: 1;
}

.filter-field {
  font-weight: 500;
  color: #303133;
}

.filter-operator {
  color: #909399;
  font-family: monospace;
}

.filter-value {
  color: #606266;
  background: #f5f7fa;
  padding: 2px 6px;
  border-radius: 4px;
  font-size: 12px;
}

.filter-actions {
  display: flex;
  gap: 4px;
  opacity: 0;
  transition: opacity 0.3s ease;
}

.filter-item:hover .filter-actions {
  opacity: 1;
}

.empty-filters {
  text-align: center;
  padding: 40px 20px;
}

:deep(.el-form-item__label) {
  font-weight: 500;
}
</style>