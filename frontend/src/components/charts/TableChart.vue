<template>
  <div class="table-chart">
    <el-table
      :data="tableData"
      :border="config.border !== false"
      :stripe="config.stripe !== false"
      :height="tableHeight"
      style="width: 100%"
      v-loading="loading"
    >
      <el-table-column
        v-for="column in columns"
        :key="column.prop"
        :prop="column.prop"
        :label="column.label"
        :width="column.width"
        :min-width="column.minWidth || 100"
        :formatter="column.formatter"
        :sortable="column.sortable"
      />
    </el-table>
    
    <div class="table-pagination" v-if="showPagination">
      <el-pagination
        v-model:current-page="currentPage"
        v-model:page-size="pageSize"
        :page-sizes="[10, 20, 50, 100]"
        :total="total"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted } from 'vue'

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

const loading = ref(false)
const currentPage = ref(1)
const pageSize = ref(props.config.pageSize || 20)

// 计算表格数据
const tableData = computed(() => {
  if (!props.data || !props.data.data) return []
  
  const start = (currentPage.value - 1) * pageSize.value
  const end = start + pageSize.value
  return props.data.data.slice(start, end)
})

// 计算列定义
const columns = computed(() => {
  if (!props.data || !props.data.columns) return []
  
  return props.data.columns.map(column => ({
    prop: column,
    label: column,
    minWidth: column === 'id' ? 80 : 120,
    sortable: true
  }))
})

// 计算总数
const total = computed(() => {
  return props.data?.total || props.data?.data?.length || 0
})

// 是否显示分页
const showPagination = computed(() => {
  return total.value > pageSize.value
})

// 表格高度
const tableHeight = computed(() => {
  return props.config.height || 400
})

// 处理分页大小变化
const handleSizeChange = (size) => {
  pageSize.value = size
  currentPage.value = 1
}

// 处理当前页变化
const handleCurrentChange = (page) => {
  currentPage.value = page
}

// 监听数据变化，重置分页
watch(() => props.data, () => {
  currentPage.value = 1
}, { deep: true })

onMounted(() => {
  // 初始化分页设置
  if (props.config.pageSize) {
    pageSize.value = props.config.pageSize
  }
})
</script>

<style scoped>
.table-chart {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
}

.table-pagination {
  margin-top: 16px;
  text-align: right;
}

:deep(.el-table) {
  flex: 1;
}

:deep(.el-table__body-wrapper) {
  overflow-y: auto;
}
</style>