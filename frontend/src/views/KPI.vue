<template>
  <div class="kpi-page">
    <el-row :gutter="20" class="kpi-overview">
      <el-col :span="6">
        <el-card class="kpi-card">
          <div class="kpi-value" :style="{ color: getRateColor(dispatchStore.kpi.on_time_rate) }">
            {{ dispatchStore.kpi.on_time_rate?.toFixed(1) }}%
          </div>
          <div class="kpi-label">准时率</div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="kpi-card">
          <div class="kpi-value">{{ dispatchStore.kpi.avg_delivery_time?.toFixed(1) }}</div>
          <div class="kpi-label">平均配送时长(分钟)</div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="kpi-card">
          <div class="kpi-value">{{ dispatchStore.kpi.avg_rider_load?.toFixed(1) }}</div>
          <div class="kpi-label">骑手平均负载</div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="kpi-card">
          <div class="kpi-value">{{ dispatchStore.kpi.active_riders }}</div>
          <div class="kpi-label">活跃骑手</div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px;">
      <el-col :span="16">
        <el-card>
          <template #header>
            <span>今日订单趋势</span>
          </template>
          <v-chart class="chart" :option="trendChartOption" autoresize />
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card>
          <template #header>
            <span>骑手绩效排名</span>
          </template>
          <el-table :data="riderPerformance" size="small">
            <el-table-column type="index" label="#" width="50" />
            <el-table-column prop="rider_name" label="姓名" width="100" />
            <el-table-column prop="total_orders" label="单量" width="80" />
            <el-table-column prop="on_time_rate" label="准时率" width="90">
              <template #default="{ row }">
                {{ row.on_time_rate?.toFixed(1) }}%
              </template>
            </el-table-column>
            <el-table-column prop="avg_delivery_time" label="时长" width="80">
              <template #default="{ row }">
                {{ row.avg_delivery_time?.toFixed(1) }}
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px;">
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>准时率分布</span>
          </template>
          <v-chart class="chart" :option="onTimeChartOption" autoresize />
        </el-card>
      </el-col>
      <el-col :span="12">
        <el-card>
          <template #header>
            <span>订单状态统计</span>
          </template>
          <v-chart class="chart" :option="statusChartOption" autoresize />
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useDispatchStore } from '@/stores/dispatch'
import api from '@/utils/api'
import VChart from 'vue-echarts'
import { use } from 'echarts/core'
import { CanvasRenderer } from 'echarts/renderers'
import { LineChart, PieChart, BarChart } from 'echarts/charts'
import {
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent
} from 'echarts/components'
import 'echarts/lib/chart/line'

use([
  CanvasRenderer,
  LineChart,
  PieChart,
  BarChart,
  TitleComponent,
  TooltipComponent,
  LegendComponent,
  GridComponent
])

const dispatchStore = useDispatchStore()

const riderPerformance = ref([])
const historicalKPI = ref([])

onMounted(async () => {
  await dispatchStore.fetchKPI()
  await dispatchStore.fetchAllOrders()
  await fetchRiderPerformance()
})

async function fetchRiderPerformance() {
  try {
    const res = await api.get('/dispatch/kpi/riders')
    riderPerformance.value = res.data
  } catch (e) {
    console.error('Fetch rider performance error:', e)
  }
}

function getRateColor(rate) {
  if (!rate) return '#909399'
  if (rate >= 95) return '#67c23a'
  if (rate >= 85) return '#e6a23c'
  return '#f56c6c'
}

const trendChartOption = computed(() => {
  const hours = Array.from({ length: 24 }, (_, i) => `${i}:00`)
  const data = Array(24).fill(0)
  
  const today = new Date().toDateString()
  const orders = dispatchStore.allOrders || []
  orders.forEach(order => {
    const orderDate = new Date(order.created_at)
    if (orderDate.toDateString() === today) {
      data[orderDate.getHours()]++
    }
  })
  
  return {
    tooltip: { trigger: 'axis' },
    xAxis: {
      type: 'category',
      data: hours
    },
    yAxis: {
      type: 'value'
    },
    series: [{
      data,
      type: 'line',
      smooth: true,
      areaStyle: {}
    }]
  }
})

const onTimeChartOption = computed(() => {
  const kpi = dispatchStore.kpi || {}
  const onTime = kpi.completed_orders > 0 
    ? (kpi.on_time_rate / 100 * kpi.completed_orders) 
    : 0
  const late = (kpi.completed_orders || 0) - onTime
  
  return {
    tooltip: { trigger: 'item' },
    legend: { bottom: '5%' },
    series: [{
      type: 'pie',
      radius: ['40%', '70%'],
      data: [
        { value: Math.max(0, onTime), name: '准时送达', itemStyle: { color: '#67c23a' } },
        { value: Math.max(0, late), name: '超时送达', itemStyle: { color: '#f56c6c' } }
      ]
    }]
  }
})

const statusChartOption = computed(() => {
  const statusCount = {
    pending: 0,
    assigned: 0,
    picking: 0,
    delivering: 0,
    delivered: 0,
    cancelled: 0
  }
  
  const orders = dispatchStore.allOrders || []
  orders.forEach(order => {
    if (statusCount[order.status] !== undefined) {
      statusCount[order.status]++
    }
  })
  
  return {
    tooltip: { trigger: 'axis' },
    xAxis: {
      type: 'category',
      data: ['待分配', '已分配', '取货中', '配送中', '已送达', '已取消']
    },
    yAxis: {
      type: 'value'
    },
    series: [{
      type: 'bar',
      data: [
        { value: statusCount.pending, itemStyle: { color: '#909399' } },
        { value: statusCount.assigned, itemStyle: { color: '#409eff' } },
        { value: statusCount.picking, itemStyle: { color: '#e6a23c' } },
        { value: statusCount.delivering, itemStyle: { color: '#f0a020' } },
        { value: statusCount.delivered, itemStyle: { color: '#67c23a' } },
        { value: statusCount.cancelled, itemStyle: { color: '#f56c6c' } }
      ]
    }]
  }
})
</script>

<style scoped>
.kpi-overview {
  margin-bottom: 20px;
}

.chart {
  height: 300px;
}
</style>
