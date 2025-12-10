<template>
  <div class="dashboard-edit-container">
    <!-- 页面标题栏 -->
    <div class="dashboard-edit-header">
      <div class="header-left">
        <el-breadcrumb separator="/">
          <el-breadcrumb-item><a href="#/dashboards">仪表板列表</a></el-breadcrumb-item>
          <el-breadcrumb-item :to="'/dashboard/view/' + dashboardId">{{ isEditMode ? '编辑仪表板' : '查看仪表板' }}</el-breadcrumb-item>
        </el-breadcrumb>
      </div>
      <div class="header-right">
        <el-switch
          v-model="dashboardData.is_public"
          active-text="公开"
          inactive-text="私有"
          :disabled="!isEditMode"
        />
        <el-button type="primary" @click="handleSave" :disabled="!isEditMode">
          <i class="el-icon-check"></i> 保存
        </el-button>
        <el-button @click="handleBack">
          <i class="el-icon-arrow-left"></i> 返回
        </el-button>
      </div>
    </div>

    <!-- 仪表板内容区域 -->
    <div v-if="isEditMode" class="dashboard-content-wrapper">
      <!-- 左侧图表列表 -->
      <div class="dashboard-sidebar chart-list-sidebar">
        <div class="sidebar-header">
          <h3>图表列表</h3>
          <el-input
            v-model="chartSearchKeyword"
            placeholder="搜索图表"
            clearable
            size="small"
            @input="handleChartSearch"
          >
            <template #prepend>
              <i class="el-icon-search"></i>
            </template>
          </el-input>
        </div>
        
        <div class="chart-list-container">
          <div v-if="chartSearchLoading" class="chart-list-loading">
            <el-skeleton :rows="4" animated />
          </div>
          <div v-else-if="filteredCharts.length === 0" class="chart-list-empty">
            <el-empty description="暂无创建的图表" />
          </div>
          <div v-else class="chart-list">
            <div
              v-for="chart in filteredCharts"
              :key="chart.id"
              class="chart-item"
              draggable="true"
              @dragstart="handleDragStart($event, chart)"
              @click="handleSelectChart(chart)"
            >
              <div class="chart-item-preview">
                <i :class="getChartTypeIcon(chart.type)"></i>
              </div>
              <div class="chart-item-info">
                <div class="chart-item-title">{{ chart.title }}</div>
                <div class="chart-item-type">{{ chart.type }}</div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 中间仪表盘布局区域 -->
      <div class="dashboard-main">
        <!-- 仪表板信息编辑 -->
        <div class="dashboard-info-section">
          <el-input
            v-model="dashboardData.title"
            placeholder="仪表板标题"
            class="dashboard-title-input"
            @input="updateTitle"
          />
          <el-input
            v-model="dashboardData.description"
            type="textarea"
            placeholder="仪表板描述"
            class="dashboard-description-input"
            @input="updateDescription"
          />
        </div>

        <!-- 仪表板工具栏 -->
        <div class="dashboard-toolbar">
          <el-button @click="handleRefresh">
            <i class="el-icon-refresh"></i> 刷新数据
          </el-button>
          <el-button @click="handleAutoLayout">
            <i class="el-icon-s-operation"></i> 自动布局
          </el-button>
          <el-button @click="handleDuplicate">
            <i class="el-icon-copy-document"></i> 复制仪表板
          </el-button>
          <el-button type="danger" @click="handleDelete">
            <i class="el-icon-delete"></i> 删除仪表板
          </el-button>
        </div>

        <!-- 仪表板布局区域 -->
        <div class="dashboard-grid-container" v-if="isLoading">
          <el-skeleton :rows="6" animated />
        </div>

        <GridLayout
          v-else
          class="dashboard-grid-container"
          :layout="layoutWidgets"
          :col-num="12"
          :row-height="100"
          :is-draggable="true"
          :is-resizable="true"
          :is-mirrored="false"
          :margin="[10, 10]"
          :use-css-transforms="true"
          @dragover.prevent="handleDragOver"
          @drop.prevent="handleDrop"
          @layout-updated="onLayoutUpdated"
        >
          <GridItem
            v-for="widget in [...dashboardData.widgets, ...tempWidgets]"
            :key="widget.id"
            :x="widget.x"
            :y="widget.y"
            :w="widget.w"
            :h="widget.h"
            :i="widget.i"
            :is-draggable="true"
            :is-resizable="true"
            :resize-handles="['se', 'sw', 'ne', 'nw']"
          >
            <div
              class="dashboard-widget"
              :class="{ 'temp-widget': widget.is_temp }"
              @click="handleWidgetClick(widget)"
            >
              <div class="widget-header">
                <h3 class="widget-title">{{ widget.title }}</h3>
                <div class="widget-actions">
                  <el-button size="small" circle icon="el-icon-edit" @click.stop="handleEditWidget(widget)"></el-button>
                  <el-button size="small" type="danger" circle icon="el-icon-delete" @click.stop="handleRemoveWidget(widget)"></el-button>
                </div>
              </div>
              <div class="widget-content">
                <div v-if="widget.chart_id" class="chart-container">
                  <!-- 这里将渲染图表组件，实际实现需要集成图表库 -->
                  <div v-if="widget.loading" class="chart-loading">
                    <el-skeleton :rows="3" animated />
                  </div>
                  <div v-else-if="widget.chart_data">
                    <!-- 图表渲染区域 -->
                    <div class="chart-placeholder">
                      图表数据已加载: {{ widget.chart_id }}
                    </div>
                  </div>
                  <div v-else class="chart-empty">
                    <el-empty description="暂无图表数据" />
                  </div>
                </div>
                <div v-else-if="widget.is_temp && widget.chart" class="chart-container">
                  <!-- 临时部件的预览 -->
                  <div class="chart-preview">
                    <div class="chart-type-icon">{{ getChartTypeIcon(widget.chart.type) }}</div>
                    <div class="chart-title">{{ widget.chart.title }}</div>
                    <div class="chart-type">{{ widget.chart.type }}</div>
                  </div>
                </div>
                <div v-else class="no-chart">
                  <el-empty description="未关联图表" />
                </div>
              </div>
            </div>
          </GridItem>
        </GridLayout>
      </div>

      <!-- 右侧属性面板 -->
      <div class="dashboard-sidebar property-sidebar">
        <div class="sidebar-header">
          <h3>{{ selectedWidget ? '部件属性' : '仪表板属性' }}</h3>
        </div>
        
        <div class="property-panel">
          <!-- 仪表板属性 -->
          <div v-if="!selectedWidget" class="property-section">
            <el-form :model="dashboardData" label-width="80px" size="small">
              <el-form-item label="标题">
                <el-input v-model="dashboardData.title" placeholder="仪表板标题" @input="updateTitle" />
              </el-form-item>
              <el-form-item label="描述">
                <el-input
                  v-model="dashboardData.description"
                  type="textarea"
                  placeholder="仪表板描述"
                  :rows="3"
                  @input="updateDescription"
                />
              </el-form-item>
              <el-form-item label="公开状态">
                <el-switch v-model="dashboardData.is_public" active-text="公开" inactive-text="私有" />
              </el-form-item>
              <el-form-item label="布局设置">
                <el-button type="primary" size="small" @click="handleAutoLayout">自动布局</el-button>
              </el-form-item>
            </el-form>
          </div>
          
          <!-- 部件属性 -->
          <div v-else class="property-section">
            <el-form :model="selectedWidget" label-width="80px" size="small">
              <el-form-item label="标题">
                <el-input v-model="selectedWidget.title" placeholder="部件标题" @input="updateSelectedWidget" />
              </el-form-item>
              <el-form-item label="位置">
                <el-row :gutter="10">
                  <el-col :span="12">
                    <el-form-item label="行" size="small">
                      <el-input-number
                        v-model="selectedWidget.position.row"
                        :min="1"
                        :max="10"
                        size="small"
                        @change="updateSelectedWidget"
                      />
                    </el-form-item>
                  </el-col>
                  <el-col :span="12">
                    <el-form-item label="列" size="small">
                      <el-input-number
                        v-model="selectedWidget.position.col"
                        :min="1"
                        :max="12"
                        size="small"
                        @change="updateSelectedWidget"
                      />
                    </el-form-item>
                  </el-col>
                </el-row>
                <el-row :gutter="10">
                  <el-col :span="12">
                    <el-form-item label="宽度" size="small">
                      <el-input-number
                        v-model="selectedWidget.position.width"
                        :min="1"
                        :max="12"
                        size="small"
                        @change="updateSelectedWidget"
                      />
                    </el-form-item>
                  </el-col>
                  <el-col :span="12">
                    <el-form-item label="高度" size="small">
                      <el-input-number
                        v-model="selectedWidget.position.height"
                        :min="1"
                        :max="10"
                        size="small"
                        @change="updateSelectedWidget"
                      />
                    </el-form-item>
                  </el-col>
                </el-row>
              </el-form-item>
              <el-form-item>
                <el-button type="primary" size="small" @click="handleEditWidget(selectedWidget)">编辑部件</el-button>
                <el-button type="danger" size="small" @click="handleRemoveWidget(selectedWidget)">删除部件</el-button>
              </el-form-item>
            </el-form>
          </div>
        </div>
      </div>
    </div>
    
    <!-- 查看模式下的仪表板布局 -->
    <div v-else class="dashboard-view-container">
      <!-- 仪表板信息编辑 -->
      <div class="dashboard-info-section">
        <h2 class="dashboard-title">{{ dashboardData.title }}</h2>
        <p class="dashboard-description">{{ dashboardData.description }}</p>
      </div>

      <!-- 仪表板布局区域 -->
      <div class="dashboard-grid-container" v-if="isLoading">
        <el-skeleton :rows="6" animated />
      </div>

      <GridLayout
        v-else
        class="dashboard-grid-container"
        :layout="layoutWidgets"
        :col-num="12"
        :row-height="100"
        :is-draggable="false"
        :is-resizable="false"
        :is-mirrored="false"
        :margin="[10, 10]"
        :use-css-transforms="true"
      >
        <!-- 合并正式部件和临时部件 -->
        <GridItem
          v-for="widget in [...dashboardData.widgets, ...tempWidgets]"
          :key="widget.id"
          :x="widget.position.col - 1"
          :y="widget.position.row - 1"
          :w="widget.position.width"
          :h="widget.position.height"
          :i="widget.id"
        >
          <div class="dashboard-widget"
               :class="{ 'temp-widget': widget.is_temp }"
               @click="handleWidgetClick(widget)">
            <div class="widget-header">
              <h3 class="widget-title">{{ widget.title }}</h3>
            </div>
            <div class="widget-content">
              <div v-if="widget.chart_id" class="chart-container">
                <!-- 这里将渲染图表组件，实际实现需要集成图表库 -->
                <div v-if="widget.loading" class="chart-loading">
                  <el-skeleton :rows="3" animated />
                </div>
                <div v-else-if="widget.chart_data">
                  <!-- 图表渲染区域 -->
                  <div class="chart-placeholder">
                    图表数据已加载: {{ widget.chart_id }}
                  </div>
                </div>
                <div v-else-if="widget.is_temp && widget.chart">
                  <!-- 临时部件的预览 -->
                  <div class="chart-preview">
                    <div class="chart-type-icon">{{ getChartTypeIcon(widget.chart.type) }}</div>
                    <div class="chart-title">{{ widget.chart.title }}</div>
                    <div class="chart-type">{{ widget.chart.type }}</div>
                  </div>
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
        </GridItem>
      </GridLayout>
    </div>

    <!-- 添加图表对话框 -->
    <el-dialog
      v-model="widgetDialogVisible"
      title="添加图表"
      width="600px"
    >
      <el-form
        ref="widgetFormRef"
        :model="currentWidget"
        :rules="widgetFormRules"
        label-width="80px"
      >
        <el-form-item label="部件标题" prop="title">
          <el-input
            v-model="currentWidget.title"
            placeholder="请输入部件标题"
          />
        </el-form-item>
        <el-form-item label="选择图表" prop="chart_id">
          <el-select
            v-model="currentWidget.chart_id"
            placeholder="请选择图表"
            filterable
            remote
            reserve-keyword
            :remote-method="remoteSearchCharts"
            :loading="chartSearchLoading"
          >
            <el-option
              v-for="chart in availableCharts"
              :key="chart.id"
              :label="chart.title"
              :value="chart.id"
            >
              <span>{{ chart.title }}</span>
              <span class="chart-option-type">({{ chart.type }})</span>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="位置设置" prop="position">
          <div class="position-settings">
            <el-form-item label="行">
              <el-input-number
                v-model="currentWidget.position.row"
                :min="1"
                :max="10"
                size="small"
              />
            </el-form-item>
            <el-form-item label="列">
              <el-input-number
                v-model="currentWidget.position.col"
                :min="1"
                :max="12"
                size="small"
              />
            </el-form-item>
            <el-form-item label="宽度">
              <el-input-number
                v-model="currentWidget.position.width"
                :min="1"
                :max="12"
                size="small"
              />
            </el-form-item>
            <el-form-item label="高度">
              <el-input-number
                v-model="currentWidget.position.height"
                :min="1"
                :max="10"
                size="small"
              />
            </el-form-item>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="widgetDialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitWidgetForm">确定</el-button>
        </span>
      </template>
    </el-dialog>
  </div>
</template>

<script>
import { 
  getDashboardDetail, 
  updateDashboard, 
  deleteDashboard, 
  duplicateDashboard,
  addWidget, 
  updateWidget, 
  deleteWidget 
} from '../api/dashboard';
import { getChartList, getChartData } from '../api/chart';
import { GridLayout, GridItem } from 'vue-grid-layout';

export default {
    name: 'DashboardEdit',
    components: {
      GridLayout,
      GridItem
    },
  data() {
    return {
      dashboardId: null,
      isEditMode: false,
      isLoading: true,
      dashboardData: {
        id: null,
        title: '',
        description: '',
        is_public: false,
        widgets: [],
        layout: {}
      },
      widgetDialogVisible: false,
      currentWidget: {
        id: null,
        title: '',
        chart_id: null,
        position: {
          row: 1,
          col: 1,
          width: 4,
          height: 2
        }
      },
      widgetFormRules: {
        title: [
          { required: true, message: '请输入部件标题', trigger: 'blur' }
        ],
        chart_id: [
          { required: true, message: '请选择图表', trigger: 'change' }
        ]
      },
      chartSearchLoading: false,
      chartSearchKeyword: '',
      availableCharts: [],
      filteredCharts: [],
      selectedWidget: null,
      tempWidgets: [], // 临时部件数组，用于前端预览
      maxWidgets: 20
    };
  },
  computed: {
    // 基于路由判断当前是否为编辑模式
    routeMode() {
      return this.$route.path.includes('edit') ? 'edit' : 'view';
    },
    // 获取布局部件列表
    layoutWidgets() {
      return [...this.dashboardData.widgets, ...this.tempWidgets].map(widget => ({
        x: widget.position.col - 1,
        y: widget.position.row - 1,
        w: widget.position.width,
        h: widget.position.height,
        i: widget.id
      }));
    },
    // 网格容器样式
    gridContainerStyle() {
      // 从layout中获取列数和行数配置，默认为12列和自适应行高
      const columns = this.dashboardData.layout?.columns || 12;
      const rows = this.dashboardData.layout?.rows || 'auto-fill';
      const rowHeight = this.dashboardData.layout?.rowHeight || 100;
      
      // 计算网格模板列和行
      const gridTemplateColumns = `repeat(${columns}, 1fr)`;
      const gridTemplateRows = `repeat(${rows}, minmax(${rowHeight}px, auto))`;
      
      // 计算背景尺寸，确保最右侧和最底部的线条显示
      // 这里减去0.5px来确保最右侧竖线显示
      // 行高直接使用配置的rowHeight，不添加额外的20px，确保横线正确显示
      const backgroundSize = `calc((100% - 0.5px) / ${columns}) ${rowHeight}px`;
      
      return {
        gridTemplateColumns,
        gridTemplateRows,
        '--grid-background-size': backgroundSize
      };
    },
    // 过滤后的图表列表
    filteredCharts() {
      if (!this.chartSearchKeyword) {
        return this.availableCharts
      }
      const keyword = this.chartSearchKeyword.toLowerCase()
      return this.availableCharts.filter(chart => 
        chart.title.toLowerCase().includes(keyword) || 
        chart.type.toLowerCase().includes(keyword)
      )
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
      // 组件加载时预加载图表列表
      this.loadChartList();
    },
  methods: {
    // 加载仪表板数据
    loadDashboardData() {
      this.dashboardId = this.$route.params.id;
      if (!this.dashboardId) {
        this.$router.push('/dashboards');
        return;
      }

      this.isEditMode = this.$route.path.includes('edit');
      this.isLoading = true;

      getDashboardDetail(this.dashboardId)
        .then(response => {
          this.dashboardData = response.data;
          // 确保widgets数组存在
          if (!this.dashboardData.widgets) {
            this.dashboardData.widgets = [];
          }
          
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
      this.dashboardData.widgets.forEach(widget => {
        if (widget.chart_id) {
          widget.loading = true;
          // 调用API获取图表数据
          getChartData(widget.chart_id)
            .then(response => {
              widget.loading = false;
              widget.chart_data = response;
            })
            .catch(error => {
              console.error(`加载图表数据失败 (${widget.chart_id}):`, error);
              widget.loading = false;
            });
        }
      });
    },


    // 布局更新事件处理
    onLayoutUpdated(newLayout) {
      // 更新部件的位置信息
      newLayout.forEach(item => {
        // 查找对应的部件
        let widget = this.dashboardData.widgets.find(w => w.id === item.i);
        if (!widget) {
          widget = this.tempWidgets.find(w => w.id === item.i);
        }
        
        if (widget) {
          widget.position = {
            row: item.y + 1,
            col: item.x + 1,
            width: item.w,
            height: item.h
          };
        }
      });
    },

    // 更新仪表板标题
    updateTitle() {
      // 可以添加防抖逻辑
    },

    // 更新仪表板描述
    updateDescription() {
      // 可以添加防抖逻辑
    },

    // 保存仪表板
    handleSave() {
      // 先保存仪表板基本信息
      const updateData = {
        title: this.dashboardData.title,
        description: this.dashboardData.description,
        is_public: this.dashboardData.is_public
      };

      updateDashboard(this.dashboardId, updateData)
        .then(() => {
          // 如果有临时部件，批量保存到后端
          if (this.tempWidgets.length > 0) {
            return this.saveTempWidgets();
          }
          return Promise.resolve();
        })
        .then(() => {
          this.$message.success('仪表板保存成功');
        })
        .catch(error => {
          console.error('保存仪表板失败:', error);
          this.$message.error('保存仪表板失败');
        });
    },
    
    // 保存临时部件到后端
    saveTempWidgets() {
      // 批量保存临时部件
      const savePromises = this.tempWidgets.map(tempWidget => {
        const widgetData = {
          title: tempWidget.title,
          chart_id: tempWidget.chart_id,
          position: tempWidget.position
        };
        
        return addWidget(this.dashboardId, widgetData)
          .then(response => {
            // 将临时部件替换为后端返回的正式部件
            const index = this.tempWidgets.findIndex(w => w.id === tempWidget.id);
            if (index !== -1) {
              this.tempWidgets.splice(index, 1);
              this.dashboardData.widgets.push(response.data);
            }
          });
      });
      
      return Promise.all(savePromises);
    },

    // 返回列表页
    handleBack() {
      this.$router.push('/dashboards');
    },

    // 添加图表
    handleAddWidget() {
      // 加载图表列表
      this.loadChartList();
      
      // 重置表单数据
      this.currentWidget = {
        id: null,
        title: '',
        chart_id: null,
        position: {
          row: 1,
          col: 1,
          width: 4,
          height: 2
        }
      };
      // 打开添加对话框
      this.widgetDialogVisible = true;
    },
    

    // 图表搜索
    handleChartSearch() {
      // 搜索逻辑由filteredCharts计算属性处理
    },
    // Widget拖拽开始
    handleWidgetDragStart(event, widget) {
      event.dataTransfer.effectAllowed = 'move'
      event.dataTransfer.setData('application/json', JSON.stringify({ type: 'widget', widget }))
      event.currentTarget.classList.add('dragging')
    },
    // 交换两个widget的位置
    swapWidgetPositions(sourceWidget, targetWidget) {
      const sourceIndex = this.dashboardData.widgets.findIndex(w => w.id === sourceWidget.id)
      const targetIndex = this.dashboardData.widgets.findIndex(w => w.id === targetWidget.id)
      
      if (sourceIndex !== -1 && targetIndex !== -1) {
        // 交换位置
        const tempPosition = { ...this.dashboardData.widgets[sourceIndex].position }
        this.dashboardData.widgets[sourceIndex].position = { ...this.dashboardData.widgets[targetIndex].position }
        this.dashboardData.widgets[targetIndex].position = tempPosition
        
        this.$message.success('部件位置已调整')
      }
    },
    // 自动布局
    handleAutoLayout() {
      // 使用vue-grid-layout的布局算法
      const widgets = [...this.dashboardData.widgets, ...this.tempWidgets]
      const gridColumns = 12
      const baseWidth = 4
      const baseHeight = 2
      
      widgets.forEach((widget, index) => {
        const row = Math.floor(index / (gridColumns / baseWidth))
        const col = (index % (gridColumns / baseWidth)) * baseWidth + 1
        
        widget.position = {
          row: row + 1,
          col: col,
          width: baseWidth,
          height: baseHeight
        }
      })
      
      this.$message.success('仪表板已自动布局')
    },
    // 根据图表类型返回图标
    getChartTypeIcon(type) {
      const iconMap = {
        'line': 'el-icon-pie-chart',
        'bar': 'el-icon-data-analysis',
        'pie': 'el-icon-s-data',
        'table': 'el-icon-document',
        'area': 'el-icon-picture',
        'scatter': 'el-icon-connection',
        'map': 'el-icon-location'
      }
      return iconMap[type.toLowerCase()] || 'el-icon-chart'
    },
    // 更新选中的部件
    updateSelectedWidget() {
      // 触发更新事件或直接保存
    },
    
    // 从下拉列表选择图表
    handleSelectChart(chart) {
      // 创建新部件并添加到仪表盘
      this.addChartToDashboard(chart);
    },
    
    // 处理拖动开始事件
    handleDragStart(event, chart) {
      // 存储拖动的图表信息
      event.dataTransfer.setData('application/json', JSON.stringify({ type: 'chart', data: chart }));
      event.dataTransfer.effectAllowed = 'copy';
    },
    
    // 处理拖动经过事件
    handleDragOver(event) {
      event.preventDefault();
      event.dataTransfer.dropEffect = 'copy';
    },
    
    // 处理放置事件
    handleDrop(event) {
      try {
        event.preventDefault();
        // 获取拖动的数据
        const dataJson = event.dataTransfer.getData('application/json');
        
        // 检查数据是否存在
        if (!dataJson || dataJson.trim() === '') {
          console.error('拖放数据为空');
          return;
        }
        
        // 解析JSON数据
        const dropData = JSON.parse(dataJson);
        
        // 根据数据类型处理
        if (dropData.type === 'chart' && dropData.data) {
          // 处理从图表列表拖来的图表
          this.addChartToDashboard(dropData.data);
        } else if (dropData.type === 'widget' && dropData.widget) {
          // 处理仪表板内部部件的拖动（如果需要）
          console.log('内部部件拖动，已由grid-layout处理');
        } else if (dropData.id && dropData.title) {
          // 兼容旧的数据格式
          this.addChartToDashboard(dropData);
        } else {
          console.error('未知的拖放数据格式:', dropData);
        }
      } catch (error) {
        console.error('处理拖放失败:', error);
        // 显示用户友好的错误提示
        this.$message.error('拖放失败，请重试');
      }
    },
    
    // 添加图表到仪表盘（前端预览）
    addChartToDashboard(chart) {
      // 生成临时ID
      const tempId = `temp_${Date.now()}`;
      
      const widgetData = {
        id: tempId,
        title: chart.title || '新图表',
        chart_id: chart.id,
        position: {
          row: 1,
          col: 1,
          width: 4,
          height: 2
        },
        is_temp: true, // 标记为临时部件
        chart: chart // 存储完整的图表数据用于预览
      };
      
      // 添加到临时部件数组
      this.tempWidgets.push(widgetData);
      this.$message.success('图表已添加到预览区');
    },

    // 编辑部件
    handleEditWidget(widget) {
      this.currentWidget = {
        id: widget.id,
        title: widget.title,
        chart_id: widget.chart_id,
        position: { ...widget.position }
      };
      this.widgetDialogVisible = true;
    },

    // 点击部件
    handleWidgetClick(widget) {
      if (!this.isEditMode && widget.chart_id) {
        // 在查看模式下，点击跳转到图表详情
        this.$router.push(`/chart/edit/${widget.chart_id}`);
      }
    },

    // 删除部件
    handleRemoveWidget(widget) {
      this.$confirm(`确定要删除部件「${widget.title}」吗？`, '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      })
        .then(() => {
          if (widget.is_temp) {
            // 删除临时部件
            const index = this.tempWidgets.findIndex(w => w.id === widget.id);
            if (index !== -1) {
              this.tempWidgets.splice(index, 1);
              this.$message.success('临时部件删除成功');
            }
            return Promise.resolve();
          } else {
            // 删除正式部件
            return deleteWidget(this.dashboardId, widget.id);
          }
        })
        .then(() => {
          if (!widget.is_temp) {
            this.$message.success('部件删除成功');
            const index = this.dashboardData.widgets.findIndex(w => w.id === widget.id);
            if (index !== -1) {
              this.dashboardData.widgets.splice(index, 1);
            }
          }
        })
        .catch(() => {
          // 取消删除或出错时不执行任何操作
        });
    },

    // 刷新数据
    handleRefresh() {
      this.loadWidgetChartData();
      this.$message.success('数据刷新成功');
    },

    // 复制仪表板
    handleDuplicate() {
      this.$prompt('请输入新仪表板标题', '复制仪表板', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        inputValue: `${this.dashboardData.title} (复制)`
      })
        .then(({ value }) => {
          return duplicateDashboard(this.dashboardId, value);
        })
        .then(response => {
          this.$message.success('仪表板复制成功');
          this.$router.push(`/dashboard/edit/${response.id}`);
        })
        .catch(() => {
          // 取消复制或出错时不执行任何操作
        });
    },

    // 删除仪表板
    handleDelete() {
      this.$confirm(`确定要删除仪表板「${this.dashboardData.title}」吗？`, '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      })
        .then(() => {
          return deleteDashboard(this.dashboardId);
        })
        .then(() => {
          this.$message.success('仪表板删除成功');
          this.$router.push('/dashboards');
        })
        .catch(() => {
          // 取消删除或出错时不执行任何操作
        });
    },

    // 远程搜索图表
    remoteSearchCharts(query) {
      if (!query) {
        this.availableCharts = [];
        return;
      }

      this.chartSearchLoading = true;
      getChartList({ search: query, page_size: 20 })
        .then(response => {
          this.availableCharts = response.data || [];
        })
        .catch(error => {
          console.error('搜索图表失败:', error);
          this.$message.error('搜索图表失败');
        })
        .finally(() => {
          this.chartSearchLoading = false;
        });
    },

    // 提交部件表单
    submitWidgetForm() {
      this.$refs.widgetFormRef.validate(valid => {
        if (valid) {
          const widgetData = {
            title: this.currentWidget.title,
            chart_id: this.currentWidget.chart_id,
            position: this.currentWidget.position
          };

          if (this.currentWidget.id) {
            // 更新现有部件
            updateWidget(this.dashboardId, this.currentWidget.id, widgetData)
              .then(response => {
                this.$message.success('部件更新成功');
                this.widgetDialogVisible = false;
                // 更新本地部件数据
                const index = this.dashboardData.widgets.findIndex(w => w.id === this.currentWidget.id);
                if (index !== -1) {
                  this.dashboardData.widgets[index] = response.data;
                }
              })
              .catch(error => {
                console.error('更新部件失败:', error);
                this.$message.error('更新部件失败');
              });
          } else {
            // 添加新部件（前端预览）
            // 生成临时ID
            const tempId = `temp_${Date.now()}`;
            
            // 创建临时部件对象
            const tempWidget = {
              id: tempId,
              title: widgetData.title,
              chart_id: widgetData.chart_id,
              position: widgetData.position,
              is_temp: true, // 标记为临时部件
              chart: {
                // 简化的图表数据用于预览
                id: widgetData.chart_id,
                title: widgetData.title,
                type: 'unknown' // 这里可以根据实际情况获取图表类型
              }
            };
            
            // 添加到临时部件数组
            this.tempWidgets.push(tempWidget);
            this.$message.success('图表已添加到预览区');
            this.widgetDialogVisible = false;
          }
        }
      });
    },
    
    // 加载图表列表
    loadChartList() {
      this.chartSearchLoading = true;
      getChartList({ page_size: 100 })
        .then(response => {
          this.availableCharts = response.data || [];
        })
        .catch(error => {
          console.error('加载图表列表失败:', error);
          this.$message.error('加载图表列表失败');
        })
        .finally(() => {
          this.chartSearchLoading = false;
        });
    },
    
  }
};
</script>

<style scoped>
/* 仪表盘编辑页面样式 */
.dashboard-edit-container {
  padding: 20px;
  background-color: #f5f7fa;
  min-height: 100vh;
}

/* 页面标题栏 */
.page-title-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

/* 主内容区域 - 三栏布局 */
.dashboard-content-wrapper {
  display: flex;
  gap: 20px;
  margin-bottom: 20px;
}

/* 左侧图表列表 */
.dashboard-sidebar.chart-list-sidebar {
  width: 280px;
  background-color: #fff;
  border-radius: 4px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

/* 图表列表标题 */
.chart-sidebar-title {
  padding: 15px;
  font-size: 16px;
  font-weight: bold;
  border-bottom: 1px solid #eee;
  background-color: #f9f9f9;
}

/* 图表搜索区域 */
.chart-search-container {
  padding: 10px 15px;
  border-bottom: 1px solid #eee;
}

/* 图表列表容器 */
.chart-list {
  flex: 1;
  overflow-y: auto;
  padding: 10px;
}

/* 图表项 */
.chart-item {
  background-color: #f9f9f9;
  border: 1px solid #eee;
  border-radius: 4px;
  padding: 10px;
  margin-bottom: 10px;
  cursor: move;
  transition: all 0.2s ease;
  display: flex;
  gap: 10px;
}

/* 图表项悬停效果 */
.chart-item:hover {
  background-color: #e6f7ff;
  border-color: #91d5ff;
  transform: translateY(-1px);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

/* 图表项图标 */
.chart-item-icon {
  font-size: 24px;
  color: #1890ff;
  display: flex;
  align-items: center;
  justify-content: center;
}

/* 图表项信息 */
.chart-item-info {
  flex: 1;
}

/* 图表项标题 */
.chart-item-title {
  font-size: 14px;
  font-weight: 500;
  margin-bottom: 5px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* 图表项类型 */
.chart-item-type {
  font-size: 12px;
  color: #606266;
}

/* 中间区域 */
.dashboard-main {
  flex: 1;
  display: flex;
  flex-direction: column;
}

/* 仪表板信息编辑区 */
.dashboard-info-section {
  background-color: #fff;
  padding: 20px;
  border-radius: 4px;
  margin-bottom: 20px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

/* 仪表板信息编辑区标题 */
.dashboard-info-title {
  font-size: 16px;
  font-weight: bold;
  margin-bottom: 15px;
}

/* 标题输入框 */
.title-input {
  margin-bottom: 10px;
}

/* 描述输入框 */
.description-input {
  margin-bottom: 10px;
}

/* 工具栏 */
.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

/* 工具栏右侧按钮组 */
.toolbar-actions {
  display: flex;
  gap: 10px;
}

/* 仪表盘布局区域 */
.dashboard-layout-section {
  background-color: #fff;
  padding: 20px;
  border-radius: 4px;
  margin-bottom: 20px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  flex: 1;
  display: flex;
  flex-direction: column;
}

/* 仪表盘布局区域标题 */
.dashboard-layout-title {
  font-size: 16px;
  font-weight: bold;
  margin-bottom: 15px;
}

/* 仪表盘网格容器 */
  .dashboard-grid-container {
    background-color: #fff;
    border-radius: 4px;
    padding: 20px;
    box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
    min-height: 600px;
  }
  
  /* vue-grid-layout 自定义样式 */
  .vue-grid-layout {
    position: relative;
  }
  
  .vue-grid-item {
    transition: all 150ms ease;
  }
  
  .vue-grid-item.resizing {
    z-index: 1;
    transition: none;
    box-shadow: 0 5px 15px rgba(0, 0, 0, 0.1);
  }
  
  .vue-grid-item.dragging {
    z-index: 2;
    transition: none;
    box-shadow: 0 8px 25px rgba(0, 0, 0, 0.2);
  }
  
  /* vue-grid-layout resize handles */
  .vue-grid-item .vue-resizable-handle {
    position: absolute;
    width: 10px;
    height: 10px;
    background-color: #3b82f6;
    border: 1px solid #fff;
    border-radius: 50%;
    z-index: 10;
  }
  
  .vue-grid-item .vue-resizable-handle-nw {
    top: -5px;
    left: -5px;
    cursor: nwse-resize;
  }
  
  .vue-grid-item .vue-resizable-handle-ne {
    top: -5px;
    right: -5px;
    cursor: nesw-resize;
  }
  
  .vue-grid-item .vue-resizable-handle-sw {
    bottom: -5px;
    left: -5px;
    cursor: nesw-resize;
  }
  
  .vue-grid-item .vue-resizable-handle-se {
    bottom: -5px;
    right: -5px;
    cursor: nwse-resize;
  }
  
  /* 确保调整大小时不显示移动光标 */
  .vue-grid-item.resizing .dashboard-widget {
    cursor: auto;
  }

/* 仪表板部件 */
  .dashboard-widget {
    background-color: #fff;
    border-radius: 4px;
    box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
    overflow: hidden;
    transition: all 0.3s ease;
    position: relative;
    display: grid;
    grid-template-rows: auto 1fr;
    cursor: move;
  }
  
  /* 临时部件样式 */
  .temp-widget {
    background-color: #f0f9ff;
    border: 2px dashed #3b82f6;
    position: relative;
  }
  
  /* 临时部件预览样式 */
  .chart-preview {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    height: 100%;
    padding: 20px;
    text-align: center;
  }
  
  .chart-type-icon {
    font-size: 32px;
    margin-bottom: 10px;
    color: #3b82f6;
  }
  
  .chart-title {
    font-size: 14px;
    font-weight: bold;
    margin-bottom: 5px;
    color: #333;
  }
  
  .chart-type {
    font-size: 12px;
    color: #666;
  }

/* 仪表板部件悬停效果 */
.dashboard-widget:hover {
  box-shadow: 0 4px 16px 0 rgba(0, 0, 0, 0.15);
  transform: translateY(-2px);
}

/* 拖拽中的部件 */
.dashboard-widget.dragging {
  opacity: 0.5;
  transform: rotate(5deg);
}

/* 仪表板部件头部 */
.dashboard-widget-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 15px;
  background-color: #f9f9f9;
  border-bottom: 1px solid #eee;
  min-height: 40px;
}

/* 仪表板部件标题 */
.dashboard-widget-title {
  font-size: 14px;
  font-weight: 500;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 80%;
}

/* 仪表板部件操作按钮 */
.dashboard-widget-actions {
  display: flex;
  gap: 5px;
}

/* 仪表板部件内容 */
.dashboard-widget-content {
  padding: 10px;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

/* 图表预览容器 */
.chart-preview-container {
  display: flex;
  flex-direction: column;
  height: 100%;
}

/* 图表标题 */
.chart-title {
  font-size: 14px;
  font-weight: 500;
  margin-bottom: 5px;
  text-align: center;
}

/* 图表预览 */
.chart-preview {
  flex: 1;
  background-color: #f5f5f5;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 4px;
  font-size: 12px;
  color: #606266;
  overflow: hidden;
  min-height: 100px;
}

/* 右侧属性面板 */
.dashboard-sidebar.property-sidebar {
  width: 280px;
  background-color: #fff;
  border-radius: 4px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

/* 属性面板标题 */
.properties-panel-title {
  padding: 15px;
  font-size: 16px;
  font-weight: bold;
  border-bottom: 1px solid #eee;
  background-color: #f9f9f9;
}

/* 属性标签页 */
.properties-tabs {
  border-bottom: 1px solid #eee;
}

/* 属性内容区域 */
.properties-content {
  padding: 15px;
  overflow-y: auto;
  flex: 1;
}

/* 属性组 */
.property-group {
  margin-bottom: 20px;
}

/* 属性组标题 */
.property-group-title {
  font-size: 14px;
  font-weight: bold;
  margin-bottom: 10px;
  color: #303133;
}

/* 属性项 */
.property-item {
  margin-bottom: 15px;
}

/* 占位内容 */
.placeholder-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 200px;
  color: #909399;
  font-size: 14px;
}

/* 占位图标 */
.placeholder-icon {
  font-size: 48px;
  margin-bottom: 10px;
  opacity: 0.5;
}

/* 移动端适配 */
@media (max-width: 1200px) {
  .dashboard-content-wrapper {
    flex-direction: column;
  }
  
  .dashboard-sidebar.chart-list-sidebar,
  .dashboard-sidebar.property-sidebar {
    width: 100%;
    max-height: 300px;
  }
}

@media (max-width: 768px) {
  .dashboard-edit-container {
    padding: 10px;
  }
  
  .dashboard-grid-container {
    grid-gap: 10px;
    padding: 5px;
  }
  
  .dashboard-widget {
    font-size: 12px;
  }
}
</style>