import { createRouter, createWebHistory } from 'vue-router'
import Layout from '@/components/Layout.vue'
import SQLLab from '../views/SQLLab.vue'

const routes = [
  {
    path: '/',
    name: 'Layout',
    component: Layout,
    meta: { requiresAuth: true },
    children: [
      {
          path: '',
          redirect: '/data-queries/sql-lab'
        },

      {
        path: '/dashboards',
        name: 'Dashboards',
        component: () => import('../views/Dashboards.vue'),
        meta: { requiresAuth: true }
      },
      {
        path: '/dashboard/edit/:id',
        name: 'DashboardEdit',
        component: () => import('../views/DashboardEdit.vue'),
        meta: { requiresAuth: true }
      },
      {
        path: '/dashboard/view/:id',
        name: 'DashboardView',
        component: () => import('../views/DashboardView.vue'),
        meta: { requiresAuth: true }
      },
      {        
        path: '/charts',
        name: 'Charts',
        component: () => import('../views/Charts.vue'),
        meta: { requiresAuth: true }
      },
      {        
        path: '/chart/create',
        name: 'ChartCreate',
        component: () => import('../views/ChartEdit.vue'),
        meta: { requiresAuth: true }
      },
      {        
        path: '/datasources',
        name: 'Datasources',
        component: () => import('../views/Datasources.vue'),
        meta: { requiresAuth: true }
      },
      {        
        path: '/datasource/new',
        name: 'DatasourceNew',
        component: () => import('../views/Datasources.vue'),
        meta: { requiresAuth: true }
      },
      {        
        path: '/datasource/:id',
        name: 'DatasourceDetail',
        component: () => import('../views/DatasourceDetail.vue'),
        meta: { requiresAuth: true }
      },
      {        
        path: '/data-queries',
        name: 'DataQueries',
        component: () => import('../views/DataQueries.vue'),
        meta: { requiresAuth: true }
      },
      {
        path: '/data-queries/:id',
        name: 'DataQueryDetail',
        component: () => import('../views/DataQueryDetail.vue'),
        meta: { requiresAuth: true }
      },

      {
        path: '/chart/edit/:id',
        name: 'ChartEdit',
        component: () => import('../views/ChartEdit.vue'),
        meta: { requiresAuth: true }
      }
    ]
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('../views/Login.vue'),
    meta: { requiresAuth: false }
  },
  {
    path: '/register',
    name: 'Register',
    component: () => import('../views/Register.vue'),
    meta: { requiresAuth: false }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由守卫
router.beforeEach((to, from, next) => {
  const requiresAuth = to.matched.some(record => record.meta.requiresAuth)
  const isAuthenticated = localStorage.getItem('token') !== null
  
  if (requiresAuth && !isAuthenticated) {
    next({ name: 'Login' })
  } else {
    next()
  }
})

export default router