<template>
  <div class="charts-container">
    <div class="charts-header">
      <h2>图表管理</h2>
      <el-button type="primary" @click="goToCreateChart">创建图表</el-button>
    </div>
    
    <div class="charts-search">
      <el-input
        v-model="searchQuery"
        placeholder="搜索图表标题或描述"
        prefix-icon="el-icon-search"
        clearable
        @clear="handleSearch"
        @input="handleSearch"
      ></el-input>
    </div>
    
    <div class="charts-grid">
      <div
        v-for="chart in chartList"
        :key="chart.id"
        class="chart-card"
        @click="goToEditChart(chart.id)"
      >
        <div class="chart-card-header">
          <h3 class="chart-title">{{ chart.title }}</h3>
          <div class="chart-actions">
            <el-tooltip content="编辑">
              <el-button
                type="text"
                icon="el-icon-edit"
                @click.stop="goToEditChart(chart.id)"
              ></el-button>
            </el-tooltip>
            <el-tooltip content="删除">
              <el-button
                type="text"
                icon="el-icon-delete"
                @click.stop="confirmDeleteChart(chart.id)"
                :disabled="chart.created_by !== currentUser?.id"
              ></el-button>
            </el-tooltip>
          </div>
        </div>
        <div class="chart-card-body">
          <p class="chart-description">{{ chart.description || '暂无描述' }}</p>
          <div class="chart-meta">
            <span class="chart-type">{{ getChartTypeName(chart.type) }}</span>
            <span class="chart-owner" v-if="chart.created_by !== currentUser?.id">
              公开图表
            </span>
          </div>
          <div class="chart-time">{{ formatDate(chart.updated_at) }}</div>
        </div>
      </div>
    </div>
    
    <div v-if="chartList.length === 0" class="empty-state">
      <el-empty description="暂无图表数据"></el-empty>
    </div>
  </div>
</template>

<script>
import { getChartList, deleteChart } from '@/api/chart'
import { useUserStore } from '@/store/user'

export default {
  name: 'Charts',
  data() {
    return {
      chartList: [],
      searchQuery: '',
      page: 1,
      pageSize: 12,
      total: 0,
      loading: false,
      userStore: useUserStore()
    }
  },
  computed: {
    currentUser() {
      return this.userStore.user
    }
  },
  created() {
    this.fetchCharts()
  },
  methods: {
    /**
     * 获取图表列表
     */
    async fetchCharts() {
      this.loading = true
      try {
        const response = await getChartList({
          page: this.page,
          page_size: this.pageSize,
          search: this.searchQuery
        })
        this.chartList = response.data
        this.total = response.meta.total
      } catch (error) {
        this.$message.error('获取图表列表失败')
        console.error('Failed to fetch charts:', error)
      } finally {
        this.loading = false
      }
    },
    
    /**
     * 搜索图表
     */
    handleSearch() {
      this.page = 1
      this.fetchCharts()
    },
    
    /**
     * 跳转到创建图表页面
     */
    goToCreateChart() {
      this.$router.push('/chart/create')
    },
    
    /**
     * 跳转到编辑图表页面
     */
    goToEditChart(chartId) {
      this.$router.push(`/chart/edit/${chartId}`)
    },
    
    /**
     * 确认删除图表
     */
    confirmDeleteChart(chartId) {
      this.$confirm('确定要删除此图表吗？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(async () => {
        try {
          await deleteChart(chartId)
          this.$message.success('图表删除成功')
          this.fetchCharts()
        } catch (error) {
          this.$message.error('图表删除失败')
          console.error('Failed to delete chart:', error)
        }
      }).catch(() => {
        // 用户取消删除
      })
    },
    
    /**
     * 获取图表类型名称
     */
    getChartTypeName(type) {
      const typeMap = {
        bar: '柱状图',
        line: '折线图',
        pie: '饼图',
        table: '表格',
        scatter: '散点图',
        heatmap: '热力图',
        pivot: '透视表',
        map: '地图'
      }
      return typeMap[type] || type
    },
    
    /**
     * 格式化日期
     */
    formatDate(dateString) {
      if (!dateString) return ''
      const date = new Date(dateString)
      return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')} ${String(date.getHours()).padStart(2, '0')}:${String(date.getMinutes()).padStart(2, '0')}`
    }
  }
}
</script>

<style scoped>
.charts-container {
  padding: 20px;
}

.charts-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.charts-header h2 {
  margin: 0;
  font-size: 24px;
  font-weight: 500;
}

.charts-search {
  margin-bottom: 20px;
}

.charts-search .el-input {
  max-width: 400px;
}

.charts-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
  gap: 20px;
}

.chart-card {
  background: #fff;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  padding: 20px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.chart-card:hover {
  box-shadow: 0 4px 16px 0 rgba(0, 0, 0, 0.15);
  transform: translateY(-2px);
}

.chart-card-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 12px;
}

.chart-title {
  margin: 0;
  font-size: 18px;
  font-weight: 500;
  color: #303133;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.chart-actions .el-button {
  margin-left: 8px;
}

.chart-description {
  margin: 0 0 12px 0;
  font-size: 14px;
  color: #606266;
  line-height: 1.5;
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
}

.chart-meta {
  display: flex;
  gap: 12px;
  margin-bottom: 8px;
}

.chart-type {
  font-size: 12px;
  color: #909399;
  background: #f2f6fc;
  padding: 2px 8px;
  border-radius: 4px;
}

.chart-owner {
  font-size: 12px;
  color: #409eff;
}

.chart-time {
  font-size: 12px;
  color: #909399;
}

.empty-state {
  margin-top: 60px;
}
</style>