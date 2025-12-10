<template>
  <div class="register-container">
    <div class="register-form">
      <h2>注册</h2>
      <el-form ref="form" :model="form" label-width="80px">
        <el-form-item label="用户名">
          <el-input v-model="form.username" placeholder="请输入用户名"></el-input>
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="form.email" type="email" placeholder="请输入邮箱"></el-input>
        </el-form-item>
        <el-form-item label="密码">
          <el-input type="password" v-model="form.password" placeholder="请输入密码"></el-input>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="register" :loading="loading">注册</el-button>
          <el-button @click="$router.push('/login')">已有账户？登录</el-button>
        </el-form-item>
      </el-form>
      <div v-if="error" class="error-message">{{ error }}</div>
    </div>
  </div>
</template>

<script>
import { ref } from 'vue'
import { register } from '@/api/auth'
import { ElMessage } from 'element-plus'

export default {
  name: 'Register',
  setup() {
    const form = ref({
      username: '',
      email: '',
      password: ''
    })
    const loading = ref(false)
    const error = ref('')

    const handleRegister = async () => {
      if (!form.value.username || !form.value.email || !form.value.password) {
        ElMessage.warning('请填写所有必填字段')
        return
      }

      loading.value = true
      error.value = ''

      try {
        const response = await register(form.value)
        if (response.data) {
          ElMessage.success('注册成功，请登录')
          // 跳转到登录页
          window.location.href = '/login'
        }
      } catch (err) {
        error.value = err.response?.data?.error || '注册失败，请重试'
      } finally {
        loading.value = false
      }
    }

    return {
      form,
      loading,
      error,
      register: handleRegister
    }
  }
}
</script>

<style scoped>
.register-container {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 100vh;
  background-color: #f5f7fa;
}

.register-form {
  width: 400px;
  padding: 40px;
  background-color: white;
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
}

.register-form h2 {
  text-align: center;
  margin-bottom: 30px;
  color: #303133;
}

.error-message {
  color: #f56c6c;
  margin-top: 10px;
  text-align: center;
}
</style>