// 图表模拟数据文件

// 折线图/面积图数据 - VueUiXy 格式
export const lineChartData = [
  {
    name: "销售额",
    type: "line",
    dataLabels: true,
    series: [120, 150, 180, 200, 170, 220]
  }
]

// 面积图数据
export const areaChartData = [
  {
    name: "销售额",
    type: "line",
    useArea: true,
    dataLabels: true,
    series: [120, 150, 180, 200, 170, 220]
  }
]

// 垂直柱状图数据 - VueUiXy 格式 (使用VueUiXY组件)
export const verticalBarChartData = [
  {
    name: "销售额",
    type: "bar",
    dataLabels: true,
    series: [450, 380, 520, 290, 410, 350]
  }
]

// 水平柱状图数据 - VueUiHorizontalBar 格式
export const horizontalBarChartData = [
  {
    name: "产品A",
    value: 450
  },
  {
    name: "产品B",
    value: 380
  },
  {
    name: "产品C",
    value: 520
  },
  {
    name: "产品D",
    value: 290
  }
]

// 柱状图数据 (默认为垂直柱状图)
export const barChartData = verticalBarChartData

// 饼图数据 - VueUiDonut 格式
export const pieChartData = [
  { name: '类别A', values: [30] },
  { name: '类别B', values: [25] },
  { name: '类别C', values: [20] },
  { name: '类别D', values: [15] },
  { name: '其他', values: [10] }
]

// 散点图数据 - VueUiScatter 格式
export const scatterChartData = [
  {
    name: "系列1",
    values: Array.from({ length: 15 }, () => ({
      x: Math.random() * 100,
      y: Math.random() * 100
    }))
  },
  {
    name: "系列2", 
    values: Array.from({ length: 12 }, () => ({
      x: Math.random() * 100,
      y: Math.random() * 100
    }))
  },
  {
    name: "系列3",
    values: Array.from({ length: 10 }, () => ({
      x: Math.random() * 100,
      y: Math.random() * 100
    }))
  }
]

// 雷达图数据 - VueUiRadar 格式
export const radarChartData = {
  categories: [
    {
      name: "技术能力",
      color: "#5f8bee"
    },
    {
      name: "沟通协调",
      color: "#42d392"
    },
    {
      name: "创新思维",
      color: "#ff6400"
    },
    {
      name: "执行效率",
      color: "#ff6b9d"
    },
    {
      name: "团队协作",
      color: "#4ecdc4"
    }
  ],
  series: [
    {
      name: "个人表现",
      values: [85, 75, 90, 80, 70],
      color: "#5f8bee",
      target: 100
    },
    {
      name: "团队平均",
      values: [70, 80, 75, 85, 90],
      color: "#42d392",
      target: 100
    },
    {
      name: "公司平均",
      values: [75, 70, 75, 85, 80],
      color: "#42d392",
      target: 100
    },
    {
      name: "部门目标",
      values: [80, 85, 85, 90, 85],
      color: "#ff6400",
      target: 100
    },
    {
      name: "行业标杆",
      values: [95, 90, 95, 95, 95],
      color: "#ff6b9d",
      target: 100
    }
  ]
}

// 仪表盘数据 - VueUiGauge 格式
export const gaugeChartData = {
  base: 10000,
  value: 4.2,
  series: [
    {
      from: 1,
      to: 3,
      color: "#ff6400",
      name: '需要改进'
    },
    {
      from: 3,
      to: 4,
      color: "#5f8bee",
      name: '表现良好'
    },
    {
      from: 4,
      to: 5,
      color: "#42d392",
      name: '表现优秀'
    }
  ]
}

// KPI数据 - 自定义格式
export const kpiChartData = [
  { value: 125680, date: '2024-01' },
  { value: 118450, date: '2023-12' }
]

// 表格数据 - 自定义格式
export const tableChartData = [
  { id: 1, name: '张三', department: '技术部', score: 85 },
  { id: 2, name: '李四', department: '销售部', score: 92 },
  { id: 3, name: '王五', department: '市场部', score: 78 },
  { id: 4, name: '赵六', department: '技术部', score: 88 }
]

// 根据图表类型获取模拟数据
export const getChartDataByType = (chartType) => {
  const dataMap = {
    line: lineChartData,
    area: areaChartData,
    bar: barChartData, // 默认垂直柱状图
    vertical_bar: verticalBarChartData,
    horizontal_bar: horizontalBarChartData,
    pie: pieChartData,
    donut: pieChartData,
    scatter: scatterChartData,
    radar: radarChartData,
    gauge: gaugeChartData,
    kpi: kpiChartData,
    table: tableChartData
  }
  
  return dataMap[chartType] || []
}