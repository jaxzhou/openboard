<template>
  <div class="datasources-container">
    <h1>数据源管理</h1>
    <div class="actions">
      <button class="btn btn-primary" @click="showCreateForm = true">添加数据源</button>
    </div>
    
    <!-- 数据源列表 -->
    <div class="datasources-list" v-if="!showCreateForm">
      <div class="table-responsive">
        <table class="table table-striped">
          <thead>
            <tr>
              <th>名称</th>
              <th>类型</th>
              <th>状态</th>
              <th>创建时间</th>
              <th>操作</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="datasource in datasources" :key="datasource.id">
              <td>
                <a href="#" class="datasource-name-link" @click.prevent="viewDatasource(datasource)">
                  {{ datasource.name }} <span class="view-icon">↗</span>
                </a>
              </td>
              <td>{{ datasource.type }}</td>
              <td>
                <span class="badge" :class="datasource.is_active ? 'badge-success' : 'badge-warning'">
                  {{ datasource.is_active ? '活跃' : '禁用' }}
                </span>
              </td>
              <td>{{ formatDate(datasource.created_at) }}</td>
              <td>
                <button class="btn btn-sm btn-info" @click="editDatasource(datasource)">编辑</button>
                <button class="btn btn-sm btn-danger" @click="deleteDatasource(datasource.id)">删除</button>
                <button class="btn btn-sm btn-secondary" @click="testConnection(datasource.id)">测试连接</button>
                <button class="btn btn-sm btn-secondary" @click="viewDatasource(datasource)">查看详情</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-if="datasources.length === 0" class="no-data">
        暂无数据源，请点击上方按钮添加
      </div>
    </div>
    
    <!-- 创建/编辑数据源表单 -->
    <div class="datasource-form" v-if="showCreateForm">
      <h2>{{ isEdit ? '编辑数据源' : '创建数据源' }}</h2>
      <form @submit.prevent="submitForm">
        <div class="form-group">
          <label for="name">数据源名称</label>
          <input type="text" id="name" v-model="formData.name" class="form-control" required>
        </div>
        
        <div class="form-group">
              <label for="type">数据源类型</label>
              <select id="type" v-model="formData.type" class="form-control" required @change="handleTypeChange(formData.type)">
                <option value="mysql">MySQL</option>
                <option value="postgres">PostgreSQL</option>
                <option value="sqlite">SQLite</option>
                <option value="mssql">SQL Server</option>
              </select>
            </div>
        
        <!-- 连接参数字段组 -->
          <div class="connection-params">
            <h3>连接参数</h3>
            
            <div class="form-group">
              <label for="host">主机地址</label>
              <input type="text" id="host" v-model="formData.host" class="form-control" required>
            </div>
            
            <div class="form-group">
              <label for="port">端口</label>
              <input type="number" id="port" v-model="formData.port" class="form-control" required>
              <small class="form-text text-muted">{{ formData.type === 'mysql' ? 'MySQL默认3306' : formData.type === 'postgres' ? 'PostgreSQL默认5432' : formData.type === 'mssql' ? 'SQL Server默认1433' : 'SQLite无需端口' }}</small>
            </div>
            
            <div class="form-group">
              <label for="username">用户名</label>
              <input type="text" id="username" v-model="formData.username" class="form-control" required>
            </div>
            
            <div class="form-group">
              <label for="password">密码</label>
              <input type="password" id="password" v-model="formData.password" class="form-control">
            </div>
            
            <!-- 数据库名称字段 - SQLite可能不需要 -->
            <div class="form-group" v-if="formData.type !== 'sqlite'">
              <label for="database">数据库名称</label>
              <input type="text" id="database" v-model="formData.database" class="form-control" required>
            </div>
            
            <!-- SQLite特有字段 -->
            <div class="form-group" v-if="formData.type === 'sqlite'">
              <label for="database">数据库文件路径</label>
              <input type="text" id="database" v-model="formData.database" class="form-control" required>
              <small class="form-text text-muted">例如: /path/to/database.db 或相对路径 ./data.db</small>
            </div>
            
            <!-- PostgreSQL特有字段 -->
            <div class="form-group" v-if="formData.type === 'postgres'">
              <label for="ssl_mode">SSL模式</label>
              <select id="ssl_mode" v-model="formData.ssl_mode" class="form-control">
                <option value="">禁用</option>
                <option value="allow">允许</option>
                <option value="prefer">偏好</option>
                <option value="require">要求</option>
                <option value="verify-ca">验证CA</option>
                <option value="verify-full">完全验证</option>
              </select>
            </div>
            
            <!-- 测试连接按钮 -->
            <div class="form-group">
              <button type="button" class="btn btn-info" @click="testFormConnection">测试连接</button>
            </div>
          </div>
        
        <div class="form-group">
          <label for="description">描述</label>
          <textarea id="description" v-model="formData.description" class="form-control"></textarea>
        </div>
        
        <div class="form-group">
          <label>
            <input type="checkbox" v-model="formData.is_active"> 启用数据源
          </label>
        </div>
        
        <div class="form-actions">
          <button type="submit" class="btn btn-primary">{{ isEdit ? '更新' : '创建' }}</button>
          <button type="button" class="btn btn-secondary" @click="cancelForm">取消</button>
        </div>
      </form>
    </div>
  </div>
</template>

<script>
import datasourceService from '@/api/datasource'

export default {
  name: 'Datasources',
  data() {
    return {
      datasources: [],
      showCreateForm: false,
      isEdit: false,
      loading: false,
      formData: {
      id: null,
      name: '',
      type: 'mysql',
      host: 'localhost',
      port: '',
      username: '',
      password: '',
      database: '',
      ssl_mode: 'disable',
      description: '',
      is_active: true,
      created_at: '',
      updated_at: ''
    }
    }
  },
  mounted() {
    this.fetchDatasources()
    
    // Check if we need to show the create form based on route
    const path = this.$route.path
    if (path === '/datasource/new') {
      this.showCreateForm = true
    }
  },
  methods: {
      async fetchDatasources() {
        this.loading = true
        try {
          const response = await datasourceService.listDatasources()
          if (response.success) {
            // 直接使用后端返回的数据结构
            this.datasources = response.data
          } else {
            this.$message.error(response.error?.message || '获取数据源列表失败')
          }
        } catch (error) {
          console.error('获取数据源列表错误:', error)
          this.$message.error('获取数据源列表失败，请稍后再试')
        } finally {
          this.loading = false
        }
      },
      
      viewDatasource(datasource) {
        this.$router.push(`/datasource/${datasource.id}`);
      },
    
    handleTypeChange(newType) {
      // 根据数据源类型自动设置默认端口
      this.formData.port = newType === 'mysql' ? '3306' : 
                          newType === 'postgres' ? '5432' : 
                          newType === 'mssql' ? '1433' : '';
    },
    
    editDatasource(datasource) {
      this.isEdit = true
      // 解析connection_url获取连接参数
      let connectionParams = {};
      try {
        if (datasource.connection_url && datasource.connection_url.trim() !== '') {
          // 尝试解析JSON格式的connection_url
          connectionParams = JSON.parse(datasource.connection_url);
        }
      } catch (e) {
        console.error('解析连接参数失败:', e);
        // 解析失败时使用空对象
        connectionParams = {};
      }
      
      // 使用解析出的连接参数填充表单
      this.formData = {
        id: datasource.id,
        name: datasource.name,
        type: datasource.type,
        host: connectionParams.host || 'localhost',
        port: connectionParams.port || (datasource.type === 'mysql' ? '3306' : datasource.type === 'postgres' ? '5432' : ''),
        username: connectionParams.username || '',
        password: connectionParams.password || '',
        database: connectionParams.database || '',
        ssl_mode: connectionParams.ssl_mode || 'disable',
        description: datasource.description || '',
        is_active: datasource.is_active !== undefined ? datasource.is_active : true,
        created_at: datasource.created_at || '',
        updated_at: datasource.updated_at || ''
      }
      this.showCreateForm = true
    },
    
    async submitForm() {
      // 验证基本字段
      if (!this.formData.name) {
        this.$message.warning('请填写数据源名称');
        return;
      }
      
      if (!this.formData.type) {
        this.$message.warning('请选择数据源类型');
        return;
      }

      // 根据数据源类型验证连接参数
      if (this.formData.type !== 'sqlite') {
        // 非SQLite需要验证的字段
        if (!this.formData.host) {
          this.$message.warning('请填写主机地址');
          return;
        }
        
        if (!this.formData.port) {
          this.$message.warning('请填写端口号');
          return;
        } else if (isNaN(parseInt(this.formData.port))) {
          this.$message.warning('端口号必须为数字');
          return;
        }
        
        if (!this.formData.username) {
          this.$message.warning('请填写用户名');
          return;
        }
        
        if (!this.formData.database) {
          this.$message.warning('请填写数据库名称');
          return;
        }
      } else {
        // SQLite只需验证文件路径
        if (!this.formData.database) {
          this.$message.warning('请填写数据库文件路径');
          return;
        }
      }

      // 构建提交数据，直接使用表单中的连接参数字段
      const data = {
        name: this.formData.name,
        type: this.formData.type,
        description: this.formData.description || '',
        host: this.formData.host,
        port: this.formData.port,
        username: this.formData.username,
        password: this.formData.password || '',
        database: this.formData.database,
        ssl_mode: this.formData.ssl_mode || 'disable',
        is_active: this.formData.is_active !== false
      };

      this.loading = true
      try {
        let response
        if (this.isEdit) {
          response = await datasourceService.updateDatasource(this.formData.id, data)
        } else {
          response = await datasourceService.createDatasource(data)
        }
        
        if (response.success) {
          this.$message.success(response.message || (this.isEdit ? '数据源更新成功' : '数据源创建成功'))
          this.cancelForm()
          this.fetchDatasources()
        } else {
          this.$message.error(response.error?.message || '操作失败')
        }
      } catch (error) {
        console.error('提交表单异常:', error)
        this.$message.error('操作失败，请稍后再试')
      } finally {
        this.loading = false
      }
    },
    
    cancelForm() {
      this.showCreateForm = false
      this.isEdit = false
      this.resetForm()
    },
    
    resetForm() {
      this.formData = {
        id: null,
        name: '',
        type: 'mysql',
        host: 'localhost',
        port: '3306',
        username: '',
        password: '',
        database: '',
        ssl_mode: 'disable',
        description: '',
        is_active: true,
        created_at: '',
        updated_at: ''
      }
    },
    
    async deleteDatasource(id) {
      if (confirm('确定要删除这个数据源吗？')) {
        this.loading = true
        try {
          const response = await datasourceService.deleteDatasource(id)
          if (response.success) {
            this.$message.success(response.message || '数据源删除成功')
            this.fetchDatasources()
          } else {
            this.$message.error(response.error?.message || '删除失败')
          }
        } catch (error) {
          console.error('删除数据源异常:', error)
          this.$message.error('删除失败，请稍后再试')
        } finally {
          this.loading = false
        }
      }
    },
    
    async testFormConnection() {
      // 验证必填字段
      if (!this.formData.type) {
        this.$message.warning('请选择数据源类型');
        return;
      }
      
      // 根据数据源类型验证连接参数
      if (this.formData.type !== 'sqlite') {
        // 非SQLite需要验证的字段
        if (!this.formData.host) {
          this.$message.warning('请填写主机地址');
          return;
        }
        
        if (!this.formData.port) {
          this.$message.warning('请填写端口号');
          return;
        } else if (isNaN(parseInt(this.formData.port))) {
          this.$message.warning('端口号必须为数字');
          return;
        }
        
        if (!this.formData.username) {
          this.$message.warning('请填写用户名');
          return;
        }
        
        if (!this.formData.database) {
          this.$message.warning('请填写数据库名称');
          return;
        }
      } else {
        // SQLite只需验证文件路径
        if (!this.formData.database) {
          this.$message.warning('请填写数据库文件路径');
          return;
        }
      }

      this.loading = true;
      try {
        // 直接使用表单中的连接参数字段
        const data = {
          type: this.formData.type,
          host: this.formData.host,
          port: this.formData.port,
          username: this.formData.username,
          password: this.formData.password || '',
          database: this.formData.database,
          ssl_mode: this.formData.ssl_mode || 'disable'
        };

        const response = await datasourceService.testConnection(data)
        if (response.success) {
          this.$message.success(response.message || '连接测试成功')
        } else {
          this.$message.error(response.error?.message || '连接测试失败')
        }
      } catch (error) {
        console.error('测试连接异常:', error)
        this.$message.error('连接测试失败，请稍后再试')
      } finally {
        this.loading = false
      }
    },

    async testConnection(id) {
      this.loading = true
      try {
        // 查找对应的数据源
        const datasource = this.datasources.find(ds => ds.id === id);
        if (!datasource) {
          this.$message.warning('未找到指定的数据源');
          return;
        }

        // 解析connection_url获取连接参数
        let connectionParams = {};
        try {
          if (datasource.connection_url && datasource.connection_url.trim() !== '') {
            // 尝试解析JSON格式的connection_url
            connectionParams = JSON.parse(datasource.connection_url);
          }
        } catch (e) {
          console.error('解析连接参数失败:', e);
        }

        // 使用解析出的连接参数
        const data = {
          type: datasource.type,
          host: connectionParams.host || 'localhost',
          port: connectionParams.port || (datasource.type === 'mysql' ? '3306' : datasource.type === 'postgres' ? '5432' : ''),
          username: connectionParams.username || '',
          password: connectionParams.password || '',
          database: connectionParams.database || '',
          ssl_mode: connectionParams.ssl_mode || 'disable'
        };

        const response = await datasourceService.testConnection(data)
        if (response.success) {
          this.$message.success(response.message || '连接测试成功')
        } else {
          this.$message.error(response.error?.message || '连接测试失败')
        }
      } catch (error) {
        console.error('测试连接异常:', error)
        this.$message.error('连接测试失败，请稍后再试')
      } finally {
        this.loading = false
      }
    },
    
    formatDate(dateString) {
      if (!dateString) return ''
      const date = new Date(dateString)
      return date.toLocaleString('zh-CN')
    }
  }
}
</script>

<style>
/* 确保不与全局样式冲突的同时应用Bootstrap样式 */
.datasources-container {
  padding: 20px;
  width: 100%;
  box-sizing: border-box;
}

.datasources-container h1 {
  margin-bottom: 20px;
  color: #333;
  font-size: 1.75rem;
}

.actions {
  margin-bottom: 20px;
  display: flex;
  justify-content: flex-start;
}

/* 表格样式增强 */
.datasources-list {
  width: 100%;
}

.datasource-name-link {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  color: inherit;
  text-decoration: none;
  transition: color 0.2s ease;
}

.datasource-name-link:hover {
  color: #007bff;
}

.view-icon {
  font-size: 0.8rem;
  opacity: 0;
  transition: opacity 0.2s ease;
}

.datasource-name-link:hover .view-icon {
  opacity: 1;
}

.table {
  width: 100%;
  margin-bottom: 1rem;
  background-color: transparent;
}

.table th, .table td {
  padding: 0.75rem;
  vertical-align: top;
  border-top: 1px solid #dee2e6;
}

.table thead th {
  vertical-align: bottom;
  border-bottom: 2px solid #dee2e6;
  background-color: #f8f9fa;
  font-weight: 600;
}

.table-striped tbody tr:nth-of-type(odd) {
  background-color: rgba(0, 0, 0, 0.05);
}

/* 表单样式增强 */
.datasource-form {
  max-width: 600px;
  margin: 0 auto;
  padding: 20px;
  background: #ffffff;
  border: 1px solid #e9ecef;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.datasource-form h2 {
  margin-bottom: 20px;
  color: #333;
  font-size: 1.5rem;
}

.form-group {
  margin-bottom: 20px;
}

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
  font-weight: 500;
  color: #495057;
}

.form-control {
  display: block;
  width: 100%;
  padding: 0.375rem 0.75rem;
  font-size: 1rem;
  line-height: 1.5;
  color: #495057;
  background-color: #fff;
  background-clip: padding-box;
  border: 1px solid #ced4da;
  border-radius: 0.25rem;
  transition: border-color 0.15s ease-in-out, box-shadow 0.15s ease-in-out;
}

.form-control:focus {
  color: #495057;
  background-color: #fff;
  border-color: #80bdff;
  outline: 0;
  box-shadow: 0 0 0 0.2rem rgba(0, 123, 255, 0.25);
}

/* 按钮样式 */
.btn {
  display: inline-block;
  font-weight: 400;
  text-align: center;
  white-space: nowrap;
  vertical-align: middle;
  user-select: none;
  border: 1px solid transparent;
  padding: 0.375rem 0.75rem;
  font-size: 1rem;
  line-height: 1.5;
  border-radius: 0.25rem;
  transition: color 0.15s ease-in-out, background-color 0.15s ease-in-out, border-color 0.15s ease-in-out, box-shadow 0.15s ease-in-out;
  cursor: pointer;
}

.btn-primary {
  color: #fff;
  background-color: #007bff;
  border-color: #007bff;
}

.btn-primary:hover {
  color: #fff;
  background-color: #0069d9;
  border-color: #0062cc;
}

.btn-secondary {
  color: #fff;
  background-color: #6c757d;
  border-color: #6c757d;
}

.btn-secondary:hover {
  color: #fff;
  background-color: #5a6268;
  border-color: #545b62;
}

.btn-info {
  color: #fff;
  background-color: #17a2b8;
  border-color: #17a2b8;
}

.btn-info:hover {
  color: #fff;
  background-color: #138496;
  border-color: #117a8b;
}

.btn-danger {
  color: #fff;
  background-color: #dc3545;
  border-color: #dc3545;
}

.btn-danger:hover {
  color: #fff;
  background-color: #c82333;
  border-color: #bd2130;
}

.btn-sm {
  padding: 0.25rem 0.5rem;
  font-size: 0.875rem;
  line-height: 1.5;
  border-radius: 0.2rem;
  margin-right: 5px;
}

/* 操作按钮组 */
td .btn {
  margin-right: 5px;
  margin-bottom: 5px;
}

.form-actions {
  margin-top: 20px;
  display: flex;
  gap: 10px;
}

/* 徽章样式 */
.badge {
  display: inline-block;
  padding: 0.25em 0.4em;
  font-size: 75%;
  font-weight: 700;
  line-height: 1;
  text-align: center;
  white-space: nowrap;
  vertical-align: baseline;
  border-radius: 0.25rem;
}

.badge-success {
  color: #fff;
  background-color: #28a745;
}

.badge-warning {
  color: #212529;
  background-color: #ffc107;
}

/* 无数据提示 */
.no-data {
  text-align: center;
  padding: 40px;
  color: #666;
  background-color: #f8f9fa;
  border-radius: 4px;
  margin-top: 20px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .datasources-container {
    padding: 10px;
  }
  
  .datasource-form {
    padding: 15px;
  }
  
  .table {
    font-size: 0.875rem;
  }
  
  .table th, .table td {
    padding: 0.5rem;
  }
  
  .actions {
    flex-direction: column;
    gap: 10px;
  }
  
  .btn-sm {
    margin-bottom: 5px;
  }
}
</style>