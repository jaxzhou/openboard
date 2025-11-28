<template>
  <div class="main-layout">
    <!-- 页面头部 -->
    <el-header class="header">
      <div class="header-content">
        <div class="logo">
          <h2>OpenBoard</h2>
        </div>
        <div class="user-info">
          <el-dropdown @command="handleUserCommand">
            <span class="user-dropdown">
              <el-icon><User /></el-icon>
              {{ user?.username }}
              <el-icon class="el-icon--right"><arrow-down /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="profile">个人资料</el-dropdown-item>
                <el-dropdown-item command="logout" divided>退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </div>
    </el-header>

    <!-- 主体布局 -->
    <el-container class="main-container">
      <!-- 侧边栏菜单 -->
      <el-aside class="sidebar" :width="isCollapsed ? '64px' : '200px'">
        <div class="sidebar-header">
          <el-button 
            type="text" 
            class="collapse-btn" 
            @click="toggleCollapse"
            :icon="isCollapsed ? 'Expand' : 'Fold'"
          />
        </div>
        <el-menu
          :default-active="activeMenu"
          class="sidebar-menu"
          :collapse="isCollapsed"
          :collapse-transition="false"
          router
        >
          <el-menu-item index="/main/dashboard">
            <el-icon><DataLine /></el-icon>
            <template #title>仪表盘</template>
          </el-menu-item>
          <el-sub-menu index="data-management">
            <template #title>
              <el-icon><FolderOpened /></el-icon>
              <span>数据管理</span>
            </template>
            <el-menu-item index="/main/datasources">
              <el-icon><Monitor /></el-icon>
              <template #title>数据源管理</template>
            </el-menu-item>
            <el-menu-item index="/main/metadata">
              <el-icon><Document /></el-icon>
              <template #title>元数据管理</template>
            </el-menu-item>
            <el-menu-item index="/main/queries">
              <el-icon><Search /></el-icon>
              <template #title>查询管理</template>
            </el-menu-item>
            <el-menu-item index="/main/dashboards">
              <el-icon><DataBoard /></el-icon>
              <template #title>数据表盘</template>
            </el-menu-item>
            <el-menu-item index="/main/charts">
              <el-icon><TrendCharts /></el-icon>
              <template #title>图表管理</template>
            </el-menu-item>
          </el-sub-menu>
        </el-menu>
      </el-aside>

      <!-- 主内容区域 -->
      <el-main class="main-content">
        <!-- 面包屑导航和页面操作 -->
        <div class="breadcrumb-container">
          <div class="breadcrumb-header">
            <div class="breadcrumb-left">
              <el-breadcrumb separator="/">
                <!-- 显示所有面包屑项目，最后一项不可点击 -->
                <el-breadcrumb-item 
                  v-for="(item, index) in breadcrumbItems" 
                  :key="item.path" 
                  :to="index < breadcrumbItems.length - 1 ? item.path : null"
                >
                  {{ item.meta?.title || item.name }}
                </el-breadcrumb-item>
              </el-breadcrumb>
            </div>
            <div class="breadcrumb-actions">
              <slot name="header-actions">
                <!-- 默认操作按钮，根据当前路由显示不同的按钮 -->
                <template v-if="route.path === '/main/datasources'">
                  <el-button type="primary" @click="$router.push('/main/datasources/create')">
                    <el-icon><Plus /></el-icon>
                    添加数据源
                  </el-button>
                  <el-button type="text" @click="handleDatasourceRefresh">
                    <el-icon><Refresh /></el-icon>
                    刷新
                  </el-button>
                </template>
                <template v-else-if="route.path === '/main/metadata'">
                  <el-button type="text" @click="handleRefresh">
                    <el-icon><Refresh /></el-icon>
                    刷新
                  </el-button>
                </template>
                <template v-else-if="route.path === '/main/queries'">
                  <el-button type="primary" @click="$router.push('/main/queries/create')">
                    <el-icon><Plus /></el-icon>
                    新建查询
                  </el-button>
                  <el-button type="text" @click="handleQueryRefresh">
                    <el-icon><Refresh /></el-icon>
                    刷新
                  </el-button>
                </template>
                <template v-else-if="route.path.includes('/queries/create') || route.path.includes('/queries/edit/')">
                  <el-button type="text" @click="handleQueryValidate">
                    <el-icon><Document /></el-icon>
                    验证查询
                  </el-button>
                  <el-button type="text" @click="handleQueryExecute">
                    <el-icon><VideoPlay /></el-icon>
                    执行查询
                  </el-button>
                  <el-button type="primary" @click="handleQuerySave">
                    <el-icon><Document /></el-icon>
                    保存查询
                  </el-button>
                </template>
              </slot>
            </div>
          </div>
        </div>

        <!-- 页面内容 -->
        <div class="page-content">
          <router-view />
        </div>
      </el-main>
    </el-container>
  </div>
</template>

<script>
import { ref, computed, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  User,
  ArrowDown,
  DataLine,
  Monitor,
  Document,
  Search,
  Expand,
  Fold,
  Plus,
  Refresh,
  VideoPlay,
  TrendCharts,
  FolderOpened,
  DataBoard
} from '@element-plus/icons-vue'

export default {
  name: 'MainLayout',
  components: {
    User,
    ArrowDown,
    DataLine,
    Monitor,
    Document,
    Search,
    Expand,
    Fold,
    Plus,
    Refresh,
    VideoPlay,
    FolderOpened,
    DataBoard
  },
  setup() {
    const router = useRouter()
    const route = useRoute()
    const authStore = useAuthStore()
    
    const user = ref(authStore.user)
    const isCollapsed = ref(false)

    // 当前激活的菜单
    const activeMenu = computed(() => {
      const currentPath = route.path
      
      // 如果是数据管理相关的子页面，返回对应的菜单路径
      if (currentPath.includes('/main/datasources')) {
        return '/main/datasources'
      } else if (currentPath.includes('/main/metadata')) {
        return '/main/metadata'
      } else if (currentPath.includes('/main/queries')) {
        return '/main/queries'
      } else if (currentPath.includes('/main/dashboards')) {
        return '/main/dashboards'
      } else if (currentPath.includes('/main/charts')) {
        return '/main/charts'
      }
      
      return currentPath
    })

    // 面包屑导航项
    const breadcrumbItems = computed(() => {
      const items = []
      
      // 添加首页
      items.push({
        name: '首页',
        path: '/main/dashboard',
        meta: { title: '首页' }
      })
      
      const currentPath = route.path
      
      // 根据当前路径添加面包屑项
      if (currentPath.includes('/main/datasources')) {
        items.push({
          name: '数据源管理',
          path: '/main/datasources',
          meta: { title: '数据源管理' }
        })
        
        if (currentPath.includes('/datasources/detail/')) {
          items.push({
            name: '数据源详情',
            path: currentPath,
            meta: { title: '数据源详情' }
          })
        } else if (currentPath.includes('/datasources/create')) {
          items.push({
            name: '新建数据源',
            path: currentPath,
            meta: { title: '新建数据源' }
          })
        } else if (currentPath.includes('/datasources/edit/')) {
          items.push({
            name: '编辑数据源',
            path: currentPath,
            meta: { title: '编辑数据源' }
          })
        }
      } else if (currentPath.includes('/main/metadata')) {
        items.push({
          name: '元数据管理',
          path: '/main/metadata',
          meta: { title: '元数据管理' }
        })
        
        if (currentPath.includes('/metadata/detail/')) {
          items.push({
            name: '元数据详情',
            path: currentPath,
            meta: { title: '元数据详情' }
          })
        }
      } else if (currentPath.includes('/main/queries')) {
        items.push({
          name: '查询管理',
          path: '/main/queries',
          meta: { title: '查询管理' }
        })
        
        if (currentPath.includes('/queries/create')) {
          items.push({
            name: '新建查询',
            path: currentPath,
            meta: { title: '新建查询' }
          })
        } else if (currentPath.includes('/queries/edit/')) {
          items.push({
            name: '编辑查询',
            path: currentPath,
            meta: { title: '编辑查询' }
          })
        }
      } else if (currentPath.includes('/main/dashboards')) {
        items.push({
          name: '数据表盘',
          path: '/main/dashboards',
          meta: { title: '数据表盘' }
        })
        
        if (currentPath.includes('/dashboards/') && !currentPath.includes('/dashboards/create')) {
          if (currentPath.includes('/edit')) {
            items.push({
              name: '编辑表盘',
              path: currentPath,
              meta: { title: '编辑表盘' }
            })
          } else {
            items.push({
              name: '表盘详情',
              path: currentPath,
              meta: { title: '表盘详情' }
            })
          }
        } else if (currentPath.includes('/queries/create')) {
          items.push({
            name: '新建查询',
            path: currentPath,
            meta: { title: '新建查询' }
          })
        }
      } else if (currentPath.includes('/main/charts')) {
        items.push({
          name: '图表管理',
          path: '/main/charts',
          meta: { title: '图表管理' }
        })
        
        if (currentPath.includes('/charts/create')) {
          items.push({
            name: '创建图表',
            path: currentPath,
            meta: { title: '创建图表' }
          })
        } else if (currentPath.includes('/charts/') && currentPath.includes('/edit')) {
          items.push({
            name: '编辑图表',
            path: currentPath,
            meta: { title: '编辑图表' }
          })
        }
      } else if (currentPath === '/main/dashboard') {
        // 首页不再重复添加
      }
      
      return items
    })

    // 获取当前菜单标题
    const getCurrentMenuTitle = () => {
      // 如果是详情页面，返回父级菜单标题
      if (route.path.includes('/detail/')) {
        if (route.path.includes('/datasources')) {
          return '数据源管理'
        } else if (route.path.includes('/metadata')) {
          return '元数据管理'
        }
      }
      
      // 非详情页面，返回当前路由的标题
      const currentRoute = route.matched.find(item => item.meta?.title)
      return currentRoute?.meta?.title || '首页'
    }

    // 获取当前菜单路径
    const getCurrentMenuPath = () => {
      // 获取当前路由的一级路径
      const currentPath = route.path
      if (currentPath.includes('/main/datasources')) {
        return '/main/datasources'
      } else if (currentPath.includes('/main/metadata')) {
        return '/main/metadata'
      } else if (currentPath.includes('/main/queries')) {
        return '/main/queries'
      } else if (currentPath.includes('/main/charts')) {
        return '/main/charts'
      } else {
        return '/main/dashboard'
      }
    }

    // 切换侧边栏折叠状态
    const toggleCollapse = () => {
      isCollapsed.value = !isCollapsed.value
    }

    // 处理用户操作
    const handleUserCommand = async (command) => {
      if (command === 'logout') {
        try {
          await ElMessageBox.confirm('确定要退出登录吗？', '提示', {
            confirmButtonText: '确定',
            cancelButtonText: '取消',
            type: 'warning'
          })
          
          authStore.logout()
          ElMessage.success('退出登录成功')
          router.push('/login')
        } catch (error) {
          // 用户取消操作
        }
      } else if (command === 'profile') {
        // 跳转到个人资料页面
        router.push('/main/dashboard')
      }
    }

    // 处理刷新操作
    const handleRefresh = () => {
      // 刷新当前页面
      window.location.reload()
    }

    // 处理数据源刷新操作
    const handleDatasourceRefresh = () => {
      // 发送自定义事件到数据源列表页面
      window.dispatchEvent(new CustomEvent('refresh-datasource-list'))
    }

    // 处理查询刷新操作
    const handleQueryRefresh = () => {
      // 发送自定义事件到查询列表页面
      window.dispatchEvent(new CustomEvent('refresh-query-list'))
    }

    // 处理查询验证操作
    const handleQueryValidate = () => {
      // 发送自定义事件到查询构建器页面
      window.dispatchEvent(new CustomEvent('validate-query'))
    }

    // 处理查询执行操作
    const handleQueryExecute = () => {
      // 发送自定义事件到查询构建器页面
      window.dispatchEvent(new CustomEvent('execute-query'))
    }

    // 处理查询保存操作
    const handleQuerySave = () => {
      // 发送自定义事件到查询构建器页面
      window.dispatchEvent(new CustomEvent('save-query'))
    }

    // 监听路由变化，确保面包屑正确显示
    watch(() => route.path, () => {
      // 面包屑会自动更新
    })

    return {
      user,
      isCollapsed,
      activeMenu,
      breadcrumbItems,
      route,
      toggleCollapse,
      handleUserCommand,
      handleRefresh,
      handleDatasourceRefresh,
      handleQueryRefresh,
      handleQueryValidate,
      handleQueryExecute,
      handleQuerySave,
      getCurrentMenuTitle,
      getCurrentMenuPath
    }
  }
}
</script>

<style scoped>
.main-layout {
  height: 100vh;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.header {
  background-color: #409eff;
  color: white;
  padding: 0;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.header-content {
  display: flex;
  justify-content: space-between;
  align-items: center;
  height: 60px;
  padding: 0 20px;
}

.logo h2 {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
}

.user-info {
  display: flex;
  align-items: center;
}

.user-dropdown {
  display: flex;
  align-items: center;
  color: white;
  cursor: pointer;
  padding: 8px 12px;
  border-radius: 4px;
  transition: background-color 0.3s;
}

.user-dropdown:hover {
  background-color: rgba(255, 255, 255, 0.1);
}

.main-container {
  flex: 1;
  display: flex;
  overflow: hidden;
}

.sidebar {
  background-color: #304156;
  transition: width 0.3s;
}

.sidebar-header {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-bottom: 1px solid #2c3e50;
}

.collapse-btn {
  color: #bdc3c7;
  font-size: 18px;
}

.collapse-btn:hover {
  color: #ecf0f1;
}

.sidebar-menu {
  border: none;
  background-color: #304156;
}

.sidebar-menu:not(.el-menu--collapse) {
  width: 200px;
}

.sidebar-menu .el-menu-item {
  color: #bdc3c7;
}

.sidebar-menu .el-menu-item:hover {
  background-color: #263445;
  color: #ecf0f1;
}

.sidebar-menu .el-menu-item.is-active {
  background-color: #409eff;
  color: white;
}

/* 二级菜单样式 */
.sidebar-menu .el-sub-menu .el-sub-menu__title {
  color: white !important;
}

.sidebar-menu .el-sub-menu .el-sub-menu__title:hover {
  background-color: #263445;
  color: white;
}

.sidebar-menu .el-sub-menu.is-opened .el-sub-menu__title {
  color: white !important;
}

.sidebar-menu .el-sub-menu .el-menu {
  background-color: #263445;
}

.sidebar-menu .el-sub-menu .el-menu-item {
  background-color: #263445;
  color: #bdc3c7;
}

.sidebar-menu .el-sub-menu .el-menu-item:hover {
  background-color: #1a252f;
  color: #ecf0f1;
}

.sidebar-menu .el-sub-menu .el-menu-item.is-active {
  background-color: #409eff;
  color: white;
}

.main-content {
  flex: 1;
  padding: 0;
  background-color: #f0f2f5;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.breadcrumb-container {
  background-color: white;
  padding: 16px 20px;
  border-bottom: 1px solid #e6e8eb;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
}

.breadcrumb-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.breadcrumb-left {
  flex: 1;
}

.breadcrumb-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.page-content {
  flex: 1;
  overflow-y: auto;
}
</style>