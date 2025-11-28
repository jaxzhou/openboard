<template>
  <div class="edit-datasource-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>编辑数据源</span>
        </div>
      </template>
      
      <DataSourceForm 
        :is-edit="true"
        :data-source-id="$route.params.id"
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
  name: 'EditDataSource',
  components: {
    DataSourceForm
  },
  setup() {
    const router = useRouter()

    const handleSuccess = () => {
      ElMessage.success('数据源更新成功')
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
.edit-datasource-page {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>