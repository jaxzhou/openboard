<template>
  <div class="chart-edit-container">
    <div class="chart-edit-header">
      <el-breadcrumb separator="/">
        <el-breadcrumb-item><router-link to="/charts">图表管理</router-link></el-breadcrumb-item>
        <el-breadcrumb-item>{{ isEdit ? '编辑图表' : '创建图表' }}</el-breadcrumb-item>
      </el-breadcrumb>
      <div class="header-actions">
        <el-checkbox v-model="chartData.is_public">公开图表</el-checkbox>
        <el-button type="primary" @click="saveChart" :loading="saving">保存图表</el-button>
      </div>
    </div>

    <!-- 基本信息区域 -->
    <div class="chart-basic-info">
      <el-card>
        <el-form label-position="top" :inline="true">
          <el-form-item label="图表标题" style="width: 400px;">
            <el-input v-model="chartData.title" placeholder="请输入图表标题" />
          </el-form-item>
          <el-form-item label="图表描述">
            <el-input v-model="chartData.description" type="textarea" rows="2" placeholder="请输入图表描述" style="width: 600px;" />
          </el-form-item>
        </el-form>
      </el-card>
    </div>

    <div class="chart-edit-content">
      <!-- 左侧配置面板 - 整合数据查询、类型、配置 -->
      <div class="chart-sidebar">
        <el-card class="config-section">
          <template #header>
            <div class="card-header">
              <span>图表配置</span>
            </div>
          </template>
          
          <!-- 数据查询选择 -->
          <div class="config-subsection">
            <h4>数据查询</h4>
            <el-select v-model="selectedQueryId" placeholder="选择已保存的数据查询" @change="onQueryChange">
              <el-option
                v-for="query in dataQueries"
                :key="query.id"
                :label="query.name"
                :value="query.id"
              />
            </el-select>
          </div>

          <!-- 图表类型选择 -->
          <div class="config-subsection">
            <h4>图表类型</h4>
            <el-select v-model="chartData.type" placeholder="选择图表类型" @change="onChartTypeChange">
              <el-option
                v-for="type in chartTypes"
                :key="type.value"
                :label="type.label"
                :value="type.value"
              />
            </el-select>
          </div>

          <!-- 图表配置 -->
            <div v-if="chartData.type" class="config-subsection chart-settings">
              <h4>图表设置</h4>
            <!-- 通用配置 -->
            <el-form label-position="top">
              <el-form-item label="图例位置">
                <el-select v-model="chartData.config.legendPosition" placeholder="选择图例位置" @change="renderChart">
                  <el-option label="顶部" value="top" />
                  <el-option label="底部" value="bottom" />
                  <el-option label="左侧" value="left" />
                  <el-option label="右侧" value="right" />
                  <el-option label="隐藏" value="none" />
                </el-select>
              </el-form-item>
              
              <el-form-item label="标题显示">
                <el-checkbox v-model="chartData.config.showTitle" @change="renderChart">{{ chartData.config.showTitle ? '显示' : '隐藏' }}</el-checkbox>
              </el-form-item>
            </el-form>
            
            <!-- 字段配置 -->
            <div v-if="availableColumns.length > 0" class="field-mapping">
              <h4>字段配置</h4>
              <el-form label-position="top">
                <!-- 根据图表类型显示不同配置 -->
                <template v-if="chartData.type === 'bar' || chartData.type === 'line'">
                  <el-form-item label="X轴字段">
                    <el-select v-model="chartData.config.xField" placeholder="选择X轴字段" @change="renderChart">
                      <el-option v-for="col in availableColumns" :key="col" :label="col" :value="col" />
                    </el-select>
                  </el-form-item>
                  <el-form-item label="Y轴字段">
                    <el-select v-model="chartData.config.yField" placeholder="选择Y轴字段" multiple @change="renderChart">
                      <el-option v-for="col in availableColumns" :key="col" :label="col" :value="col" />
                    </el-select>
                    <div class="hint">可以选择多个字段作为Y轴数据</div>
                  </el-form-item>
                </template>
                
                <template v-else-if="chartData.type === 'pie'">
                  <el-form-item label="分类字段">
                    <el-select v-model="chartData.config.categoryField" placeholder="选择分类字段" @change="renderChart">
                      <el-option v-for="col in availableColumns" :key="col" :label="col" :value="col" />
                    </el-select>
                  </el-form-item>
                  <el-form-item label="数值字段">
                    <el-select v-model="chartData.config.valueField" placeholder="选择数值字段" @change="renderChart">
                      <el-option v-for="col in availableColumns" :key="col" :label="col" :value="col" />
                    </el-select>
                  </el-form-item>
                </template>
                
                <template v-else-if="chartData.type === 'table'">
                  <el-form-item label="显示字段">
                    <el-select v-model="chartData.config.displayFields" placeholder="选择要显示的字段" multiple @change="renderChart">
                      <el-option v-for="col in availableColumns" :key="col" :label="col" :value="col" />
                    </el-select>
                    <div class="hint">选择要在表格中显示的字段，不选择则显示所有字段</div>
                  </el-form-item>
                </template>
              </el-form>
            </div>
            <div v-else class="no-fields-tip">
              <el-empty description="执行查询后将显示可配置的字段" />
            </div>
          </div>
          <div v-else class="no-config-tip">请先选择图表类型</div>
        </el-card>
      </div>

      <!-- 右侧预览面板 -->
      <div class="chart-preview">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>图表预览</span>
              <el-button type="text" size="small" @click="refreshPreview" :loading="refreshingPreview">刷新预览</el-button>
            </div>
          </template>
          
          <div v-if="previewData" class="preview-content">
            <!-- 表格预览 -->
            <div v-if="chartData.type === 'table'" class="table-preview">
              <el-table :data="previewData.data" stripe style="width: 100%">
                <el-table-column
                  v-for="col in getDisplayColumns()"
                  :key="col"
                  :prop="col"
                  :label="col"
                ></el-table-column>
              </el-table>
            </div>
            
            <!-- ECharts预览 -->
            <div v-else class="chart-placeholder" ref="chartPreview"></div>
          </div>
          
          <div v-else class="no-data-tip">
            <el-empty description="暂无数据，请执行查询"></el-empty>
          </div>
        </el-card>
      </div>
    </div>
  </div>
</template>

<script>
import { getChartDetail, createChart, updateChart } from '@/api/chart'
import { executeQuery, getSavedQueries, getDataQuery, getQueryConfig } from '@/api/sql-lab'
import * as echarts from 'echarts'

export default {
  name: 'ChartEdit',
  data() {
    return {
      chartData: {
        title: '',
        description: '',
        type: '',
        is_public: false,
        config: {
          legendPosition: 'top',
          showTitle: true
        }
      },
      dataQueries: [],
      selectedQueryId: '',
      previewData: null,
      availableColumns: [],
      saving: false,
      refreshingPreview: false,
      chartTypes: [
        { label: '柱状图', value: 'bar', icon: 'el-icon-s-data' },
        { label: '折线图', value: 'line', icon: 'el-icon-line-chart' },
        { label: '饼图', value: 'pie', icon: 'el-icon-pie-chart' },
        { label: '表格', value: 'table', icon: 'el-icon-table' },
        { label: '散点图', value: 'scatter', icon: 'el-icon-star-on' },
        { label: '热力图', value: 'heatmap', icon: 'el-icon-heat-map' },
        { label: '透视表', value: 'pivot', icon: 'el-icon-menu' },
        { label: '地图', value: 'map', icon: 'el-icon-location' }
      ],
      chartInstance: null
    }
  },
  mounted() {
    // 在组件挂载后初始化图表实例
    this.$nextTick(() => {
      this.initChart()
    })
    
    // 添加窗口大小变化监听
    window.addEventListener('resize', this.handleWindowResize)
  },
  updated() {
    // 当数据或配置变化时更新图表
    if (this.previewData && this.chartData.type) {
      this.renderChart()
    }
  },
  beforeDestroy() {
    // 组件销毁前销毁图表实例和事件监听器
    if (this.chartInstance) {
      this.chartInstance.dispose()
    }
    
    // 移除窗口大小变化监听
    window.removeEventListener('resize', this.handleWindowResize)
  },
  computed: {
    // 判断是编辑还是创建模式
    isEdit() {
      return this.$route.params.id !== undefined
    }
  },
  created() {
    this.fetchDataQueries()
    
    // 如果是编辑模式，加载图表数据
    if (this.isEdit) {
      this.fetchChartData()
    }
  },
  methods: {
    
    /**
     * 获取数据查询列表
     */
    async fetchDataQueries() {
      try {
        const response = await getSavedQueries()
        this.dataQueries = response.data.data || response.data
      } catch (error) {
        this.$message.error('获取数据查询失败')
        console.error('Failed to fetch data queries:', error)
      }
    },
    
    /**
     * 获取图表数据
     */
    async fetchChartData() {
      try {
        const response = await getChartDetail(this.$route.params.id)
        this.chartData = response.data
        
        // 初始化配置，防止undefined
        if (!this.chartData.config) {
          this.chartData.config = {
            legendPosition: 'top',
            showTitle: true
          }
        }
        
        // 设置选中的查询ID
        this.selectedQueryId = this.chartData.query_id
        
        // 执行查询以获取预览数据
        if (this.chartData.query_id) {
          // 获取选中的数据查询详情
          const queryResponse = await getDataQuery(this.chartData.query_id)
          const queryData = queryResponse.data
          
          // 获取查询配置
          const configResponse = await getQueryConfig(this.chartData.query_id)
          const queryConfig = configResponse.data
          
          // 使用查询配置执行查询获取预览数据
          const executeResponse = await executeQuery({
            datasource_id: queryData.datasource_id,
            query: queryData.query,
            query_config: queryConfig.query_params // 传递查询配置中的query_params
          })
          
          // 处理查询结果
          const queryResult = executeResponse.data || []
          this.previewData = {
            data: queryResult,
            columns: queryResult.length > 0 ? Object.keys(queryResult[0]) : []
          }
          
          // 更新可用列
          this.availableColumns = this.previewData.columns
          
          // 更新图表预览，使用$nextTick确保DOM已经更新
          this.$nextTick(() => {
            this.renderChart()
          })
        }
      } catch (error) {
        this.$message.error('获取图表数据失败')
        console.error('Failed to fetch chart data:', error)
      }
    },
    
    /**
     * 保存图表
     */
    async saveChart() {
      if (!this.chartData.title) {
        this.$message.warning('请输入图表标题')
        return
      }
      
      if (!this.selectedQueryId) {
        this.$message.warning('请选择数据查询')
        return
      }
      
      if (!this.chartData.type) {
        this.$message.warning('请选择图表类型')
        return
      }
      
      this.saving = true
      try {
        let response
        const chartPayload = {
          title: this.chartData.title,
          description: this.chartData.description,
          type: this.chartData.type,
          query_id: this.selectedQueryId, // 使用数据查询ID代替数据源和SQL
          config: this.chartData.config,
          is_public: this.chartData.is_public
        }
        
        if (this.isEdit) {
          response = await updateChart(this.$route.params.id, chartPayload)
        } else {
          response = await createChart(chartPayload)
        }
        
        this.$message.success(this.isEdit ? '图表更新成功' : '图表创建成功')
        
        // 重定向到图表编辑页
        this.$router.push(`/chart/edit/${response.data.id}`)
      } catch (error) {
        this.$message.error(this.isEdit ? '图表更新失败' : '图表创建失败')
        console.error('Failed to save chart:', error)
      } finally {
        this.saving = false
      }
    },
    
    /**
     * 刷新预览
     */
    refreshPreview() {
      // 当只有数据查询选择时，刷新预览可以重新获取查询数据
      if (this.selectedQueryId) {
        this.onQueryChange(this.selectedQueryId)
      }
    },
    
    /**
     * 数据查询变更处理
     */
    async onQueryChange(queryId) {
      if (!queryId) {
        this.chartData.data_source_id = ''
        this.chartData.sql_query = ''
        this.previewData = null
        this.availableColumns = []
        return
      }
      
      try {
        // 获取选中的数据查询详情
        const queryResponse = await getDataQuery(queryId)
        const queryData = queryResponse.data
        
        // 获取查询配置
        const configResponse = await getQueryConfig(queryId)
        const queryConfig = configResponse.data
        
        // 保存查询ID
        this.selectedQueryId = queryId
        
        // 填充数据源ID和SQL查询（仅用于显示，实际执行使用查询配置）
        this.chartData.data_source_id = queryData.datasource_id
        this.chartData.sql_query = queryData.query
        
        // 使用查询配置执行查询获取预览数据
        const executeResponse = await executeQuery({
          datasource_id: queryData.datasource_id,
          query: queryData.query,
          query_config: queryConfig.query_params // 传递查询配置中的query_params
        })
        
        // 处理查询结果
        const queryResult = executeResponse.data || []
        this.previewData = {
          data: queryResult,
          columns: queryResult.length > 0 ? Object.keys(queryResult[0]) : []
        }
        console.info(this.previewData)
        // 更新可用列
        this.availableColumns = this.previewData.columns
        
        // 更新图表预览
        this.renderChart()
        
        this.$message.success('数据查询加载成功')
      } catch (error) {
        this.$message.error('加载数据查询失败: ' + (error.response?.data?.error || error.message))
        console.error('Failed to load query data:', error)
      }
    },
    
    /**
     * 初始化图表实例
     */
    initChart() {
      // 使用ref获取图表容器元素
      const chartContainer = this.$refs.chartPreview
      if (chartContainer) {
        this.chartInstance = echarts.init(chartContainer)
      }
    },
    
    /**
     * 处理窗口大小变化
     */
    handleWindowResize() {
      if (this.chartInstance) {
        this.chartInstance.resize()
      }
    },
    
    /**
     * 图表类型变更处理
     */
    changeChartType(type) {
      this.chartData.type = type
      // 当预览数据存在时，重新渲染图表
      if (this.previewData) {
        this.renderChart()
      }
    },
    
    /**
     * 图表类型下拉框变更处理
     */
    onChartTypeChange(type) {
      this.changeChartType(type)
    },
    
    /**
     * 渲染图表
     */
    renderChart() {
      if (!this.previewData || !this.chartData.type) {
        return
      }
      
      // 确保图表实例已经初始化
      if (!this.chartInstance) {
        this.initChart()
        
        // 如果初始化后还是不存在，可能是因为容器元素还没渲染
        // 使用$nextTick确保DOM更新后再尝试渲染
        if (!this.chartInstance) {
          this.$nextTick(() => {
            this.initChart()
            if (this.chartInstance) {
              const chartOption = this.generateChartOption()
              this.chartInstance.setOption(chartOption, true)
            }
          })
          return
        }
      }
      
      const chartOption = this.generateChartOption()
      this.chartInstance.setOption(chartOption, true)
    },
    
    /**
     * 生成图表配置项
     */
    generateChartOption() {
      const { data, columns } = this.previewData
      const { type, config } = this.chartData
      
      // 基础配置
      const option = {
        title: {
          show: config.showTitle,
          text: this.chartData.title
        },
        legend: {
          show: config.legendPosition !== 'none',
          position: config.legendPosition
        },
        tooltip: {
          trigger: 'axis'
        }
      }
      
      // 根据图表类型生成不同的配置
      switch (type) {
        case 'bar':
        case 'line':
          // 为柱状图和折线图生成配置，如果没有配置xField和yField，使用默认字段
          if (!config.xField || !config.yField || !Array.isArray(config.yField)) {
            // 如果没有配置字段，使用默认字段
            const defaultXField = columns[0] || ''
            const defaultYFields = columns.slice(1, 3) || []
            if (defaultXField && defaultYFields.length > 0) {
              // 使用默认字段生成配置
              return this.generateDefaultXYChartOption(option, data, columns, defaultXField, defaultYFields)
            } else {
              // 如果没有足够的字段，返回带有提示信息的配置
              return this.generateNoDataOption(option, '请配置X轴和Y轴字段')
            }
          }
          return this.generateXYChartOption(option, data, columns)
        case 'pie':
          // 为饼图生成配置，如果没有配置categoryField和valueField，使用默认字段
          if (!config.categoryField || !config.valueField) {
            // 如果没有配置字段，使用默认字段
            const defaultCategoryField = columns[0] || ''
            const defaultValueField = columns[1] || ''
            if (defaultCategoryField && defaultValueField) {
              // 使用默认字段生成配置
              return this.generateDefaultPieChartOption(option, data, columns, defaultCategoryField, defaultValueField)
            } else {
              // 如果没有足够的字段，返回带有提示信息的配置
              return this.generateNoDataOption(option, '请配置分类字段和数值字段')
            }
          }
          return this.generatePieChartOption(option, data, columns)
        case 'scatter':
          // 为散点图生成配置（简化版本，使用XY图表配置）
          if (!config.xField || !config.yField || !Array.isArray(config.yField)) {
            // 如果没有配置字段，使用默认字段
            const defaultXField = columns[0] || ''
            const defaultYFields = columns.slice(1, 2) || []
            if (defaultXField && defaultYFields.length > 0) {
              // 使用默认字段生成配置
              return this.generateDefaultXYChartOption(option, data, columns, defaultXField, defaultYFields, 'scatter')
            } else {
              // 如果没有足够的字段，返回带有提示信息的配置
              return this.generateNoDataOption(option, '请配置X轴和Y轴字段')
            }
          }
          // 复用XY图表配置，只是类型改为scatter
          const scatterOption = this.generateXYChartOption(option, data, columns)
          scatterOption.series.forEach(series => {
            series.type = 'scatter'
          })
          return scatterOption
        case 'heatmap':
          // 为热力图生成配置（简化版本）
          if (!config.xField || !config.yField || !config.valueField) {
            // 如果没有配置字段，使用默认字段
            const defaultXField = columns[0] || ''
            const defaultYField = columns[1] || ''
            const defaultValueField = columns[2] || ''
            if (defaultXField && defaultYField && defaultValueField) {
              // 使用默认字段生成配置
              return this.generateDefaultHeatmapOption(option, data, columns, defaultXField, defaultYField, defaultValueField)
            } else {
              // 如果没有足够的字段，返回带有提示信息的配置
              return this.generateNoDataOption(option, '请配置X轴、Y轴和数值字段')
            }
          }
          return this.generateHeatmapOption(option, data, columns)
        case 'map':
          // 为地图生成配置（简化版本）
          if (!config.mapField || !config.valueField) {
            // 如果没有配置字段，使用默认字段
            const defaultMapField = columns[0] || ''
            const defaultValueField = columns[1] || ''
            if (defaultMapField && defaultValueField) {
              // 使用默认字段生成配置
              return this.generateDefaultMapOption(option, data, columns, defaultMapField, defaultValueField)
            } else {
              // 如果没有足够的字段，返回带有提示信息的配置
              return this.generateNoDataOption(option, '请配置地图字段和数值字段')
            }
          }
          return this.generateMapOption(option, data, columns)
        default:
          // 对于未实现的图表类型，返回带有提示信息的配置
          return this.generateNoDataOption(option, `图表类型${type}暂未实现`)
      }
    },
    
    /**
     * 生成柱状图/折线图配置
     */
    generateXYChartOption(baseOption, data, columns) {
      const { config } = this.chartData
      const { xField, yField } = config
      
      if (!xField || !yField || !Array.isArray(yField)) {
        return baseOption
      }
      
      // 准备数据系列
      const series = yField.map(field => {
        return {
          name: field,
          type: this.chartData.type,
          data: data.map(item => item[field])
        }
      })
      
      return {
        ...baseOption,
        xAxis: {
          type: 'category',
          data: data.map(item => item[xField])
        },
        yAxis: {
          type: 'value'
        },
        series
      }
    },
    
    /**
     * 生成默认的XY图表配置（用于未配置字段的情况）
     */
    generateDefaultXYChartOption(baseOption, data, columns, xField, yField, chartType = this.chartData.type) {
      // 确保yField是数组
      const yFields = Array.isArray(yField) ? yField : [yField]
      
      // 准备数据系列
      const series = yFields.map(field => {
        return {
          name: field,
          type: chartType,
          data: data.map(item => item[field])
        }
      })
      
      return {
        ...baseOption,
        xAxis: {
          type: 'category',
          data: data.map(item => item[xField])
        },
        yAxis: {
          type: 'value'
        },
        series
      }
    },
    
    /**
     * 生成默认的饼图配置（用于未配置字段的情况）
     */
    generateDefaultPieChartOption(baseOption, data, columns, categoryField, valueField) {
      // 准备数据系列
      const series = [{
        name: '数据',
        type: 'pie',
        data: data.map(item => ({
          name: item[categoryField],
          value: item[valueField]
        }))
      }]
      
      return {
        ...baseOption,
        series
      }
    },
    
    /**
     * 生成默认的热力图配置（用于未配置字段的情况）
     */
    generateDefaultHeatmapOption(baseOption, data, columns, xField, yField, valueField) {
      // 准备数据系列
      const series = [{
        name: '热力图',
        type: 'heatmap',
        data: data.map(item => [
          item[xField],
          item[yField],
          item[valueField]
        ]),
        label: {
          show: true
        },
        emphasis: {
          itemStyle: {
            shadowBlur: 10,
            shadowColor: 'rgba(0, 0, 0, 0.5)'
          }
        }
      }]
      
      return {
        ...baseOption,
        xAxis: {
          type: 'category',
          data: [...new Set(data.map(item => item[xField]))]
        },
        yAxis: {
          type: 'category',
          data: [...new Set(data.map(item => item[yField]))]
        },
        series
      }
    },
    
    /**
     * 生成默认的地图配置（用于未配置字段的情况）
     */
    generateDefaultMapOption(baseOption, data, columns, mapField, valueField) {
      // 准备数据系列
      const series = [{
        name: '地图',
        type: 'map',
        map: 'china', // 默认使用中国地图
        data: data.map(item => ({
          name: item[mapField],
          value: item[valueField]
        })),
        label: {
          show: true
        }
      }]
      
      return {
        ...baseOption,
        series
      }
    },
    
    /**
     * 生成无数据提示配置
     */
    generateNoDataOption(baseOption, message = '暂无数据') {
      return {
        ...baseOption,
        title: {
          ...baseOption.title,
          text: message
        },
        graphic: [
          {
            type: 'text',
            left: 'center',
            top: 'center',
            style: {
              text: message,
              fontSize: 18,
              fontWeight: 'bold',
              fill: '#909399'
            }
          }
        ]
      }
    },
    
    /**
     * 生成饼图配置
     */
    generatePieChartOption(baseOption, data, columns) {
      const { config } = this.chartData
      const { categoryField, valueField } = config
      
      if (!categoryField || !valueField) {
        return baseOption
      }
      
      // 准备数据系列
      const series = [{
        name: '数据',
        type: 'pie',
        data: data.map(item => ({
          name: item[categoryField],
          value: item[valueField]
        }))
      }]
      
      return {
        ...baseOption,
        series
      }
    },
    
    /**
     * 生成热力图配置
     */
    generateHeatmapOption(baseOption, data, columns) {
      const { config } = this.chartData
      const { xField, yField, valueField } = config
      
      if (!xField || !yField || !valueField) {
        return baseOption
      }
      
      // 准备数据系列
      const series = [{
        name: '热力图',
        type: 'heatmap',
        data: data.map(item => [
          item[xField],
          item[yField],
          item[valueField]
        ]),
        label: {
          show: true
        },
        emphasis: {
          itemStyle: {
            shadowBlur: 10,
            shadowColor: 'rgba(0, 0, 0, 0.5)'
          }
        }
      }]
      
      return {
        ...baseOption,
        xAxis: {
          type: 'category',
          data: [...new Set(data.map(item => item[xField]))]
        },
        yAxis: {
          type: 'category',
          data: [...new Set(data.map(item => item[yField]))]
        },
        series
      }
    },
    
    /**
     * 生成地图配置
     */
    generateMapOption(baseOption, data, columns) {
      const { config } = this.chartData
      const { mapField, valueField } = config
      
      if (!mapField || !valueField) {
        return baseOption
      }
      
      // 准备数据系列
      const series = [{
        name: '地图',
        type: 'map',
        map: 'china', // 默认使用中国地图
        data: data.map(item => ({
          name: item[mapField],
          value: item[valueField]
        })),
        label: {
          show: true
        }
      }]
      
      return {
        ...baseOption,
        series
      }
    },
    
    /**
     * 获取要显示的字段列表
     */
    getDisplayColumns() {
      if (!this.previewData || !this.previewData.columns) {
        return []
      }
      
      // 如果没有选择显示字段或不是表格类型，显示所有字段
      if (this.chartData.type !== 'table' || !this.chartData.config.displayFields || this.chartData.config.displayFields.length === 0) {
        return this.previewData.columns
      }
      
      // 否则只显示选择的字段
      return this.chartData.config.displayFields
    }
  }
}
</script>

<style scoped>
.chart-edit-container {
  padding: 20px;
}

.chart-edit-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 16px;
}

/* 基本信息区域 */
.chart-basic-info {
  margin-bottom: 20px;
}

/* 主要内容区域 */
.chart-edit-content {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  height: calc(100vh - 300px);
}

.chart-sidebar {
  display: flex;
  flex-direction: column;
  overflow-y: auto;
}

.config-section {
  margin-bottom: 0;
  height: 100%;
  display: flex;
  flex-direction: column;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

/* 配置子区域 */
.config-subsection {
  margin-bottom: 20px;
}

.config-subsection h4 {
  margin-bottom: 10px;
  font-size: 14px;
  font-weight: 600;
  color: #303133;
}

/* 图表设置区域 - 可滚动 */
.chart-settings {
  max-height: 600px;
  overflow-y: auto;
}

.sql-editor textarea {
  width: 100%;
  min-height: 120px;
  padding: 10px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 14px;
  resize: vertical;
  line-height: 1.5;
}

.sql-editor textarea:focus {
  outline: none;
  border-color: #409eff;
}

/* 图表类型网格样式（已改为下拉框，保留样式以备后用） */
.chart-type-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 12px;
}

.chart-type-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 16px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.chart-type-item:hover {
  border-color: #409eff;
}

.chart-type-item.active {
  border-color: #409eff;
  background-color: #ecf5ff;
  color: #409eff;
}

.chart-type-item i {
  font-size: 24px;
  margin-bottom: 8px;
}

.chart-type-item span {
  font-size: 14px;
}

.no-config-tip,
.no-data-tip {
  padding: 40px 0;
  text-align: center;
  color: #909399;
}

.chart-preview {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.preview-content {
  min-height: 500px;
  height: 100%;
  display: flex;
  flex-direction: column;
}

.chart-placeholder {
  width: 100%;
  height: 450px;
  background-color: #f5f7fa;
  border-radius: 4px;
}

.hint {
  font-size: 14px;
}

.table-preview {
  overflow-x: auto;
  height: 450px;
}

@media (max-width: 1200px) {
  .chart-edit-content {
    grid-template-columns: 1fr;
    height: auto;
  }
  
  .chart-sidebar {
    max-height: 500px;
  }
}
</style>