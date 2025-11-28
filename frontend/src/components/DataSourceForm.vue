<template>
  <div class="datasource-form">
    <el-form 
      ref="formRef" 
      :model="form" 
      :rules="rules" 
      label-width="100px"
      @submit.prevent="handleSubmit"
    >
      <el-form-item label="数据源名称" prop="name">
        <el-input v-model="form.name" placeholder="请输入数据源名称" />
      </el-form-item>

      <el-form-item label="数据库类型" prop="type">
        <el-select v-model="form.type" placeholder="请选择数据库类型" @change="handleTypeChange">
          <el-option
            v-for="type in supportedTypes"
            :key="type.type"
            :label="type.name"
            :value="type.type"
          >
            <span style="float: left">{{ type.name }}</span>
            <span style="float: right; color: #8492a6; font-size: 13px">
              {{ type.description }}
            </span>
          </el-option>
        </el-select>
      </el-form-item>

      <el-form-item label="主机地址" prop="host">
        <el-input v-model="form.host" placeholder="请输入主机地址" />
      </el-form-item>

      <el-form-item label="端口" prop="port">
        <el-input-number 
          v-model="form.port" 
          :min="1" 
          :max="65535" 
          placeholder="请输入端口"
        />
      </el-form-item>

      <el-form-item label="用户名" prop="username">
        <el-input v-model="form.username" placeholder="请输入用户名" />
      </el-form-item>

      <el-form-item label="密码" prop="password">
        <el-input 
          v-model="form.password" 
          type="password" 
          :placeholder="isEdit ? '留空则不修改密码' : '请输入密码'" 
          show-password
        />
      </el-form-item>

      <el-form-item label="数据库名" prop="dbName">
        <el-input v-model="form.dbName" placeholder="请输入数据库名" />
      </el-form-item>

      <el-form-item label="描述" prop="description">
        <el-input 
          v-model="form.description" 
          type="textarea" 
          :rows="3" 
          placeholder="请输入数据源描述（可选）"
        />
      </el-form-item>

      <el-form-item>
        <el-button type="primary" :loading="loading" @click="handleSubmit">
          保存
        </el-button>
        <el-button :loading="testing" @click="handleTestConnection">
          测试连接
        </el-button>
        <el-button @click="handleCancel">取消</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script>
import { ref, onMounted, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { datasourceAPI } from '../services/api'

export default {
  name: 'DataSourceForm',
  props: {
    isEdit: {
      type: Boolean,
      default: false
    },
    dataSourceId: {
      type: String,
      default: ''
    }
  },
  emits: ['success', 'cancel'],
  setup(props, { emit }) {
    const formRef = ref(null)
    const loading = ref(false)
    const testing = ref(false)
    const supportedTypes = ref([])

    const form = ref({
      name: '',
      type: '',
      host: '',
      port: 3306,
      username: '',
      password: '',
      dbName: '',
      description: ''
    })

    const rules = {
      name: [
        { required: true, message: '请输入数据源名称', trigger: 'blur' },
        { min: 2, max: 50, message: '名称长度在 2 到 50 个字符', trigger: 'blur' }
      ],
      type: [
        { required: true, message: '请选择数据库类型', trigger: 'change' }
      ],
      host: [
        { required: true, message: '请输入主机地址', trigger: 'blur' }
      ],
      port: [
        { required: true, message: '请输入端口', trigger: 'blur' },
        { type: 'number', min: 1, max: 65535, message: '端口必须在 1-65535 之间', trigger: 'blur' }
      ],
      username: [
        { required: true, message: '请输入用户名', trigger: 'blur' }
      ],
      password: [
        { required: !props.isEdit, message: '请输入密码', trigger: 'blur' }
      ],
      dbName: [
        { required: true, message: '请输入数据库名', trigger: 'blur' }
      ]
    }

    const loadSupportedTypes = async () => {
      try {
        const response = await datasourceAPI.getSupportedTypes()
        supportedTypes.value = response.types
      } catch (error) {
        ElMessage.error('获取数据库类型失败')
      }
    }

    const handleTypeChange = (type) => {
      // 根据选择的数据库类型设置默认端口
      const selectedType = supportedTypes.value.find(t => t.type === type)
      if (selectedType && selectedType.default_port) {
        form.value.port = selectedType.default_port
      }
    }

    const handleTestConnection = async () => {
      if (!formRef.value) return

      try {
        testing.value = true
        
        if (props.isEdit) {
          // 编辑模式：传递所有表单字段，后端会智能判断哪些字段需要覆盖
          const connectionData = {
            type: form.value.type,
            host: form.value.host,
            port: form.value.port,
            username: form.value.username,
            dbName: form.value.dbName
          }
          
          // 只有密码不为空时才传递密码
          if (form.value.password) {
            connectionData.password = form.value.password
          }
          
          const response = await datasourceAPI.testConnection({ dataSourceId: props.dataSourceId, ...connectionData })
          if (response.success) {
            ElMessage.success('连接测试成功')
          } else {
            ElMessage.error(`连接测试失败: ${response.message}`)
          }
        } else {
          // 新建模式：使用表单中的完整信息测试连接
          const valid = await formRef.value.validate()
          if (!valid) return

          const response = await datasourceAPI.testConnection({
            type: form.value.type,
            host: form.value.host,
            port: form.value.port,
            username: form.value.username,
            password: form.value.password,
            dbName: form.value.dbName
          })
          
          if (response.success) {
            ElMessage.success('连接测试成功')
          } else {
            ElMessage.error(`连接测试失败: ${response.message}`)
          }
        }
      } catch (error) {
        ElMessage.error('连接测试失败')
      } finally {
        testing.value = false
      }
    }

    const handleSubmit = async () => {
      if (!formRef.value) return

      try {
        const valid = await formRef.value.validate()
        if (!valid) return

        loading.value = true
        
        if (props.isEdit) {
          // 编辑模式
          await datasourceAPI.update(props.dataSourceId, {
            name: form.value.name,
            type: form.value.type,
            host: form.value.host,
            port: form.value.port,
            username: form.value.username,
            password: form.value.password,
            dbName: form.value.dbName,
            description: form.value.description
          })
        } else {
          // 新建模式
          await datasourceAPI.create({
            name: form.value.name,
            type: form.value.type,
            host: form.value.host,
            port: form.value.port,
            username: form.value.username,
            password: form.value.password,
            dbName: form.value.dbName,
            description: form.value.description
          })
        }
        
        emit('success')
        resetForm()
      } catch (error) {
        ElMessage.error(error.error || '保存失败')
      } finally {
        loading.value = false
      }
    }

    const handleCancel = () => {
      resetForm()
      emit('cancel')
    }

    const loadDataSourceDetail = async () => {
      if (!props.isEdit || !props.dataSourceId) return
      
      try {
        const response = await datasourceAPI.getDetail(props.dataSourceId)
        // 填充表单
        form.value = {
          name: response.name,
          type: response.type,
          host: response.host,
          port: response.port,
          username: response.username,
          password: response.password,
          dbName: response.db_name,
          description: response.description || ''
        }
      } catch (error) {
        ElMessage.error('获取数据源详情失败')
      }
    }

    const resetForm = () => {
      if (formRef.value) {
        formRef.value.resetFields()
      }
    }

    onMounted(() => {
      loadSupportedTypes()
      if (props.isEdit) {
        loadDataSourceDetail()
      }
    })

    // 监听props变化，用于编辑模式下重新加载数据
    watch(() => props.dataSourceId, (newId) => {
      if (props.isEdit && newId) {
        loadDataSourceDetail()
      }
    })

    return {
      formRef,
      form,
      rules,
      loading,
      testing,
      supportedTypes,
      handleTypeChange,
      handleTestConnection,
      handleSubmit,
      handleCancel
    }
  }
}
</script>

<style scoped>
.datasource-form {
  padding: 10px 0;
}

:deep(.el-form-item) {
  margin-bottom: 22px;
}

:deep(.el-input-number) {
  width: 100%;
}
</style>