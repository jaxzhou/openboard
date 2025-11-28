import { createRouter, createWebHistory } from 'vue-router'
import Login from '../views/Login.vue'
import Register from '../views/Register.vue'
import Dashboard from '../views/Dashboard.vue'
import DataSourceList from '../views/DataSourceList.vue'
import MetadataList from '../views/MetadataList.vue'
import MainLayout from '../layouts/MainLayout.vue'
import { useAuthStore } from '../stores/auth'

const routes = [
  {
    path: '/',
    redirect: '/login'
  },
  {
    path: '/login',
    name: 'Login',
    component: Login,
    meta: { requiresGuest: true }
  },
  {
    path: '/register',
    name: 'Register',
    component: Register,
    meta: { requiresGuest: true }
  },
  {
    path: '/main',
    component: MainLayout,
    meta: { requiresAuth: true },
    redirect: '/main/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: Dashboard,
        meta: { title: '仪表盘' }
      },
      {
        path: 'datasources',
        name: 'DataSourceList',
        component: DataSourceList,
        meta: { title: '数据源管理' }
      },
      {
        path: 'datasources/detail/:id',
        name: 'DataSourceDetail',
        component: () => import('../views/DataSourceDetail.vue'),
        meta: { title: '数据源详情' }
      },
      {
        path: 'datasources/create',
        name: 'CreateDataSource',
        component: () => import('../views/CreateDataSource.vue'),
        meta: { title: '新建数据源' }
      },
      {
        path: 'datasources/edit/:id',
        name: 'EditDataSource',
        component: () => import('../views/EditDataSource.vue'),
        meta: { title: '编辑数据源' }
      },
      {
        path: 'metadata',
        name: 'MetadataList',
        component: MetadataList,
        meta: { title: '元数据管理' }
      },
      {
        path: 'metadata/detail/:id',
        name: 'MetadataDetail',
        component: () => import('../views/MetadataDetail.vue'),
        meta: { title: '元数据详情' }
      },
      {
        path: 'queries',
        name: 'QueryList',
        component: () => import('../views/QueryList.vue'),
        meta: { title: '查询管理' }
      },
      {
        path: 'queries',
        name: 'QueryList',
        component: () => import('../views/QueryList.vue'),
        meta: { title: '查询管理' }
      },
      {
        path: 'queries/create',
        name: 'CreateQuery',
        component: () => import('../views/QueryBuilder.vue'),
        meta: { title: '新建查询' }
      },
      {
        path: 'queries/edit/:id',
        name: 'EditQuery',
        component: () => import('../views/QueryBuilder.vue'),
        meta: { title: '编辑查询' }
      },
      {
        path: 'dashboards',
        name: 'DashboardList',
        component: () => import('../views/DashboardList.vue'),
        meta: { title: '数据表盘' }
      },
      {
        path: 'dashboards/:id',
        name: 'DashboardDetail',
        component: () => import('../views/DashboardDetail.vue'),
        meta: { title: '表盘详情' }
      },
      {
        path: 'dashboards/:id/edit',
        name: 'EditDashboard',
        component: () => import('../views/DashboardDetail.vue'),
        meta: { title: '编辑表盘' }
      },
      {
        path: 'charts',
        name: 'ChartManager',
        component: () => import('../views/ChartManager.vue'),
        meta: { title: '图表管理' }
      },
      {
        path: 'charts/create',
        name: 'CreateChart',
        component: () => import('../views/ChartEditorPage.vue'),
        meta: { title: '创建图表' }
      },
      {
        path: 'charts/:id/edit',
        name: 'EditChart',
        component: () => import('../views/ChartEditorPage.vue'),
        meta: { title: '编辑图表' }
      },
      {
        path: 'test-chart',
        name: 'TestChart',
        component: () => import('../views/TestChart.vue'),
        meta: { title: '图表测试' }
      }
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由守卫
router.beforeEach((to, _, next) => {
  const authStore = useAuthStore()
  
  if (to.meta.requiresAuth && !authStore.isAuthenticated) {
    next('/login')
  } else if (to.meta.requiresGuest && authStore.isAuthenticated) {
    next('/main/dashboard')
  } else {
    next()
  }
})

export default router