<template>
  <div class="query-builder-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>{{ isEdit ? '编辑查询' : '新建查询' }}</span>
        </div>
      </template>
      
      <QueryBuilder :is-edit="isEdit" :query-id="queryId" />
    </el-card>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import QueryBuilder from '../components/QueryBuilder.vue'

const route = useRoute()
const queryId = ref('')

const isEdit = computed(() => {
  return route.name === 'EditQuery'
})

onMounted(() => {
  if (isEdit.value) {
    queryId.value = route.params.id
  }
})
</script>

<style scoped>
.query-builder-page {
  padding: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>