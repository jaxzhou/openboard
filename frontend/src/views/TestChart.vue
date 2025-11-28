<template>
  <div class="test-chart" style="padding: 20px;">
    <h2>Vue-Data-UI 组件测试</h2>
    
    <div style="margin-bottom: 40px;">
      <h3>折线图测试</h3>
      <VueUiXy :config="lineConfig" :dataset="lineData" />
    </div>
    
    <div style="margin-bottom: 40px;">
      <h3>柱状图测试</h3>
      <VueUiVerticalBar :config="barConfig" :dataset="barData" />
    </div>
    
    <div style="margin-bottom: 40px;">
      <h3>饼图测试</h3>
      <VueUiDonut :config="pieConfig" :dataset="pieData" />
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { VueUiXy, VueUiVerticalBar, VueUiDonut } from 'vue-data-ui'

// 折线图数据
const lineData = ref([
  {
    name: "销售额",
    type: "line",
    dataLabels: true,
    series: [120, 150, 180, 200, 170, 220]
  }
])

const lineConfig = ref({
  style: {
    fontFamily: 'inherit',
    chart: {
      width: 600,
      height: 400
    }
  },
  // 添加X轴标签
  labels: ['1月', '2月', '3月', '4月', '5月', '6月']
})

// 柱状图数据
const barData = ref([
  { name: '产品A', value: 120 },
  { name: '产品B', value: 150 },
  { name: '产品C', value: 180 },
  { name: '产品D', value: 200 }
])

const barConfig = ref({
  style: {
    fontFamily: 'inherit',
    chart: {
      width: 600,
      height: 400
    }
  }
})

// 饼图数据
const pieData = ref([
  { name: '类别A', values: [30] },
  { name: '类别B', values: [45] },
  { name: '类别C', values: [25] }
])

const pieConfig = ref({
  style: {
    fontFamily: 'inherit',
    chart: {
      width: 400,
      height: 400
    }
  }
})
</script>