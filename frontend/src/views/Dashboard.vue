<template>
  <div class="dashboard-container">
        <el-card class="welcome-card">
          <template #header>
            <div class="card-header">
              <span>欢迎使用 OpenBoard</span>
            </div>
          </template>
          
          <div class="user-profile">
            <el-descriptions title="用户信息" :column="2" border>
              <el-descriptions-item label="用户ID">{{ user?.id }}</el-descriptions-item>
              <el-descriptions-item label="用户名">{{ user?.username }}</el-descriptions-item>
              <el-descriptions-item label="邮箱">{{ user?.email }}</el-descriptions-item>
              <el-descriptions-item label="注册时间">{{ formatDate(user?.created_at) }}</el-descriptions-item>
            </el-descriptions>
          </div>
          
          <div class="dashboard-actions">
            <el-row :gutter="20">
              <el-col :span="8">
                <el-card class="action-card" shadow="hover" @click="$router.push('/main/datasources')">
                  <div class="action-content">
                    <el-icon size="48" color="#409eff"><DataLine /></el-icon>
                    <h3>数据源管理</h3>
                    <p>管理各种数据库连接</p>
                  </div>
                </el-card>
              </el-col>
              <el-col :span="8">
                <el-card class="action-card" shadow="hover" @click="$router.push('/main/metadata')">
                  <div class="action-content">
                    <el-icon size="48" color="#67c23a"><Document /></el-icon>
                    <h3>元数据管理</h3>
                    <p>扫描和管理数据库元数据</p>
                  </div>
                </el-card>
              </el-col>
              <el-col :span="8">
                <el-card class="action-card" shadow="hover">
                  <div class="action-content">
                    <el-icon size="48" color="#e6a23c"><Monitor /></el-icon>
                    <h3>系统监控</h3>
                    <p>查看系统运行状态</p>
                  </div>
                </el-card>
              </el-col>
              <el-col :span="8">
                <el-card class="action-card" shadow="hover">
                  <div class="action-content">
                    <el-icon size="48" color="#e6a23c"><Setting /></el-icon>
                    <h3>系统设置</h3>
                    <p>配置系统参数</p>
                  </div>
                </el-card>
              </el-col>
            </el-row>
          </div>
          
          <div class="dashboard-stats">
            <el-row :gutter="20">
              <el-col :span="8">
                <el-statistic title="总用户数" :value="100" />
              </el-col>
              <el-col :span="8">
                <el-statistic title="在线用户" :value="25" />
              </el-col>
              <el-col :span="8">
                <el-statistic title="今日活跃" :value="50" />
              </el-col>
            </el-row>
          </div>
        </el-card>
  </div>
</template>

<script>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { DataLine, Monitor, Setting, Document } from '@element-plus/icons-vue'
import { userAPI } from '../services/api'
import { useAuthStore } from '../stores/auth'

export default {
  name: 'Dashboard',
  setup() {
    const router = useRouter()
    const authStore = useAuthStore()
    const user = ref(authStore.user)

    const formatDate = (dateString) => {
      if (!dateString) return ''
      return new Date(dateString).toLocaleString('zh-CN')
    }



    onMounted(async () => {
      try {
        // 获取最新的用户信息
        const userInfo = await userAPI.getProfile()
        authStore.setUser(userInfo)
        user.value = userInfo
      } catch (error) {
        if (error.response?.status === 401) {
          // 认证失败，清除本地存储并跳转到登录页面
          authStore.logout()
          router.push('/login')
        } else {
          ElMessage.error('获取用户信息失败')
        }
      }
    })

    return {
      user,
      formatDate,
      DataLine,
      Monitor,
      Setting,
      Document
    }
  }
}
</script>

<style scoped>
.dashboard-container {
  height: 100vh;
}

.header {
  background-color: #409eff;
  color: white;
  display: flex;
  align-items: center;
}

.header-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
}

.header-content h2 {
  margin: 0;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 15px;
}

.main-content {
  padding: 20px;
  background-color: #f5f7fa;
}

.welcome-card {
  max-width: 1200px;
  margin: 0 auto;
}

.card-header {
  font-size: 18px;
  font-weight: bold;
}

.user-profile {
  margin-bottom: 30px;
}

.dashboard-actions {
  margin: 30px 0;
}

.action-card {
  cursor: pointer;
  transition: all 0.3s ease;
}

.action-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 10px 20px rgba(0, 0, 0, 0.1) !important;
}

.action-content {
  text-align: center;
  padding: 20px 0;
}

.action-content h3 {
  margin: 15px 0 10px;
  color: #303133;
}

.action-content p {
  color: #909399;
  font-size: 14px;
  margin: 0;
}

.dashboard-stats {
  margin-top: 30px;
}

:deep(.el-statistic__content) {
  font-size: 24px;
  font-weight: bold;
}
</style>