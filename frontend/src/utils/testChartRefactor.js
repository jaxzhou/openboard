// 测试重构后的图表功能
import { getChartConfigByType } from './chartConfigFactory.js'
import { getChartDataByType } from '../data/chartMockData.js'

// 测试函数
export const testChartRefactor = () => {
  console.log('测试图表重构...')
  
  // 测试配置生成
  const lineConfig = getChartConfigByType('line', 300, true, {})
  console.log('折线图配置:', lineConfig)
  
  // 测试数据生成
  const lineData = getChartDataByType('line')
  console.log('折线图数据:', lineData)
  
  // 测试所有图表类型
  const chartTypes = ['line', 'bar', 'pie', 'scatter', 'radar', 'gauge', 'area']
  chartTypes.forEach(type => {
    const config = getChartConfigByType(type, 300, true, {})
    const data = getChartDataByType(type)
    console.log(`${type}图表 - 配置:`, !!config, '数据:', !!data)
  })
  
  console.log('图表重构测试完成')
}