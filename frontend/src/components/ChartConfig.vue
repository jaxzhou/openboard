<template>
  <div class="chart-config">
    <el-form :model="localConfig" label-width="100px">
      <!-- 折线图配置 -->
      <template v-if="chartType === 'line'">
        <el-form-item label="X轴字段">
          <el-select v-model="localConfig.xField" placeholder="选择X轴字段" style="width: 100%">
            <el-option
              v-for="field in availableFields"
              :key="field.name"
              :label="field.name"
              :value="field.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="Y轴字段">
          <el-select v-model="localConfig.yField" placeholder="选择Y轴字段" style="width: 100%">
            <el-option
              v-for="field in numericFields"
              :key="field.name"
              :label="field.name"
              :value="field.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="平滑曲线">
          <el-switch v-model="localConfig.smooth" />
        </el-form-item>
        <el-form-item label="显示数据点">
          <el-switch v-model="localConfig.showPoints" />
        </el-form-item>
      </template>

      <!-- 柱状图配置 -->
      <template v-if="chartType === 'bar'">
        <el-form-item label="X轴字段">
          <el-select v-model="localConfig.xField" placeholder="选择X轴字段" style="width: 100%">
            <el-option
              v-for="field in availableFields"
              :key="field.name"
              :label="field.name"
              :value="field.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="Y轴字段">
          <el-select v-model="localConfig.yField" placeholder="选择Y轴字段" style="width: 100%">
            <el-option
              v-for="field in numericFields"
              :key="field.name"
              :label="field.name"
              :value="field.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="柱状图样式">
          <el-radio-group v-model="localConfig.barStyle">
            <el-radio label="normal">普通</el-radio>
            <el-radio label="stacked">堆叠</el-radio>
          </el-radio-group>
        </el-form-item>
      </template>

      <!-- 饼图配置 -->
      <template v-if="chartType === 'pie'">
        <el-form-item label="标签字段">
          <el-select v-model="localConfig.labelField" placeholder="选择标签字段" style="width: 100%">
            <el-option
              v-for="field in availableFields"
              :key="field.name"
              :label="field.name"
              :value="field.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="数值字段">
          <el-select v-model="localConfig.valueField" placeholder="选择数值字段" style="width: 100%">
            <el-option
              v-for="field in numericFields"
              :key="field.name"
              :label="field.name"
              :value="field.name"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="显示百分比">
          <el-switch v-model="localConfig.showPercentage" />
        </el-form-item>
      </template>

      <!-- 表格配置 -->
      <template v-if="chartType === 'table'">
        <el-form-item label="分页大小">
          <el-input-number v-model="localConfig.pageSize" :min="10" :max="100" :step="10" />
        </el-form-item>
        <el-form-item label="显示边框">
          <el-switch v-model="localConfig.border" />
        </el-form-item>
        <el-form-item label="斑马纹">
          <el-switch v-model="localConfig.stripe" />
        </el-form-item>
      </template>

      <!-- 通用配置 -->
      <el-divider>通用配置</el-divider>
      <el-form-item label="图表标题">
        <el-input v-model="localConfig.title" placeholder="输入图表标题" />
      </el-form-item>
      <el-form-item label="主题颜色">
        <el-select v-model="localConfig.theme" placeholder="选择主题" style="width: 100%">
          <el-option label="默认" value="default" />
          <el-option label="蓝色" value="blue" />
          <el-option label="绿色" value="green" />
          <el-option label="橙色" value="orange" />
          <el-option label="紫色" value="purple" />
        </el-select>
      </el-form-item>
    </el-form>

    <div class="config-actions">
      <el-button @click="handleCancel">取消</el-button>
      <el-button type="primary" @click="handleSave">保存</el-button>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, watch, computed } from 'vue'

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

const emit = defineEmits(['save', 'cancel'])

// 本地配置
const localConfig = reactive({
  // 折线图/柱状图配置
  xField: '',
  yField: '',
  smooth: false,
  showPoints: true,
  barStyle: 'normal',
  
  // 饼图配置
  labelField: '',
  valueField: '',
  showPercentage: true,
  
  // 表格配置
  pageSize: 20,
  border: true,
  stripe: true,
  
  // 通用配置
  title: '',
  theme: 'default',
  
  ...props.config
})

// 模拟可用字段（实际应该从查询结果中获取）
const availableFields = ref([
  { name: 'name', type: 'string' },
  { name: 'value', type: 'number' },
  { name: 'date', type: 'date' },
  { name: 'category', type: 'string' },
  { name: 'count', type: 'number' }
])

// 数值字段
const numericFields = computed(() => {
  return availableFields.value.filter(field => field.type === 'number')
})

// 监听配置变化
watch(() => props.config, (newConfig) => {
  Object.assign(localConfig, newConfig)
}, { deep: true })

// 保存配置
const handleSave = () => {
  emit('save', { ...localConfig })
}

// 取消
const handleCancel = () => {
  emit('cancel')
}
</script>

<style scoped>
.chart-config {
  padding: 20px;
}

.config-actions {
  margin-top: 20px;
  text-align: right;
}

.config-actions .el-button {
  margin-left: 10px;
}
</style>