// 图表配置工厂
import {
  createLineChartConfig,
  createAreaChartConfig,
  createBarChartConfig,
  createVerticalBarChartConfig,
  createHorizontalBarChartConfig,
  createPieChartConfig,
  createScatterChartConfig,
  createRadarChartConfig,
  createGaugeChartConfig
} from '../config/chartConfigs.js'

// 根据图表类型获取配置
export const getChartConfigByType = (chartType, height, previewMode = true, userConfig = {}) => {
  const configMap = {
    line: () => createLineChartConfig(height, previewMode, userConfig),
    area: () => createAreaChartConfig(height, previewMode, userConfig),
    bar: () => createBarChartConfig(height, previewMode, userConfig), // 默认垂直柱状图
    vertical_bar: () => createVerticalBarChartConfig(height, previewMode, userConfig),
    horizontal_bar: () => createHorizontalBarChartConfig(height, previewMode, userConfig),
    pie: () => createPieChartConfig(height, previewMode, userConfig),
    donut: () => createPieChartConfig(height, previewMode, userConfig),
    scatter: () => createScatterChartConfig(height, previewMode, userConfig),
    radar: () => createRadarChartConfig(height, previewMode, userConfig),
    gauge: () => createGaugeChartConfig(height, previewMode, userConfig)
  }
  
  const configFactory = configMap[chartType]
  return configFactory ? configFactory() : {}
}