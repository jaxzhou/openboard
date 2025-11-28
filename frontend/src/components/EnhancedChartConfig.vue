<template>
  <div class="enhanced-chart-config">
    <el-tabs v-model="activeTab" type="border-card">
      <!-- 基础配置 -->
      <el-tab-pane label="基础配置" name="basic">
        <el-form :model="localConfig" label-width="120px">
          <el-form-item label="图表标题">
            <el-input v-model="localConfig.title" placeholder="输入图表标题" />
          </el-form-item>
          <el-form-item label="图表描述">
            <el-input 
              v-model="localConfig.description" 
              type="textarea" 
              :rows="2"
              placeholder="输入图表描述"
            />
          </el-form-item>
          <el-form-item label="主题颜色">
            <el-select v-model="localConfig.theme" placeholder="选择主题" style="width: 100%">
              <el-option label="默认主题" value="default" />
              <el-option label="商务蓝" value="business" />
              <el-option label="成功绿" value="success" />
              <el-option label="警告橙" value="warning" />
              <el-option label="危险红" value="danger" />
              <el-option label="信息灰" value="info" />
              <el-option label="自定义" value="custom" />
            </el-select>
          </el-form-item>
          <el-form-item v-if="localConfig.theme === 'custom'" label="自定义颜色">
            <div class="color-palette">
              <el-color-picker 
                v-for="(color, index) in localConfig.customColors" 
                :key="index"
                v-model="localConfig.customColors[index]"
                show-alpha
              />
              <el-button size="small" @click="addColor">添加颜色</el-button>
            </div>
          </el-form-item>
        </el-form>
      </el-tab-pane>

      <!-- 数据配置 -->
      <el-tab-pane label="数据配置" name="data">
        <el-form :model="localConfig" label-width="120px">
          <!-- 折线图/柱状图配置 -->
          <template v-if="['line', 'bar'].includes(chartType)">
            <el-form-item label="X轴字段">
              <el-select v-model="localConfig.xField" placeholder="选择X轴字段" style="width: 100%">
                <el-option
                  v-for="field in availableFields"
                  :key="field.name"
                  :label="`${field.name} (${field.type})`"
                  :value="field.name"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="Y轴字段">
              <el-select v-model="localConfig.yField" placeholder="选择Y轴字段" style="width: 100%">
                <el-option
                  v-for="field in numericFields"
                  :key="field.name"
                  :label="`${field.name} (${field.type})`"
                  :value="field.name"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="聚合方式">
              <el-select v-model="localConfig.aggregation" placeholder="选择聚合方式">
                <el-option label="求和" value="sum" />
                <el-option label="平均值" value="avg" />
                <el-option label="最大值" value="max" />
                <el-option label="最小值" value="min" />
                <el-option label="计数" value="count" />
                <el-option label="去重计数" value="count_distinct" />
              </el-select>
            </el-form-item>
            <el-form-item label="时间序列">
              <el-switch 
                v-model="localConfig.timeSeries"
                active-text="启用"
                inactive-text="禁用"
              />
              <div class="form-tip">启用后将对时间字段进行特殊处理</div>
            </el-form-item>
          </template>

          <!-- 饼图配置 -->
          <template v-if="chartType === 'pie'">
            <el-form-item label="标签字段">
              <el-select v-model="localConfig.labelField" placeholder="选择标签字段" style="width: 100%">
                <el-option
                  v-for="field in availableFields"
                  :key="field.name"
                  :label="`${field.name} (${field.type})`"
                  :value="field.name"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="数值字段">
              <el-select v-model="localConfig.valueField" placeholder="选择数值字段" style="width: 100%">
                <el-option
                  v-for="field in numericFields"
                  :key="field.name"
                  :label="`${field.name} (${field.type})`"
                  :value="field.name"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="显示方式">
              <el-radio-group v-model="localConfig.pieType">
                <el-radio label="pie">饼图</el-radio>
                <el-radio label="donut">环形图</el-radio>
              </el-radio-group>
            </el-form-item>
          </template>

          <!-- 表格配置 -->
          <template v-if="chartType === 'table'">
            <el-form-item label="分页大小">
              <el-input-number v-model="localConfig.pageSize" :min="10" :max="100" :step="10" />
            </el-form-item>
            <el-form-item label="显示设置">
              <el-checkbox-group v-model="localConfig.tableOptions">
                <el-checkbox label="border">显示边框</el-checkbox>
                <el-checkbox label="stripe">斑马纹</el-checkbox>
                <el-checkbox label="hover">悬停高亮</el-checkbox>
                <el-checkbox label="size">紧凑模式</el-checkbox>
              </el-checkbox-group>
            </el-form-item>
          </template>

          <!-- 指标卡配置 -->
          <template v-if="chartType === 'card'">
            <el-form-item label="主指标">
              <el-select v-model="localConfig.mainMetric" placeholder="选择主指标" style="width: 100%">
                <el-option
                  v-for="field in numericFields"
                  :key="field.name"
                  :label="`${field.name} (${field.type})`"
                  :value="field.name"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="对比指标">
              <el-select v-model="localConfig.compareMetric" placeholder="选择对比指标（可选）" style="width: 100%">
                <el-option label="无" value="" />
                <el-option
                  v-for="field in numericFields"
                  :key="field.name"
                  :label="`${field.name} (${field.type})`"
                  :value="field.name"
                />
              </el-select>
            </el-form-item>
            <el-form-item label="趋势显示">
              <el-switch v-model="localConfig.showTrend" />
            </el-form-item>
          </template>
        </el-form>
      </el-tab-pane>

      <!-- 样式配置 -->
      <el-tab-pane label="样式配置" name="style">
        <el-form :model="localConfig" label-width="120px">
          <!-- 通用样式 -->
          <el-form-item label="图表透明度">
            <el-slider v-model="localConfig.opacity" :min="0" :max="1" :step="0.1" />
          </el-form-item>
          <el-form-item label="边框圆角">
            <el-input-number v-model="localConfig.borderRadius" :min="0" :max="20" />
          </el-form-item>

          <!-- 折线图特有样式 -->
          <template v-if="chartType === 'line'">
            <el-form-item label="线条样式">
              <el-radio-group v-model="localConfig.lineStyle">
                <el-radio label="solid">实线</el-radio>
                <el-radio label="dashed">虚线</el-radio>
                <el-radio label="dotted">点线</el-radio>
              </el-radio-group>
            </el-form-item>
            <el-form-item label="曲线平滑">
              <el-switch v-model="localConfig.smooth" />
            </el-form-item>
            <el-form-item label="显示数据点">
              <el-switch v-model="localConfig.showPoints" />
            </el-form-item>
            <el-form-item label="填充区域">
              <el-switch v-model="localConfig.fillArea" />
            </el-form-item>
          </template>

          <!-- 柱状图特有样式 -->
          <template v-if="chartType === 'bar'">
            <el-form-item label="柱状图样式">
              <el-radio-group v-model="localConfig.barStyle">
                <el-radio label="normal">普通</el-radio>
                <el-radio label="stacked">堆叠</el-radio>
                <el-radio label="grouped">分组</el-radio>
              </el-radio-group>
            </el-form-item>
            <el-form-item label="柱子宽度">
              <el-slider v-model="localConfig.barWidth" :min="0.1" :max="1" :step="0.1" />
            </el-form-item>
          </template>

          <!-- 饼图特有样式 -->
          <template v-if="chartType === 'pie'">
            <el-form-item label="显示百分比">
              <el-switch v-model="localConfig.showPercentage" />
            </el-form-item>
            <el-form-item label="显示图例">
              <el-switch v-model="localConfig.showLegend" />
            </el-form-item>
            <el-form-item label="图例位置">
              <el-select v-model="localConfig.legendPosition">
                <el-option label="顶部" value="top" />
                <el-option label="底部" value="bottom" />
                <el-option label="左侧" value="left" />
                <el-option label="右侧" value="right" />
              </el-select>
            </el-form-item>
          </template>
        </el-form>
      </el-tab-pane>

      <!-- 交互配置 -->
      <el-tab-pane label="交互配置" name="interaction">
        <el-form :model="localConfig" label-width="120px">
          <el-form-item label="启用缩放">
            <el-switch v-model="localConfig.zoomEnabled" />
          </el-form-item>
          <el-form-item label="启用平移">
            <el-switch v-model="localConfig.panEnabled" />
          </el-form-item>
          <el-form-item label="数据钻取">
            <el-switch v-model="localConfig.drillDown" />
            <div class="form-tip">启用后可点击图表元素进行数据钻取</div>
          </el-form-item>
          <el-form-item label="图表联动">
            <el-switch v-model="localConfig.crossFilter" />
            <div class="form-tip">启用后可与其他图表进行数据联动</div>
          </el-form-item>
          <el-form-item label="悬停提示">
            <el-switch v-model="localConfig.showTooltip" />
          </el-form-item>
          <el-form-item v-if="localConfig.showTooltip" label="提示框内容">
            <el-checkbox-group v-model="localConfig.tooltipContent">
              <el-checkbox label="value">数值</el-checkbox>
              <el-checkbox label="percentage">百分比</el-checkbox>
              <el-checkbox label="trend">趋势</el-checkbox>
              <el-checkbox label="comparison">对比</el-checkbox>
            </el-checkbox-group>
          </el-form-item>
        </el-form>
      </el-tab-pane>

      <!-- 高级配置 -->
      <el-tab-pane label="高级配置" name="advanced">
        <el-form :model="localConfig" label-width="120px">
          <el-form-item label="数据限制">
            <el-input-number v-model="localConfig.dataLimit" :min="0" placeholder="0为不限制" />
            <div class="form-tip">限制显示的数据条数，提高性能</div>
          </el-form-item>
          <el-form-item label="缓存时间">
            <el-input-number v-model="localConfig.cacheTime" :min="0" placeholder="秒，0为不缓存" />
          </el-form-item>
          <el-form-item label="自定义SQL">
            <el-switch v-model="localConfig.useCustomSQL" />
          </el-form-item>
          <el-form-item v-if="localConfig.useCustomSQL" label="SQL语句">
            <el-input 
              v-model="localConfig.customSQL"
              type="textarea"
              :rows="6"
              placeholder="输入自定义SQL语句"
            />
          </el-form-item>
          <el-form-item label="自定义配置">
            <el-input 
              v-model="localConfig.customConfig"
              type="textarea"
              :rows="4"
              placeholder="输入JSON格式的自定义配置"
            />
          </el-form-item>
        </el-form>
      </el-tab-pane>
    </el-tabs>

    <div class="config-actions">
      <el-button @click="handlePreview">预览效果</el-button>
      <el-button @click="handleReset">重置配置</el-button>
      <el-button @click="handleCancel">取消</el-button>
      <el-button type="primary" @click="handleSave">保存配置</el-button>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, watch, computed } from 'vue'
import { ElMessage } from 'element-plus'

const props = defineProps({
  chartType: {
    type: String,
    required: true
  },
  config: {
    type: Object,
    default: () => ({})
  },
  availableFields: {
    type: Array,
    default: () => []
  }
})

const emit = defineEmits(['save', 'cancel', 'preview'])

// 当前激活的标签页
const activeTab = ref('basic')

// 本地配置
const localConfig = reactive({
  // 基础配置
  title: '',
  description: '',
  theme: 'default',
  customColors: ['#409EFF', '#67C23A', '#E6A23C', '#F56C6C', '#909399'],
  
  // 数据配置
  xField: '',
  yField: '',
  aggregation: 'sum',
  timeSeries: false,
  labelField: '',
  valueField: '',
  pieType: 'pie',
  pageSize: 20,
  tableOptions: ['border', 'stripe'],
  mainMetric: '',
  compareMetric: '',
  showTrend: true,
  
  // 样式配置
  opacity: 1,
  borderRadius: 8,
  lineStyle: 'solid',
  smooth: false,
  showPoints: true,
  fillArea: false,
  barStyle: 'normal',
  barWidth: 0.6,
  showPercentage: true,
  showLegend: true,
  legendPosition: 'bottom',
  
  // 交互配置
  zoomEnabled: false,
  panEnabled: false,
  drillDown: false,
  crossFilter: false,
  showTooltip: true,
  tooltipContent: ['value'],
  
  // 高级配置
  dataLimit: 0,
  cacheTime: 300,
  useCustomSQL: false,
  customSQL: '',
  customConfig: '',
  
  ...props.config
})

// 数值字段
const numericFields = computed(() => {
  return props.availableFields.filter(field => 
    ['number', 'integer', 'float', 'decimal'].includes(field.type.toLowerCase())
  )
})

// 监听配置变化
watch(() => props.config, (newConfig) => {
  Object.assign(localConfig, newConfig)
}, { deep: true })

// 方法
const addColor = () => {
  localConfig.customColors.push('#' + Math.floor(Math.random()*16777215).toString(16))
}

const handlePreview = () => {
  emit('preview', { ...localConfig })
}

const handleReset = () => {
  Object.assign(localConfig, {
    title: '',
    description: '',
    theme: 'default',
    xField: '',
    yField: '',
    aggregation: 'sum',
    // ... 其他默认值
  })
  ElMessage.success('配置已重置')
}

const handleSave = () => {
  emit('save', { ...localConfig })
}

const handleCancel = () => {
  emit('cancel')
}
</script>

<style scoped>
.enhanced-chart-config {
  padding: 20px;
}

.color-palette {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
}

.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}

.config-actions {
  margin-top: 20px;
  text-align: right;
  border-top: 1px solid #e4e7ed;
  padding-top: 16px;
}

.config-actions .el-button {
  margin-left: 10px;
}

:deep(.el-tabs__content) {
  padding: 20px 0;
}

:deep(.el-form-item__label) {
  font-weight: 500;
}

:deep(.el-checkbox-group) {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}
</style>