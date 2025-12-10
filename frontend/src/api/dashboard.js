import request from '@/utils/request';

/**
 * 获取仪表板列表
 * @param {Object} params - 查询参数
 * @param {number} params.page - 页码
 * @param {number} params.pageSize - 每页数量
 * @param {string} params.search - 搜索关键词
 * @returns {Promise} 仪表板列表数据
 */
export function getDashboardList(params = {}) {
  return request({
    url: '/api/v1/dashboards',
    method: 'get',
    params: {
      page: params.page || 1,
      page_size: params.pageSize || 10,
      search: params.search || ''
    }
  });
}

/**
 * 获取仪表板详情
 * @param {number} id - 仪表板ID
 * @returns {Promise} 仪表板详细信息
 */
export function getDashboardDetail(id) {
  return request({
    url: `/api/v1/dashboards/${id}`,
    method: 'get'
  });
}

/**
 * 创建仪表板
 * @param {Object} data - 仪表板数据
 * @param {string} data.title - 仪表板标题
 * @param {string} data.description - 仪表板描述
 * @param {Object} data.layout - 布局配置
 * @param {Object} data.config - 仪表板配置
 * @param {boolean} data.is_public - 是否公开
 * @returns {Promise} 创建的仪表板信息
 */
export function createDashboard(data) {
  return request({
    url: '/api/v1/dashboards',
    method: 'post',
    data
  });
}

/**
 * 更新仪表板
 * @param {number} id - 仪表板ID
 * @param {Object} data - 仪表板数据
 * @param {string} [data.title] - 仪表板标题
 * @param {string} [data.description] - 仪表板描述
 * @param {Object} [data.layout] - 布局配置
 * @param {Object} [data.config] - 仪表板配置
 * @param {boolean} [data.is_public] - 是否公开
 * @returns {Promise} 更新后的仪表板信息
 */
export function updateDashboard(id, data) {
  return request({
    url: `/api/v1/dashboards/${id}`,
    method: 'put',
    data
  });
}

/**
 * 删除仪表板
 * @param {number} id - 仪表板ID
 * @returns {Promise} 删除结果
 */
export function deleteDashboard(id) {
  return request({
    url: `/api/v1/dashboards/${id}`,
    method: 'delete'
  });
}

/**
 * 复制仪表板
 * @param {number} id - 原仪表板ID
 * @param {string} title - 新仪表板标题
 * @returns {Promise} 复制后的仪表板信息
 */
export function duplicateDashboard(id, title) {
  return request({
    url: `/api/v1/dashboards/${id}/duplicate`,
    method: 'post',
    data: { title }
  });
}

/**
 * 在仪表板中添加部件
 * @param {number} dashboardId - 仪表板ID
 * @param {Object} data - 部件数据
 * @param {string} data.title - 部件标题
 * @param {string} data.type - 部件类型
 * @param {number} data.chart_id - 图表ID
 * @param {Object} data.config - 部件配置
 * @param {Object} data.position - 位置信息
 * @returns {Promise} 创建的部件信息
 */
export function addWidget(dashboardId, data) {
  return request({
    url: `/api/v1/dashboards/${dashboardId}/widgets`,
    method: 'post',
    data
  });
}

/**
 * 更新仪表板部件
 * @param {number} dashboardId - 仪表板ID
 * @param {number} widgetId - 部件ID
 * @param {Object} data - 部件数据
 * @param {string} [data.title] - 部件标题
 * @param {Object} [data.config] - 部件配置
 * @param {Object} [data.position] - 位置信息
 * @returns {Promise} 更新后的部件信息
 */
export function updateWidget(dashboardId, widgetId, data) {
  return request({
    url: `/api/v1/dashboards/${dashboardId}/widgets/${widgetId}`,
    method: 'put',
    data
  });
}

/**
 * 删除仪表板部件
 * @param {number} dashboardId - 仪表板ID
 * @param {number} widgetId - 部件ID
 * @returns {Promise} 删除结果
 */
export function deleteWidget(dashboardId, widgetId) {
  return request({
    url: `/api/v1/dashboards/${dashboardId}/widgets/${widgetId}`,
    method: 'delete'
  });
}

/**
 * 批量更新仪表板部件位置
 * @param {number} dashboardId - 仪表板ID
 * @param {Array} positions - 位置更新数据数组
 * @returns {Promise} 更新结果
 */
export function updateWidgetPositions(dashboardId, positions) {
  return request({
    url: `/api/v1/dashboards/${dashboardId}/widgets/positions`,
    method: 'put',
    data: { positions }
  });
}