import request from '@/utils/request'

// 执行SQL查询
export const executeSQL = async (data) => {
  const response = await request({
    url: '/api/v1/sql-lab/execute',
    method: 'post',
    data
  });
  // 确保返回统一的格式
  if (response.success === undefined) {
    // 兼容旧的响应格式
    return {
      success: true,
      data: response.data || [],
      message: response.message || 'Query executed successfully'
    };
  }
  return response;
}

// 获取SQL查询历史
export const getSQLHistory = async (params = {}) => {
  const response = await request({
    url: '/api/v1/sql-lab/history',
    method: 'get',
    params
  });
  // 确保返回统一的格式
  if (response.success === undefined) {
    // 兼容旧的响应格式
    return {
      success: true,
      data: response.data || [],
      pagination: {
        current_page: response.current_page,
        total_items: response.total_items,
        page_size: response.page_size
      },
      message: 'Query history fetched successfully'
    };
  }
  return response;
}

// 获取单个SQL查询详情
export const getSQLQuery = async (id) => {
  const response = await request({
    url: `/api/v1/sql-lab/${id}`,
    method: 'get'
  });
  // 确保返回统一的格式
  if (response.success === undefined) {
    // 兼容旧的响应格式
    return {
      success: true,
      data: response.data || response,
      message: 'Query details fetched successfully'
    };
  }
  return response;
}

// 兼容ChartEdit.vue中使用的executeQuery名称
export const executeQuery = executeSQL;

// 保存查询相关接口

// 创建保存的查询
export const createSavedQuery = async (data) => {
  const response = await request({
    url: '/api/v1/sql-lab/saved',
    method: 'post',
    data
  });
  // 确保返回统一的格式
  if (response.success === undefined) {
    // 兼容旧的响应格式
    return {
      success: true,
      data: response.data || response,
      message: response.message || 'Saved query created successfully'
    };
  }
  return response;
};

// 获取保存的查询列表
export const getSavedQueries = async () => {
  const response = await request({
    url: '/api/v1/sql-lab/saved',
    method: 'get'
  });
  // 确保返回统一的格式
  if (response.success === undefined) {
    // 兼容旧的响应格式
    return {
      success: true,
      data: response.data || [],
      message: 'Saved queries fetched successfully'
    };
  }
  return response;
};

// 获取单个保存的查询详情
export const getSavedQuery = async (id) => {
  const response = await request({
    url: `/api/v1/sql-lab/saved/${id}`,
    method: 'get'
  });
  // 确保返回统一的格式
  if (response.success === undefined) {
    // 兼容旧的响应格式
    return {
      success: true,
      data: response.data || response,
      message: 'Saved query details fetched successfully'
    };
  }
  return response;
};

// 更新保存的查询
export const updateSavedQuery = async (id, data) => {
  const response = await request({
    url: `/api/v1/sql-lab/saved/${id}`,
    method: 'put',
    data
  });
  // 确保返回统一的格式
  if (response.success === undefined) {
    // 兼容旧的响应格式
    return {
      success: true,
      data: response.data || response,
      message: 'Saved query updated successfully'
    };
  }
  return response;
};

// 删除保存的查询
export const deleteSavedQuery = async (id) => {
  const response = await request({
    url: `/api/v1/sql-lab/saved/${id}`,
    method: 'delete'
  });
  // 确保返回统一的格式
  if (response.success === undefined) {
    // 兼容旧的响应格式
    return {
      success: true,
      message: 'Saved query deleted successfully'
    };
  }
  return response;
};

// 数据查询相关别名（保持向后兼容）
export const createDataQuery = createSavedQuery;
export const getDataQueries = getSavedQueries;
export const getDataQuery = getSavedQuery;
export const updateDataQuery = updateSavedQuery;
export const deleteDataQuery = deleteSavedQuery;

// 查询配置相关接口

// 创建查询配置
export const createQueryConfig = async (savedQueryId, data) => {
  const response = await request({
    url: `/api/v1/sql-lab/saved/${savedQueryId}/query-config`,
    method: 'post',
    data
  });
  // 确保返回统一的格式
  if (response.success === undefined) {
    // 兼容旧的响应格式
    return {
      success: true,
      data: response.data || response,
      message: response.message || 'Query config created successfully'
    };
  }
  return response;
};

// 获取查询配置
export const getQueryConfig = async (savedQueryId) => {
  const response = await request({
    url: `/api/v1/sql-lab/saved/${savedQueryId}/query-config`,
    method: 'get'
  });
  // 确保返回统一的格式
  if (response.success === undefined) {
    // 兼容旧的响应格式
    return {
      success: true,
      data: response.data || response,
      message: 'Query config fetched successfully'
    };
  }
  return response;
};

// 更新查询配置
export const updateQueryConfig = async (savedQueryId, data) => {
  const response = await request({
    url: `/api/v1/sql-lab/saved/${savedQueryId}/query-config`,
    method: 'put',
    data
  });
  // 确保返回统一的格式
  if (response.success === undefined) {
    // 兼容旧的响应格式
    return {
      success: true,
      data: response.data || response,
      message: 'Query config updated successfully'
    };
  }
  return response;
};

// 删除查询配置
export const deleteQueryConfig = async (savedQueryId) => {
  const response = await request({
    url: `/api/v1/sql-lab/saved/${savedQueryId}/query-config`,
    method: 'delete'
  });
  // 确保返回统一的格式
  if (response.success === undefined) {
    // 兼容旧的响应格式
    return {
      success: true,
      message: 'Query config deleted successfully'
    };
  }
  return response;
};