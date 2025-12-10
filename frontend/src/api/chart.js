import request from '@/utils/request'

/**
 * 获取图表列表
 * @param {Object} params 查询参数
 * @param {number} params.page 页码
 * @param {number} params.page_size 每页数量
 * @param {string} params.search 搜索关键词
 * @returns {Promise} 响应结果
 */
export function getChartList(params) {
  return request({
    url: '/api/v1/charts',
    method: 'get',
    params
  })
}

/**
 * 获取图表详情
 * @param {number} id 图表ID
 * @returns {Promise} 响应结果
 */
export function getChartDetail(id) {
  return request({
    url: `/api/v1/charts/${id}`,
    method: 'get'
  })
}

/**
 * 创建图表
 * @param {Object} data 图表数据
 * @param {string} data.title 图表标题
 * @param {string} data.description 图表描述
 * @param {string} data.type 图表类型
 * @param {number} data.query_id 查询ID
 * @param {Object} data.config 图表配置
 * @param {boolean} data.is_public 是否公开
 * @returns {Promise} 响应结果
 */
export function createChart(data) {
  return request({
    url: '/api/v1/charts',
    method: 'post',
    data
  })
}

/**
 * 更新图表
 * @param {number} id 图表ID
 * @param {Object} data 图表数据
 * @returns {Promise} 响应结果
 */
export function updateChart(id, data) {
  return request({
    url: `/api/v1/charts/${id}`,
    method: 'put',
    data
  })
}

/**
 * 删除图表
 * @param {number} id 图表ID
 * @returns {Promise} 响应结果
 */
export function deleteChart(id) {
  return request({
    url: `/api/v1/charts/${id}`,
    method: 'delete'
  })
}

/**
 * 获取图表数据
 * @param {number} id 图表ID
 * @returns {Promise} 响应结果
 */
export function getChartData(id) {
  return request({
    url: `/api/v1/charts/${id}/data`,
    method: 'get'
  })
}

/**
 * 保存图表配置
 * @param {number} id 图表ID
 * @param {Object} config 图表配置
 * @returns {Promise} 响应结果
 */
export function saveChartConfig(id, config) {
  return request({
    url: `/api/v1/charts/${id}`,
    method: 'put',
    data: { config }
  })
}