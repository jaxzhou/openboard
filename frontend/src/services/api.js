import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  timeout: 10000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// 请求拦截器
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// 响应拦截器
api.interceptors.response.use(
  (response) => {
    return response.data
  },
  (error) => {
    if (error.response?.status === 401) {
      // 清除本地存储
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      
      // 动态导入store以避免循环依赖
      import('../stores/auth').then(({ useAuthStore }) => {
        const authStore = useAuthStore()
        authStore.logout()
      })
      
      // 跳转到登录页面
      window.location.href = '/login'
    }
    return Promise.reject(error.response?.data || error)
  }
)

// 认证相关API
export const authAPI = {
  login: (credentials) => api.post('/auth/login', credentials),
  register: (userData) => api.post('/auth/register', userData)
}

// 用户相关API
export const userAPI = {
  getProfile: () => api.get('/user/profile')
}

// 数据源相关API
export const datasourceAPI = {
  getSupportedTypes: () => api.get('/datasource/types'),
  testConnection: (data) => api.post('/datasource/test-connection', data),
  create: (data) => api.post('/datasource', data),
  getList: (params) => api.get('/datasource', { params }),
  getDetail: (id) => api.get(`/datasource/${id}`),
  update: (id, data) => api.put(`/datasource/${id}`, data),
  delete: (id) => api.delete(`/datasource/${id}`)
}

// 元数据相关API
export const metadataAPI = {
  scan: (data) => api.post('/metadata/scan', data),
  getList: (params) => api.get('/metadata', { params }),
  getDetail: (id) => api.get(`/metadata/${id}`),
  getColumns: (tableId) => api.get(`/metadata/${tableId}/columns`)
}

// 查询相关API
export const queryAPI = {
  create: (data) => api.post('/query', data),
  update: (id, data) => api.put(`/query/${id}`, data),
  getList: (params) => api.get('/query', { params }),
  getDetail: (id) => api.get(`/query/${id}`),
  delete: (id) => api.delete(`/query/${id}`),
  execute: (data) => api.post('/query/execute', data),
  validate: (data) => api.post('/query/validate', data),
  build: (data) => api.post('/query/build', data)
}

// 数据表盘相关API
export const dashboardAPI = {
  // 表盘管理
  create: (data) => api.post('/dashboard', data),
  update: (id, data) => api.put(`/dashboard/${id}`, data),
  getList: (params) => api.get('/dashboard', { params }),
  getDetail: (id) => api.get(`/dashboard/${id}`),
  delete: (id) => api.delete(`/dashboard/${id}`),
  
  // 图表管理
  createChart: (dashboardId, data) => api.post(`/dashboard/${dashboardId}/charts`, data),
  getDashboardCharts: (dashboardId) => api.get(`/dashboard/${dashboardId}/charts`),
  updateChart: (id, data) => api.put(`/dashboard/charts/${id}`, data),
  getChart: (id) => api.get(`/dashboard/charts/${id}`),
  deleteChart: (id) => api.delete(`/dashboard/charts/${id}`),
  executeChartQuery: (id) => api.post(`/dashboard/charts/${id}/execute`),
  getChartPreview: (id) => api.post(`/dashboard/charts/${id}/preview`),
  duplicateChart: (id) => api.post(`/dashboard/charts/${id}/duplicate`),
  batchUpdateCharts: (data) => api.post(`/dashboard/charts/batch-update`, data)
}

// 图表相关API (独立图表管理)
export const chartAPI = {
  // 图表管理
  create: (data) => api.post('/charts', data),
  update: (id, data) => api.put(`/charts/${id}`, data),
  getList: (params) => api.get('/charts', { params }),
  getDetail: (id) => api.get(`/charts/${id}`),
  delete: (id) => api.delete(`/charts/${id}`),
  
  // 图表操作
  execute: (id) => api.post(`/charts/${id}/execute`),
  preview: (id, config) => api.post(`/charts/${id}/preview`, config),
  duplicate: (id) => api.post(`/charts/${id}/duplicate`),
  export: (id) => api.get(`/charts/${id}/export`),
  
  // 添加到仪表盘
  addToDashboard: (chartId, dashboardId) => api.post(`/charts/${chartId}/add-to-dashboard`, { dashboard_id: dashboardId }),
  
  // 图表模板
  getTemplates: () => api.get('/charts/templates'),
  createFromTemplate: (templateId, data) => api.post(`/charts/templates/${templateId}/create`, data)
}

export default api