<template>
  <div class="create-datasource-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>新建数据源</span>
        </div>
      </template>
      
      <DataSourceForm 
        @success="handleSuccess"
        @cancel="handleCancel"
      />
    </el-card>
  </div>
</template>

<script>
import { ElMessage } from 'element-plus'
import { useRouter } from 'vue-router'
import DataSourceForm from '../components/DataSourceForm.vue'

export default {
  name: 'CreateDataSource',
  components: {
    DataSourceForm
  },
  setup() {
    const router = useRouter()

    const handleSuccess = () => {
      ElMessage.success('数据源创建成功')
      router.push('/main/datasources')
    }

    const handleCancel = () => {
      router.push('/main/datasources')
    }

    return {
      handleSuccess,
      handleCancel
    }
  }
}
</script>

<style scoped>
.create-datasource-page {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>