<template>
  <div class="dashboard-view-container">
    <!-- 页面标题栏 -->
    <div class="dashboard-view-header">
      <div class="header-left">
        <el-breadcrumb separator="/">
          <el-breadcrumb-item><a href="#/dashboards">仪表板列表</a></el-breadcrumb-item>
          <el-breadcrumb-item>{{ dashboardData.title }}</el-breadcrumb-item>
        </el-breadcrumb>
      </div>
      <div class="header-right">
        <el-button @click="handleEdit" v-if="isOwner">
          <i class="el-icon-edit"></i> 编辑
        </el-button>
        <el-button @click="handleRefresh">
          <i class="el-icon-refresh"></i> 刷新
        </el-button>
        <el-button @click="handleBack">
          <i class="el-icon-arrow-left"></i> 返回
        </el-button>
      </div>
    </div>

    <!-- 仪表板信息 -->
    <div class="dashboard-info-section">
      <h1 class="dashboard-title">{{ dashboardData.title }}</h1>
      <p class="dashboard-description" v-if="dashboardData.description">
        {{ dashboardData.description }}
      </p>
      <div class="dashboard-meta">
        <span class="meta-item">
          <i class="el-icon-user"></i> 由 {{ dashboardData.creator_name }} 创建
        </span>
        <span class="meta-item">
          <i class="el-icon-time"></i> 更新于 {{ formatDate(dashboardData.updated_at) }}
        </span>
        <el-tag v-if="dashboardData.is_public" size="small" type="success">
          公开仪表板
        </el-tag>
      </div>
    </div>

    <!-- 仪表板加载状态 -->
    <div class="dashboard-grid-container" v-if="isLoading">
      <el-skeleton :rows="6" animated />
    </div>

    <!-- 仪表板内容 -->
    <div v-else class="dashboard-grid-container">
      <div
        v-for="widget in dashboardData.widgets"
        :key="widget.id"
        class="dashboard-widget"
        :style="getWidgetStyle(widget)"
        @click="handleWidgetClick(widget)"
      >
        <div class="widget-header">
          <h3 class="widget-title">{{ widget.title }}</h3>
        </div>
        <div class="widget-content">
          <div v-if="widget.loading" class="widget-loading">
            <el-skeleton :rows="3" animated />
          </div>
          <div v-else-if="widget.chart_data" class="chart-container">
            <!-- 图表渲染区域 -->
            <div v-if="isChartLoaded" class="chart-placeholder">
              图表数据已加载: {{ widget.chart_id }}
            </div>
            <div v-else class="chart-empty">
              <el-empty description="暂无图表数据" />
            </div>
          </div>
          <div v-else class="no-chart">
            <el-empty description="未关联图表" />
          </div>
        </div>
      </div>

      <!-- 空仪表板提示 -->
      <div v-if="dashboardData.widgets && dashboardData.widgets.length === 0" class="empty-dashboard">
        <el-empty description="仪表板为空" />
      </div>
    </div>
  </div>
</template>

<script>
import { getDashboardDetail } from '../api/dashboard';
import { getChartData } from '@/api/chart';

export default {
  name: 'DashboardView',
  data() {
    return {
      dashboardId: null,
      isLoading: true,
      isChartLoaded: false,
      isOwner: false,
      dashboardData: {
        id: null,
        title: '加载中...',
        description: '',
        is_public: false,
        widgets: [],
        creator_name: '',
        updated_at: ''
      }
    };
  },
  computed: {
    // 获取当前用户ID，用于判断是否为仪表板所有者
    currentUserId() {
      // 实际项目中应该从用户状态管理中获取
      return localStorage.getItem('user_id');
    }
  },
  watch: {
    $route: {
      handler(newRoute) {
        this.loadDashboardData();
      },
      immediate: true
    }
  },
  mounted() {
    this.loadDashboardData();
  },
  methods: {
    // 加载仪表板数据
    loadDashboardData() {
      this.dashboardId = this.$route.params.id;
      if (!this.dashboardId) {
        this.$router.push('/dashboards');
        return;
      }

      this.isLoading = true;
      
      getDashboardDetail(this.dashboardId)
        .then(response => {
          this.dashboardData = response;
          
          // 确保widgets数组存在
          if (!this.dashboardData.widgets) {
            this.dashboardData.widgets = [];
          }
          
          // 判断当前用户是否为仪表板所有者
          this.isOwner = this.dashboardData.creator_id === this.currentUserId;
          
          // 加载每个部件的图表数据
          this.loadWidgetChartData();
        })
        .catch(error => {
          console.error('加载仪表板失败:', error);
          this.$message.error('加载仪表板失败');
          this.$router.push('/dashboards');
        })
        .finally(() => {
          this.isLoading = false;
        });
    },

    // 加载部件图表数据
    loadWidgetChartData() {
      // 标记所有部件为加载中
      this.dashboardData.widgets.forEach(widget => {
        widget.loading = true;
      });

      // 实际调用API获取图表数据
      const promises = this.dashboardData.widgets.map(widget => {
        if (widget.chart_id) {
          return getChartData(widget.chart_id)
            .then(response => {
              widget.chart_data = response;
              widget.loading = false;
              return widget;
            })
            .catch(error => {
              console.error(`加载图表数据失败 (${widget.chart_id}):`, error);
              widget.loading = false;
              return widget;
            });
        } else {
          widget.loading = false;
          return Promise.resolve(widget);
        }
      });

      Promise.all(promises)
        .then(() => {
          this.isChartLoaded = true;
        })
        .catch(error => {
          console.error('加载图表数据失败:', error);
        });
    },

    // 获取部件样式
    getWidgetStyle(widget) {
      const position = widget.position || {};
      return {
        gridRowStart: position.row || 1,
        gridColumnStart: position.col || 1,
        gridColumnEnd: `span ${position.width || 4}`,
        gridRowEnd: `span ${position.height || 3}`
      };
    },

    // 点击部件
    handleWidgetClick(widget) {
      if (widget.chart_id && this.isOwner) {
        // 如果是所有者，点击跳转到图表编辑页面
        this.$router.push(`/chart/edit/${widget.chart_id}`);
      } else if (widget.chart_id) {
        // 如果不是所有者，点击跳转到图表查看页面
        this.$router.push(`/chart/view/${widget.chart_id}`);
      }
    },

    // 刷新数据
    handleRefresh() {
      this.isChartLoaded = false;
      this.loadWidgetChartData();
      this.$message.success('数据已刷新');
    },

    // 编辑仪表板
    handleEdit() {
      this.$router.push(`/dashboard/edit/${this.dashboardId}`);
    },

    // 返回仪表板列表
    handleBack() {
      this.$router.push('/dashboards');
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
.dashboard-view-container {
  padding: 20px;
  max-width: 1400px;
  margin: 0 auto;
}

.dashboard-view-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding-bottom: 15px;
  border-bottom: 1px solid #ebeef5;
}

.header-left .el-breadcrumb {
  font-size: 14px;
}

.header-left .el-breadcrumb__inner {
  color: #606266;
}

.header-left .el-breadcrumb__inner.is-link {
  color: #409eff;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 10px;
}

.dashboard-info-section {
  margin-bottom: 30px;
}

.dashboard-title {
  margin: 0 0 10px 0;
  font-size: 28px;
  font-weight: 600;
  color: #303133;
}

.dashboard-description {
  margin: 0 0 15px 0;
  font-size: 14px;
  line-height: 1.6;
  color: #606266;
}

.dashboard-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 15px;
  color: #909399;
  font-size: 13px;
}

.meta-item {
  display: flex;
  align-items: center;
  gap: 5px;
}

.dashboard-grid-container {
  display: grid;
  grid-template-columns: repeat(12, 1fr);
  grid-template-rows: repeat(auto-fill, minmax(100px, auto));
  gap: 20px;
  min-height: 600px;
  background-color: #f5f7fa;
  padding: 20px;
  border-radius: 4px;
}

.dashboard-widget {
  background-color: #fff;
  border-radius: 6px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  overflow: hidden;
  transition: all 0.3s ease;
  cursor: pointer;
}

.dashboard-widget:hover {
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
  transform: translateY(-2px);
}

.widget-header {
  padding: 16px 20px;
  border-bottom: 1px solid #f0f0f0;
  background-color: #fafafa;
}

.widget-title {
  margin: 0;
  font-size: 16px;
  font-weight: 500;
  color: #303133;
}

.widget-content {
  padding: 20px;
  min-height: 220px;
}

.widget-loading {
  width: 100%;
  height: 100%;
}

.chart-container {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.chart-placeholder,
.chart-empty,
.no-chart {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #909399;
  background-color: #f9f9f9;
  border-radius: 4px;
}

.empty-dashboard {
  grid-column: 1 / -1;
  padding: 80px 0;
}

@media (max-width: 1200px) {
  .dashboard-grid-container {
    grid-template-columns: repeat(6, 1fr);
  }
}

@media (max-width: 768px) {
  .dashboard-view-container {
    padding: 10px;
  }

  .dashboard-view-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 15px;
  }

  .header-right {
    width: 100%;
    justify-content: flex-start;
    flex-wrap: wrap;
  }

  .dashboard-grid-container {
    grid-template-columns: 1fr;
    padding: 15px;
    gap: 15px;
  }

  .dashboard-title {
    font-size: 24px;
  }

  .dashboard-meta {
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
  }

  .widget-content {
    min-height: 200px;
  }
}

@media (max-width: 480px) {
  .dashboard-title {
    font-size: 20px;
  }

  .dashboard-grid-container {
    padding: 10px;
  }

  .widget-header {
    padding: 12px 16px;
  }

  .widget-content {
    padding: 16px;
    min-height: 180px;
  }
}
</style>