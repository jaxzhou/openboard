<template>
  <div class="chart-editor-page">
    <div class="editor-container">
      <ChartEditor 
        :chart="chart"
        :is-editing="isEditing"
        @save="handleSave"
        @cancel="handleCancel"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import ChartEditor from '../components/ChartEditor.vue'
import { chartAPI } from '../services/api'

const route = useRoute()
const router = useRouter()

const chart = ref(null)
const isEditing = ref(false)

// 方法
const loadChart = async () => {
  if (route.params.id) {
    try {
      const response = await chartAPI.getDetail(route.params.id)
      chart.value = response
      isEditing.value = true
    } catch (error) {
      console.error('加载图表失败:', error)
      ElMessage.error('加载图表失败')
      router.push('/main/charts')
    }
  } else {
    isEditing.value = false
  }
}

const handleSave = async (chartData) => {
  try {
    if (isEditing.value) {
      await chartAPI.update(route.params.id, chartData)
      ElMessage.success('图表更新成功')
    } else {
      await chartAPI.create(chartData)
      ElMessage.success('图表创建成功')
    }
    
    router.push('/main/charts')
  } catch (error) {
    ElMessage.error(isEditing.value ? '图表更新失败' : '图表创建失败')
  }
}

const handleCancel = () => {
  router.push('/main/charts')
}

// 生命周期
onMounted(() => {
  loadChart()
})
</script>

<style scoped>
.chart-editor-page {
  padding: 20px;
  min-height: 100vh;
  background: #f5f7fa;
}

.editor-container {
  background: white;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  overflow: hidden;
}
</style>