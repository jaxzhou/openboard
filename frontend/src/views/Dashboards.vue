<template>
  <div class="dashboard-container">
    <div class="dashboard-header">
      <h1>仪表板管理</h1>
      <el-button type="primary" @click="handleCreateDashboard">
        <i class="el-icon-plus"></i> 创建仪表板
      </el-button>
    </div>

    <div class="dashboard-toolbar">
      <el-input
        v-model="searchKeyword"
        placeholder="搜索仪表板"
        prefix-icon="el-icon-search"
        clearable
        @input="handleSearch"
        style="width: 300px;"
      />
    </div>

    <div class="dashboard-list">
      <div v-if="dashboards.length === 0" class="empty-state">
        <el-empty description="暂无仪表板" />
      </div>
      <el-card
        v-for="dashboard in dashboards"
        :key="dashboard.id"
        class="dashboard-card"
      >
        <div class="dashboard-card-header">
          <h3 @click="handleEditDashboard(dashboard.id)">
            {{ dashboard.title }}
          </h3>
          <div class="dashboard-card-actions">
            <el-button size="mini" @click="handleDuplicateDashboard(dashboard)">
              复制
            </el-button>
            <el-button size="mini" type="danger" @click="handleDeleteDashboard(dashboard)">
              删除
            </el-button>
          </div>
        </div>
        <div class="dashboard-card-body">
          <p class="dashboard-description">{{ dashboard.description || '暂无描述' }}</p>
          <div class="dashboard-meta">
            <span class="meta-item">
              <i class="el-icon-user"></i> {{ dashboard.creator_name }}
            </span>
            <span class="meta-item">
              <i class="el-icon-time"></i> {{ formatDate(dashboard.created_at) }}
            </span>
            <span class="meta-item">
              <i class="el-icon-s-tools"></i> {{ dashboard.widget_count }} 个部件
            </span>
            <el-tag v-if="dashboard.is_public" size="small" type="success">
              公开
            </el-tag>
          </div>
        </div>
        <div class="dashboard-card-footer">
          <el-button type="primary" size="small" @click="handleViewDashboard(dashboard.id)">
            查看
          </el-button>
          <el-button size="small" @click="handleEditDashboard(dashboard.id)">
            编辑
          </el-button>
        </div>
      </el-card>
    </div>

    <div class="pagination-container">
      <el-pagination
        v-model:current-page="pagination.currentPage"
        v-model:page-size="pagination.pageSize"
        :page-sizes="[10, 20, 50]"
        layout="total, sizes, prev, pager, next, jumper"
        :total="pagination.total"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      />
    </div>

    <!-- 创建仪表板对话框 -->
    <el-dialog
      v-model="createDialogVisible"
      title="创建仪表板"
      width="500px"
    >
      <el-form
        ref="createFormRef"
        :model="createForm"
        :rules="createFormRules"
        label-width="80px"
      >
        <el-form-item label="标题" prop="title">
          <el-input
            v-model="createForm.title"
            placeholder="请输入仪表板标题"
            maxlength="100"
          />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input
            v-model="createForm.description"
            type="textarea"
            placeholder="请输入仪表板描述"
            rows="3"
            maxlength="500"
          />
        </el-form-item>
        <el-form-item label="公开设置">
          <el-switch
            v-model="createForm.is_public"
            active-text="公开"
            inactive-text="私有"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="createDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitCreateForm">创建</el-button>
        </span>
      </template>
    </el-dialog>

    <!-- 复制仪表板对话框 -->
    <el-dialog
      v-model="duplicateDialogVisible"
      title="复制仪表板"
      width="400px"
    >
      <el-form
        ref="duplicateFormRef"
        :model="duplicateForm"
        :rules="duplicateFormRules"
        label-width="80px"
      >
        <el-form-item label="新标题" prop="title">
          <el-input
            v-model="duplicateForm.title"
            placeholder="请输入新的仪表板标题"
            maxlength="100"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="duplicateDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitDuplicateForm">复制</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import { 
  getDashboardList, 
  createDashboard, 
  deleteDashboard, 
  duplicateDashboard 
} from '@/api/dashboard';

export default {
  name: 'Dashboards',
  data() {
    return {
      dashboards: [],
      searchKeyword: '',
      pagination: {
        currentPage: 1,
        pageSize: 10,
        total: 0
      },
      createDialogVisible: false,
      createForm: {
        title: '',
        description: '',
        is_public: false
      },
      createFormRules: {
        title: [
          { required: true, message: '请输入仪表板标题', trigger: 'blur' },
          { min: 1, max: 100, message: '标题长度在 1 到 100 个字符', trigger: 'blur' }
        ]
      },
      duplicateDialogVisible: false,
      duplicateForm: {
        title: ''
      },
      duplicateFormRules: {
        title: [
          { required: true, message: '请输入新的仪表板标题', trigger: 'blur' },
          { min: 1, max: 100, message: '标题长度在 1 到 100 个字符', trigger: 'blur' }
        ]
      },
      currentDuplicateId: null
    };
  },
  mounted() {
    this.loadDashboards();
  },
  methods: {
    // 加载仪表板列表
    loadDashboards() {
      getDashboardList({
        page: this.pagination.currentPage,
        pageSize: this.pagination.pageSize,
        search: this.searchKeyword
      })
        .then(response => {
          this.dashboards = response.data || [];
          this.pagination.total = response.total || 0;
        })
        .catch(error => {
          console.error('加载仪表板列表失败:', error);
          this.$message.error('加载仪表板列表失败');
        });
    },

    // 处理搜索
    handleSearch() {
      this.pagination.currentPage = 1;
      this.loadDashboards();
    },

    // 处理分页大小变化
    handleSizeChange(size) {
      this.pagination.pageSize = size;
      this.loadDashboards();
    },

    // 处理页码变化
    handleCurrentChange(current) {
      this.pagination.currentPage = current;
      this.loadDashboards();
    },

    // 打开创建仪表板对话框
    handleCreateDashboard() {
      this.createForm = {
        title: '',
        description: '',
        is_public: false
      };
      this.createDialogVisible = true;
    },

    // 提交创建表单
    submitCreateForm() {
      this.$refs.createFormRef.validate(valid => {
        if (valid) {
          createDashboard(this.createForm)
            .then(() => {
              this.$message.success('仪表板创建成功');
              this.createDialogVisible = false;
              this.loadDashboards();
            })
            .catch(error => {
              console.error('创建仪表板失败:', error);
              this.$message.error('创建仪表板失败');
            });
        }
      });
    },

    // 编辑仪表板
    handleEditDashboard(id) {
      this.$router.push(`/dashboard/edit/${id}`);
    },

    // 查看仪表板
    handleViewDashboard(id) {
      this.$router.push(`/dashboard/view/${id}`);
    },

    // 打开复制仪表板对话框
    handleDuplicateDashboard(dashboard) {
      this.currentDuplicateId = dashboard.id;
      this.duplicateForm.title = `${dashboard.title} (复制)`;
      this.duplicateDialogVisible = true;
    },

    // 提交复制表单
    submitDuplicateForm() {
      this.$refs.duplicateFormRef.validate(valid => {
        if (valid && this.currentDuplicateId) {
          duplicateDashboard(this.currentDuplicateId, this.duplicateForm.title)
            .then(() => {
              this.$message.success('仪表板复制成功');
              this.duplicateDialogVisible = false;
              this.loadDashboards();
            })
            .catch(error => {
              console.error('复制仪表板失败:', error);
              this.$message.error('复制仪表板失败');
            });
        }
      });
    },

    // 删除仪表板
    handleDeleteDashboard(dashboard) {
      this.$confirm(`确定要删除仪表板「${dashboard.title}」吗？`, '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      })
        .then(() => {
          return deleteDashboard(dashboard.id);
        })
        .then(() => {
          this.$message.success('仪表板删除成功');
          this.loadDashboards();
        })
        .catch(() => {
          // 取消删除或出错时不执行任何操作
        });
    },

    // 格式化日期
    formatDate(dateString) {
      if (!dateString) return '';
      const date = new Date(dateString);
      return date.toLocaleString('zh-CN');
    }
  }
};
</script>

<style scoped>
.dashboard-container {
  padding: 20px;
}

.dashboard-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.dashboard-header h1 {
  margin: 0;
  color: #303133;
}

.dashboard-toolbar {
  margin-bottom: 20px;
}

.dashboard-list {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
  gap: 20px;
  margin-bottom: 20px;
}

.dashboard-card {
  height: 100%;
  transition: all 0.3s ease;
}

.dashboard-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 6px 12px rgba(0, 0, 0, 0.1);
}

.dashboard-card-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 10px;
}

.dashboard-card-header h3 {
  margin: 0;
  cursor: pointer;
  color: #303133;
  font-size: 18px;
  font-weight: 500;
  transition: color 0.3s;
}

.dashboard-card-header h3:hover {
  color: #409eff;
}

.dashboard-description {
  color: #606266;
  margin-bottom: 15px;
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.dashboard-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  margin-bottom: 15px;
  color: #909399;
  font-size: 12px;
}

.meta-item {
  display: flex;
  align-items: center;
  gap: 4px;
}

.dashboard-card-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.pagination-container {
  margin-top: 30px;
  display: flex;
  justify-content: center;
}

.empty-state {
  grid-column: 1 / -1;
  padding: 60px 0;
}

@media (max-width: 768px) {
  .dashboard-list {
    grid-template-columns: 1fr;
  }

  .dashboard-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 15px;
  }

  .dashboard-toolbar {
    width: 100%;
  }

  .dashboard-toolbar .el-input {
    width: 100% !important;
  }
}
</style>