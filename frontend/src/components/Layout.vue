<template>
  <el-container class="layout-container">
    <!-- 顶部导航栏 -->
    <el-header height="60px" class="layout-header">
      <div class="header-left">
        <el-icon class="logo-icon"><PieChart /></el-icon>
        <span class="logo-text">OpenBoard</span>
      </div>
      <div class="header-right">
        <el-dropdown>
          <span class="user-info">
            <el-avatar :size="32" icon="el-icon-user" />
            <span class="username">{{ userInfo.username || '用户名' }}</span>
            <el-icon class="el-icon--right"><ArrowDown /></el-icon>
          </span>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item @click="goToProfile">
                <el-icon><User /></el-icon>
                <span>个人中心</span>
              </el-dropdown-item>
              <el-dropdown-item divided @click="logout">
                <el-icon><SwitchButton /></el-icon>
                <span>退出登录</span>
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </el-header>
    
    <el-container>
      <!-- 左侧导航菜单 -->
      <el-aside width="200px" class="layout-aside">
        <el-menu
          :default-active="activeMenuItem"
          class="sidebar-menu"
          router
          background-color="#001529"
          text-color="#fff"
          active-text-color="#409EFF"
        >
          <el-menu-item index="/">
            <el-icon><HomeFilled /></el-icon>
            <span>首页</span>
          </el-menu-item>
          
          <el-sub-menu index="datasource">
            <template #title>
              <el-icon><Document /></el-icon>
              <span>数据源</span>
            </template>
            <el-menu-item index="/datasources">数据源列表</el-menu-item>
            <el-menu-item index="/datasource/new">新建数据源</el-menu-item>
          </el-sub-menu>
          
          <el-sub-menu index="data-queries">
            <template #title>
              <el-icon><DocumentChecked /></el-icon>
              <span>数据查询</span>
            </template>
            <el-menu-item index="/data-queries">查询列表</el-menu-item>
            <el-menu-item index="/data-queries/sql-lab">SQL Lab</el-menu-item>
          </el-sub-menu>
          
          <el-sub-menu index="chart">
            <template #title>
              <el-icon><Histogram /></el-icon>
              <span>图表</span>
            </template>
            <el-menu-item index="/charts">图表列表</el-menu-item>
            <el-menu-item index="/chart/new">创建图表</el-menu-item>
          </el-sub-menu>
          
          <el-sub-menu index="dashboard">
            <template #title>
              <el-icon><Grid /></el-icon>
              <span>仪表板</span>
            </template>
            <el-menu-item index="/dashboards">仪表板列表</el-menu-item>
            <el-menu-item index="/dashboard/edit">创建仪表板</el-menu-item>
          </el-sub-menu>
          
          <el-menu-item index="/users">
            <el-icon><User /></el-icon>
            <span>用户管理</span>
          </el-menu-item>
        </el-menu>
      </el-aside>
      
      <!-- 主内容区域 -->
      <el-main class="layout-main">
        <router-view v-slot="{ Component }">
          <transition name="fade" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </el-main>
    </el-container>
  </el-container>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import {
  PieChart,
  ArrowDown,
  User,
  SwitchButton,
  HomeFilled,
  Document,
  EditPen,
  Histogram,
  Grid,
  DocumentChecked
} from '@element-plus/icons-vue'
import { useUserStore } from '../store/user'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const userInfo = ref({})

// 计算当前激活的菜单项
const activeMenuItem = computed(() => {
  const path = route.path
  // 根据路径返回对应的菜单索引
  if (path.startsWith('/datasource')) return 'datasource'
  if (path.startsWith('/chart')) return 'chart'
  if (path.startsWith('/dashboard')) return 'dashboard'
  return path
})

// 退出登录
const logout = () => {
  localStorage.removeItem('token')
  userStore.logout()
  router.push('/login')
}

// 前往个人中心
const goToProfile = () => {
  router.push('/profile')
}

// 组件挂载时获取用户信息
onMounted(() => {
  // 从store获取用户信息
  const user = userStore.user
  if (user) {
    userInfo.value = user
  } else {
    // 模拟用户信息
    userInfo.value = { username: 'admin' }
  }
})
</script>

<style scoped>
.layout-container {
  height: 100vh;
}

.layout-header {
  background-color: #fff;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 20px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 10px;
}

.logo-icon {
  font-size: 24px;
  color: #409EFF;
}

.logo-text {
  font-size: 20px;
  font-weight: bold;
  color: #303133;
}

.header-right {
  display: flex;
  align-items: center;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  padding: 8px;
  border-radius: 4px;
  transition: background-color 0.3s;
}

.user-info:hover {
  background-color: #f5f7fa;
}

.username {
  color: #606266;
}

.layout-aside {
  background-color: #001529;
  box-shadow: 2px 0 6px rgba(0, 21, 41, 0.3);
}

.sidebar-menu {
  height: 100%;
  border-right: none;
}

.layout-main {
  padding: 20px;
  overflow-y: auto;
}

/* 页面切换动画 */
.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>