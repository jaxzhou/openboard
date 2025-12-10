<template>
  <div class="query-builder-container">
    <!-- 查询类型切换 -->
    <div class="query-type-switch">
      <el-radio-group v-model="queryType" size="large" :disabled="!props.editable">
        <el-radio-button label="select">普通查询</el-radio-button>
        <el-radio-button label="aggregate">聚合查询</el-radio-button>
      </el-radio-group>
    </div>

    <!-- 表选择 -->
    <div class="builder-section">
      <h3>表选择</h3>
      <el-select v-model="selectedTableName" placeholder="请选择表" @change="onTableChange" :disabled="!props.editable">
        <el-option
          v-for="table in tables"
          :key="table.name"
          :label="table.name"
          :value="table.name"
        />
      </el-select>
    </div>

    <!-- 字段选择 -->
    <div class="builder-section">
      <h3>字段选择</h3>
      <el-select
        v-model="selectedFields"
        multiple
        filterable
        placeholder="选择字段"
        style="width: 100%"
        :disabled="!props.editable"
      >
        <el-option
          v-for="field in fields"
          :key="field.name"
          :label="field.name"
          :value="field.name"
        />
      </el-select>
    </div>

    <!-- 过滤条件 -->
    <div class="builder-section">
      <h3>过滤条件</h3>
      <el-button v-if="props.editable" type="primary" size="small" @click="addFilter">
        <el-icon><Plus /></el-icon> 添加条件
      </el-button>
      <div v-for="(filter, index) in filters" :key="index" class="filter-item">
        <el-select v-model="filter.field" placeholder="选择字段" style="width: 200px" :disabled="!props.editable">
          <el-option
            v-for="field in fields"
            :key="field.name"
            :label="field.name"
            :value="field.name"
          />
        </el-select>
        <el-select v-model="filter.operator" style="width: 100px" :disabled="!props.editable">
          <el-option label="=" value="=" />
          <el-option label="!=" value="!=" />
          <el-option label=">" value=">" />
          <el-option label=">=" value=">=" />
          <el-option label="<" value="<" />
          <el-option label="<=" value="<=" />
          <el-option label="LIKE" value="LIKE" />
          <el-option label="IN" value="IN" />
        </el-select>
        <el-input v-model="filter.value" placeholder="值" style="width: 200px" :disabled="!props.editable" />
        <el-button v-if="props.editable" type="danger" size="small" @click="removeFilter(index)">
          <el-icon><Delete /></el-icon>
        </el-button>
      </div>
    </div>

    <!-- 排序 -->
    <div class="builder-section">
      <h3>排序</h3>
      <el-button v-if="props.editable" type="primary" size="small" @click="addSort">
        <el-icon><Plus /></el-icon> 添加排序
      </el-button>
      <div v-for="(sort, index) in sorts" :key="index" class="sort-item">
        <el-select v-model="sort.field" placeholder="选择字段" style="width: 200px" :disabled="!props.editable">
          <el-option
            v-for="field in fields"
            :key="field.name"
            :label="field.name"
            :value="field.name"
          />
        </el-select>
        <el-select v-model="sort.direction" style="width: 100px" :disabled="!props.editable">
          <el-option label="升序" value="ASC" />
          <el-option label="降序" value="DESC" />
        </el-select>
        <el-button v-if="props.editable" type="danger" size="small" @click="removeSort(index)">
          <el-icon><Delete /></el-icon>
        </el-button>
      </div>
    </div>

    <!-- 聚合查询配置 -->
    <div v-if="queryType === 'aggregate'" class="builder-section">
      <h3>聚合配置</h3>
      <el-button v-if="props.editable" type="primary" size="small" @click="addAggregate">
        <el-icon><Plus /></el-icon> 添加聚合
      </el-button>
      <div v-for="(agg, index) in aggregates" :key="index" class="aggregate-item">
        <el-select v-model="agg.function" style="width: 120px" :disabled="!props.editable">
          <el-option label="COUNT" value="COUNT" />
          <el-option label="SUM" value="SUM" />
          <el-option label="AVG" value="AVG" />
          <el-option label="MAX" value="MAX" />
          <el-option label="MIN" value="MIN" />
        </el-select>
        <el-select v-model="agg.field" placeholder="选择字段" style="width: 200px" :disabled="!props.editable">
          <el-option
            v-for="field in fields"
            :key="field.name"
            :label="field.name"
            :value="field.name"
          />
        </el-select>
        <el-input v-model="agg.alias" placeholder="别名" style="width: 150px" :disabled="!props.editable" />
        <el-button v-if="props.editable" type="danger" size="small" @click="removeAggregate(index)">
          <el-icon><Delete /></el-icon>
        </el-button>
      </div>

      <!-- 分组 -->
      <div class="group-section">
        <h4>分组</h4>
        <el-select
          v-model="groupByFields"
          multiple
          filterable
          placeholder="选择分组字段"
          style="width: 100%"
        >
          <el-option
            v-for="field in fields"
            :key="field.name"
            :label="field.name"
            :value="field.name"
          />
        </el-select>
      </div>
    </div>

    <!-- 结果限制 -->
    <div class="builder-section">
      <h3>结果限制</h3>
      <el-input-number v-model="limit" :min="1" :max="1000" style="width: 150px" />
    </div>


  </div>
</template>

<script setup>
import { ref, reactive, watch, computed } from 'vue';
import { Plus, Delete, Document, Refresh } from '@element-plus/icons-vue';
import datasourceService from '@/api/datasource';
import { ElMessage } from 'element-plus';

// Props
const props = defineProps({
  datasourceId: {
    type: Number,
    required: true
  },
  editable: {
    type: Boolean,
    default: true
  }
});

// Emits
const emit = defineEmits(['sql-generated', 'test-query']);

// 响应式数据
const queryType = ref('select'); // 'select' | 'aggregate'
const tables = ref([]);
const selectedTableName = ref('');
const fields = ref([]);
const selectedFields = ref([]);
const filters = ref([]);
const sorts = ref([]);
const aggregates = ref([]);
const groupByFields = ref([]);
const limit = ref(100);

// 计算属性
const selectedTable = computed(() => tables.value.find(table => table.name === selectedTableName.value) || null);

// 加载数据源的表
const loadTables = async () => {
  if (!props.datasourceId) return;
  try {
    const response = await datasourceService.getTables(props.datasourceId);
    if (response.success) {
      tables.value = response.data;
    }
  } catch (error) {
    ElMessage.error('加载表失败');
    console.error('加载表失败:', error);
  }
};

// 监听数据源变化
watch(() => props.datasourceId, (newId) => {
  if (newId) {
    // 重置所有相关数据
    selectedTableName.value = '';
    fields.value = [];
    selectedFields.value = [];
    filters.value = [];
    sorts.value = [];
    aggregates.value = [];
    groupByFields.value = [];
    // 加载新数据源的表
    loadTables();
  }
}, { immediate: true });

// 加载表的字段
const loadFields = async (tableName) => {
  if (!props.datasourceId || !tableName) return;
  try {
    const response = await datasourceService.getTableMetadata(props.datasourceId, tableName);
    if (response.success) {
      fields.value = response.data.columns;
    }
  } catch (error) {
    ElMessage.error('加载字段失败');
    console.error('加载字段失败:', error);
  }
};

// 表选择变化
const onTableChange = () => {
  if (selectedTableName.value) {
    loadFields(selectedTableName.value);
    // 重置所有选择
    selectedFields.value = [];
    filters.value = [];
    sorts.value = [];
    aggregates.value = [];
    groupByFields.value = [];
  }
};

// 添加过滤条件
const addFilter = () => {
  filters.value.push({
    field: null,
    operator: '=',
    value: ''
  });
};

// 移除过滤条件
const removeFilter = (index) => {
  filters.value.splice(index, 1);
};

// 添加排序
const addSort = () => {
  sorts.value.push({
    field: null,
    direction: 'ASC'
  });
};

// 移除排序
const removeSort = (index) => {
  sorts.value.splice(index, 1);
};

// 添加聚合
const addAggregate = () => {
  aggregates.value.push({
    function: 'COUNT',
    field: null,
    alias: ''
  });
};

// 移除聚合
const removeAggregate = (index) => {
  aggregates.value.splice(index, 1);
};

// 生成SQL
const generateSQL = () => {
  if (!selectedTable) {
    ElMessage.warning('请选择表');
    return;
  }

  let sql = '';

  if (queryType.value === 'select') {
    // 生成普通查询SQL
    sql = generateSelectSQL();
  } else {
    // 生成聚合查询SQL
    sql = generateAggregateSQL();
  }

  // 生成WHERE子句
  const whereClause = generateWhereClause();
  if (whereClause) {
    sql += ` WHERE ${whereClause}`;
  }

  // 生成GROUP BY子句（仅聚合查询）
  if (queryType.value === 'aggregate' && groupByFields.value.length > 0) {
    const groupBy = groupByFields.value.map(field => field.name).join(', ');
    sql += ` GROUP BY ${groupBy}`;
  }

  // 生成ORDER BY子句
  const orderByClause = generateOrderByClause();
  if (orderByClause) {
    sql += ` ORDER BY ${orderByClause}`;
  }

  // 生成LIMIT子句
  sql += ` LIMIT ${limit.value}`;

  return sql;
};

// 测试查询
const testQuery = () => {
  if (!selectedTable) {
    ElMessage.warning('请选择表');
    return;
  }

  const sql = generateSQL();
  if (!sql) {
    ElMessage.warning('生成SQL失败');
    return;
  }

  // 发送测试查询事件
  emit('test-query', {
    sql,
    queryParams: getQueryParams()
  });
  ElMessage.success('开始测试查询');
};

// 生成普通查询SELECT子句
const generateSelectSQL = () => {
  let selectFields = '*';
  if (selectedFields.value.length > 0) {
    selectFields = selectedFields.value.join(', ');
  }
  return `SELECT ${selectFields} FROM ${selectedTable.value.name}`;
};

// 生成聚合查询SELECT子句
const generateAggregateSQL = () => {
  if (aggregates.value.length === 0) {
    ElMessage.warning('请添加聚合函数');
    return '';
  }

  const aggregateFields = aggregates.value.map(agg => {
    if (!agg.field) {
      ElMessage.warning('请为所有聚合函数选择字段');
      return '';
    }
    const fieldName = agg.field;
    let aggExpr = `${agg.function}(${fieldName})`;
    if (agg.alias) {
      aggExpr += ` AS ${agg.alias}`;
    }
    return aggExpr;
  }).filter(expr => expr !== '');

  if (aggregateFields.length === 0) return '';

  // 添加分组字段到SELECT子句
  if (groupByFields.value.length > 0) {
    const groupFields = groupByFields.value.join(', ');
    return `SELECT ${groupFields}, ${aggregateFields.join(', ')} FROM ${selectedTable.value.name}`;
  }

  return `SELECT ${aggregateFields.join(', ')} FROM ${selectedTable.value.name}`;
};

// 生成WHERE子句
const generateWhereClause = () => {
  if (filters.value.length === 0) return '';

  const filterConditions = filters.value.map(filter => {
    if (!filter.field) return '';
    const fieldName = filter.field;
    const operator = filter.operator;
    const value = filter.value;

    if (!value && value !== 0) return '';

    // 查找字段类型
    const field = fields.value.find(f => f.name === fieldName);
    const isNumber = field && (field.type.includes('int') || field.type.includes('float') || field.type.includes('double') || field.type.includes('decimal'));

    switch (operator) {
      case 'LIKE':
        return `${fieldName} LIKE '%${value}%'`;
      case 'IN':
        const inValues = value.split(',').map(v => {
          const trimmed = v.trim();
          return isNumber && !isNaN(trimmed) ? trimmed : `'${trimmed}'`;
        }).join(', ');
        return `${fieldName} IN (${inValues})`;
      default:
        // 检查是否是数字类型
        if (isNumber || !isNaN(value)) {
          return `${fieldName} ${operator} ${value}`;
        } else {
          return `${fieldName} ${operator} '${value}'`;
        }
    }
  }).filter(condition => condition !== '');

  return filterConditions.join(' AND ');
};

// 生成ORDER BY子句
const generateOrderByClause = () => {
  if (sorts.value.length === 0) return '';

  const sortConditions = sorts.value.map(sort => {
    if (!sort.field) return '';
    return `${sort.field} ${sort.direction}`;
  }).filter(condition => condition !== '');

  return sortConditions.join(', ');
};



// 获取查询参数
const getQueryParams = () => {
  return {
    query_type: queryType.value,
    table: selectedTableName.value,
    selected_fields: selectedFields.value,
    filters: filters.value,
    sorts: sorts.value,
    aggregates: aggregates.value,
    group_by_fields: groupByFields.value,
    limit: limit.value
  };
};

// 初始化
if (props.datasourceId) {
  loadTables();
}

// 加载查询参数
const loadQueryParams = (params) => {
  if (!params) return;
  
  queryType.value = params.query_type || 'select';
  
  // 设置表选择
  if (params.table) {
    // 尝试设置表名，不管表是否已经加载
    selectedTableName.value = params.table;
    
    // 检查是否已经加载了表列表
    if (tables.value.length > 0) {
      // 检查表是否存在于已加载的表列表中
      if (tables.value.some(table => table.name === params.table)) {
        // 加载表的字段
        loadFields(selectedTableName.value).then(() => {
          // 加载其他参数
          selectedFields.value = params.selected_fields || [];
          filters.value = Array.isArray(params.filters) ? params.filters : [];
          sorts.value = Array.isArray(params.sorts) ? params.sorts : [];
          aggregates.value = Array.isArray(params.aggregates) ? params.aggregates : [];
          groupByFields.value = params.group_by_fields || [];
          limit.value = params.limit || 100;
        });
      } else {
        // 表不存在，可能是表列表还没加载完，延迟重试
        setTimeout(() => {
          if (tables.value.length > 0) {
            loadQueryParams(params);
          }
        }, 1000);
      }
    } else {
      // 表列表为空，等待表加载完成后重试
      setTimeout(() => {
        if (tables.value.length > 0) {
          loadQueryParams(params);
        }
      }, 1000);
    }
  } else {
    // 未提供表时，仍设置其他参数
    selectedFields.value = params.selected_fields || [];
    filters.value = Array.isArray(params.filters) ? params.filters : [];
    sorts.value = Array.isArray(params.sorts) ? params.sorts : [];
    aggregates.value = Array.isArray(params.aggregates) ? params.aggregates : [];
    groupByFields.value = params.group_by_fields || [];
    limit.value = params.limit || 100;
  }
};

// 暴露方法
defineExpose({
  getQueryParams,
  loadQueryParams
});
</script>

<style scoped>
.query-builder-container {
  padding: 20px;
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  height: 100%;
  overflow-y: auto;
}

.query-type-switch {
  margin-bottom: 20px;
}

.builder-section {
  margin-bottom: 25px;
  padding: 15px;
  background: #fafafa;
  border-radius: 6px;
}

.builder-section h3 {
  margin: 0 0 15px 0;
  font-size: 16px;
  color: #303133;
  font-weight: 600;
}

.filter-item, .sort-item, .aggregate-item {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 10px;
  padding: 10px;
  background: #fff;
  border-radius: 4px;
  border: 1px solid #ebeef5;
}

.filter-item:last-child, .sort-item:last-child, .aggregate-item:last-child {
  margin-bottom: 0;
}

.group-section {
  margin-top: 20px;
  padding: 15px;
  background: #f0f9eb;
  border-radius: 6px;
}

.group-section h4 {
  margin: 0 0 10px 0;
  font-size: 14px;
  color: #67c23a;
}

.generate-sql-section {
  margin-top: 30px;
  display: flex;
  justify-content: center;
}
</style>