import request from '@/utils/request';

// 数据源API服务
const datasourceService = {
  // 获取数据源列表
  async listDatasources(params = {}) {
    try {
      const response = await request.get('/api/v1/datasources', { params });
      // 确保返回统一的格式
      if (response.success === undefined) {
        return {
          success: true,
          data: response.data || response || [],
          message: 'Datasources fetched successfully'
        };
      }
      return response;
    } catch (error) {
      console.error('获取数据源列表失败:', error);
      return {
        success: false,
        data: [],
        error: { message: '获取数据源列表失败' }
      };
    }
  },

  // 获取单个数据源信息
  async getDatasource(id) {
    const response = await request.get(`/api/v1/datasources/${id}`);
    if (response.success === undefined) {
      return {
        success: true,
        data: response.data || response,
        message: 'Datasource fetched successfully'
      };
    }
    return response;
  },

  // 创建数据源
  async createDatasource(data) {
    const response = await request.post('/api/v1/datasources', data);
    if (response.success === undefined) {
      return {
        success: true,
        data: response.data || response,
        message: 'Datasource created successfully'
      };
    }
    return response;
  },

  // 更新数据源
  async updateDatasource(id, data) {
    const response = await request.put(`/api/v1/datasources/${id}`, data);
    if (response.success === undefined) {
      return {
        success: true,
        data: response.data || response,
        message: 'Datasource updated successfully'
      };
    }
    return response;
  },

  // 删除数据源
  async deleteDatasource(id) {
    const response = await request.delete(`/api/v1/datasources/${id}`);
    if (response.success === undefined) {
      return {
        success: true,
        data: response.data || response,
        message: 'Datasource deleted successfully'
      };
    }
    return response;
  },

  // 测试数据源连接
  async testConnection(data) {
    const response = await request.post('/api/v1/datasources/test', data);
    if (response.success === undefined) {
      return {
        success: true,
        data: response.data || response,
        message: 'Connection test completed'
      };
    }
    return response;
  },

  // 获取数据源表列表
  async getTables(id) {
    const response = await request.get(`/api/v1/datasources/${id}/tables`);
    if (response.success === undefined) {
      return {
        success: true,
        data: response.data || response || [],
        message: 'Tables fetched successfully'
      };
    }
    return response;
  },

  // 获取表的列信息
  async getTableColumns(datasourceId, tableName) {
    const response = await request.get(`/api/v1/datasources/${datasourceId}/tables/${tableName}/columns`);
    if (response.success === undefined) {
      return {
        success: true,
        data: response.data || response || [],
        message: 'Table columns fetched successfully'
      };
    }
    return response;
  },
  
  // 获取表的索引信息
  async getTableIndexes(datasourceId, tableName) {
    const response = await request.get(`/api/v1/datasources/${datasourceId}/tables/${tableName}/indexes`);
    if (response.success === undefined) {
      return {
        success: true,
        data: response.data || response || [],
        message: 'Table indexes fetched successfully'
      };
    }
    return response;
  },
  
  // 获取表的外键信息
  async getTableForeignKeys(datasourceId, tableName) {
    const response = await request.get(`/api/v1/datasources/${datasourceId}/tables/${tableName}/foreign-keys`);
    if (response.success === undefined) {
      return {
        success: true,
        data: response.data || response || [],
        message: 'Table foreign keys fetched successfully'
      };
    }
    return response;
  },
  
  // 获取表的元数据信息
  async getTableMetadata(datasourceId, tableName) {
    const response = await request.get(`/api/v1/datasources/${datasourceId}/tables/${tableName}/metadata`);
    if (response.success === undefined) {
      return {
        success: true,
        data: response.data || response,
        message: 'Table metadata fetched successfully'
      };
    }
    return response;
  },
  
  // 获取数据源的模式信息
  async getSchemaMetadata(datasourceId) {
    const response = await request.get(`/api/v1/datasources/${datasourceId}/schema`);
    if (response.success === undefined) {
      return {
        success: true,
        data: response.data || response,
        message: 'Schema metadata fetched successfully'
      };
    }
    return response;
  },
  
  // 触发元数据扫描
  async scanMetadata(datasourceId) {
    const response = await request.post(`/api/v1/datasources/${datasourceId}/scan-metadata`);
    if (response.success === undefined) {
      return {
        success: true,
        data: response.data || response,
        message: 'Metadata scan initiated successfully'
      };
    }
    return response;
  },
  
  // 获取元数据扫描任务列表
  async getMetadataScanTasks() {
    const response = await request.get('/api/v1/metadata/scan-tasks');
    if (response.success === undefined) {
      return {
        success: true,
        data: response.data || response || [],
        message: 'Metadata scan tasks fetched successfully'
      };
    }
    return response;
  },
  
  // 获取元数据扫描任务详情
  async getMetadataScanTask(taskId) {
    const response = await request.get(`/api/v1/metadata/scan-tasks/${taskId}`);
    if (response.success === undefined) {
      return {
        success: true,
        data: response.data || response,
        message: 'Metadata scan task fetched successfully'
      };
    }
    return response;
  },
  
  // 获取数据源关联的元数据扫描任务
  async getDatasourceScanTasks(datasourceId) {
    const response = await request.get(`/api/v1/datasources/${datasourceId}/scan-tasks`);
    if (response.success === undefined) {
      return {
        success: true,
        data: response.data || response || [],
        message: 'Datasource scan tasks fetched successfully'
      };
    }
    return response;
  }
};

// 默认导出
export default datasourceService;

// 命名导出，支持旧的导入方式
export const getDataSourceList = datasourceService.listDatasources;
export const getDatasourceDetail = datasourceService.getDatasource;
export const createDatasource = datasourceService.createDatasource;
export const updateDatasource = datasourceService.updateDatasource;
export const deleteDatasource = datasourceService.deleteDatasource;
export const testDatasourceConnection = datasourceService.testConnection;
export const getTables = datasourceService.getTables;
export const getTableColumns = datasourceService.getTableColumns;
export const getSchemaMetadata = datasourceService.getSchemaMetadata;
export const scanMetadata = datasourceService.scanMetadata;
export const getMetadataScanTasks = datasourceService.getMetadataScanTasks;
export const getMetadataScanTask = datasourceService.getMetadataScanTask;
export const getDatasourceScanTasks = datasourceService.getDatasourceScanTasks;