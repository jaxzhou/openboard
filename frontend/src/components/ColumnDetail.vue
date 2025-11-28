<template>
  <div class="column-detail">
    <el-descriptions :column="2" border size="small">
      <el-descriptions-item label="字段名">
        <strong>{{ column.name }}</strong>
      </el-descriptions-item>
      <el-descriptions-item label="数据类型">
        <el-tag type="info" size="small">{{ getFullDataType() }}</el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="是否可为空">
        <el-tag :type="column.is_nullable ? 'warning' : 'success'" size="small">
          {{ column.is_nullable ? '是' : '否' }}
        </el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="主键">
        <el-tag v-if="column.is_primary_key" type="danger" size="small">是</el-tag>
        <span v-else class="text-muted">否</span>
      </el-descriptions-item>
      <el-descriptions-item label="唯一约束">
        <el-tag v-if="column.is_unique" type="warning" size="small">是</el-tag>
        <span v-else class="text-muted">否</span>
      </el-descriptions-item>
      <el-descriptions-item label="自增">
        <el-tag v-if="column.is_auto_increment" type="primary" size="small">是</el-tag>
        <span v-else class="text-muted">否</span>
      </el-descriptions-item>
      <el-descriptions-item label="默认值" :span="2">
        <code v-if="column.default_value" class="default-value">{{ column.default_value }}</code>
        <span v-else class="text-muted">无</span>
      </el-descriptions-item>
      <el-descriptions-item label="字段注释" :span="2">
        <span v-if="column.column_comment">{{ column.column_comment }}</span>
        <span v-else class="text-muted">无</span>
      </el-descriptions-item>
    </el-descriptions>

    <!-- 详细类型信息 -->
    <el-collapse v-if="hasDetailedTypeInfo" class="type-details">
      <el-collapse-item title="详细类型信息" name="typeDetails">
        <el-descriptions :column="1" border size="small">
          <el-descriptions-item label="基础类型">
            <code>{{ column.data_type }}</code>
          </el-descriptions-item>
          <el-descriptions-item v-if="column.data_length" label="数据长度">
            <el-tag type="info" size="small">{{ column.data_length }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item v-if="column.data_precision" label="数值精度">
            <el-tag type="info" size="small">{{ column.data_precision }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item v-if="column.data_scale" label="小数位数">
            <el-tag type="info" size="small">{{ column.data_scale }}</el-tag>
          </el-descriptions-item>
        </el-descriptions>
      </el-collapse-item>
    </el-collapse>
  </div>
</template>

<script>
export default {
  name: 'ColumnDetail',
  props: {
    column: {
      type: Object,
      required: true
    }
  },
  computed: {
    hasDetailedTypeInfo() {
      return this.column.data_length || this.column.data_precision || this.column.data_scale;
    }
  },
  methods: {
    getFullDataType() {
      let dataType = this.column.data_type;
      
      if (this.column.data_length) {
        dataType += `(${this.column.data_length})`;
      } else if (this.column.data_precision) {
        if (this.column.data_scale && this.column.data_scale > 0) {
          dataType += `(${this.column.data_precision},${this.column.data_scale})`;
        } else {
          dataType += `(${this.column.data_precision})`;
        }
      }
      
      return dataType;
    }
  }
}
</script>

<style scoped>
.column-detail {
  padding: 16px;
}

.default-value {
  background-color: #f5f5f5;
  padding: 2px 6px;
  border-radius: 3px;
  font-family: 'Courier New', monospace;
  font-size: 12px;
}

.text-muted {
  color: #909399;
}

.type-details {
  margin-top: 16px;
}

.type-details :deep(.el-collapse-item__header) {
  font-size: 14px;
  font-weight: 600;
}

.type-details :deep(.el-descriptions) {
  margin-top: 8px;
}
</style>