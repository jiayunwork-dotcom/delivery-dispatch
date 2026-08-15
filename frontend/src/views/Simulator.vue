<template>
  <div class="simulator-page">
    <el-row :gutter="20">
      <el-col :span="12">
        <el-card>
          <template #header>
            <div class="card-header">
              <span>模拟器控制</span>
              <el-tag :type="simulatorRunning ? 'success' : 'info'">
                {{ simulatorRunning ? '运行中' : '已停止' }}
              </el-tag>
            </div>
          </template>

          <el-form :model="config" label-width="120px">
            <el-form-item label="每分钟订单数">
              <el-slider
                v-model="config.orders_per_minute"
                :min="0.5"
                :max="10"
                :step="0.5"
                show-input
              />
            </el-form-item>
            <el-form-item label="骑手数量">
              <el-input-number v-model="config.num_riders" :min="1" :max="50" />
            </el-form-item>
            <el-form-item label="模拟区域半径(km)">
              <el-input-number v-model="config.radius_km" :min="1" :max="20" />
            </el-form-item>
            <el-form-item label="中心纬度">
              <el-input-number v-model="config.center_lat" :precision="6" />
            </el-form-item>
            <el-form-item label="中心经度">
              <el-input-number v-model="config.center_lng" :precision="6" />
            </el-form-item>
            <el-form-item label="派单策略">
              <el-select v-model="strategy">
                <el-option label="贪心策略" value="greedy" />
                <el-option label="全局优化(匈牙利)" value="hungarian" />
              </el-select>
            </el-form-item>
            <el-divider content-position="left">高峰时段</el-divider>
            <el-form-item label="启用午高峰">
              <el-switch v-model="enableLunchPeak" />
            </el-form-item>
            <el-form-item label="启用晚高峰">
              <el-switch v-model="enableDinnerPeak" />
            </el-form-item>
            <el-form-item>
              <el-button
                v-if="!simulatorRunning"
                type="primary"
                @click="startSimulator"
              >
                <el-icon><VideoPlay /></el-icon>
                启动模拟
              </el-button>
              <el-button
                v-else
                type="danger"
                @click="stopSimulator"
              >
                <el-icon><VideoPause /></el-icon>
                停止模拟
              </el-button>
              <el-button @click="setStrategy">设置策略</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-col>

      <el-col :span="12">
        <el-card style="margin-bottom: 20px;">
          <template #header>
            <span>实时状态</span>
          </template>
          <el-descriptions :column="2" border>
            <el-descriptions-item label="今日订单">
              {{ kpi.total_orders || 0 }}
            </el-descriptions-item>
            <el-descriptions-item label="已完成">
              {{ kpi.completed_orders || 0 }}
            </el-descriptions-item>
            <el-descriptions-item label="准时率">
              {{ (kpi.on_time_rate || 0).toFixed(1) }}%
            </el-descriptions-item>
            <el-descriptions-item label="平均时长">
              {{ (kpi.avg_delivery_time || 0).toFixed(1) }}分钟
            </el-descriptions-item>
            <el-descriptions-item label="活跃骑手">
              {{ kpi.active_riders || 0 }}
            </el-descriptions-item>
            <el-descriptions-item label="平均负载">
              {{ (kpi.avg_rider_load || 0).toFixed(1) }}
            </el-descriptions-item>
          </el-descriptions>
        </el-card>

        <el-card>
          <template #header>
            <span>策略对比</span>
          </template>
          <div class="strategy-compare">
            <div class="compare-item">
              <h4>贪心策略</h4>
              <p>优点: 响应快,适合实时场景</p>
              <p>缺点: 可能局部最优</p>
              <p>适用: 高并发订单流</p>
            </div>
            <div class="compare-item">
              <h4>匈牙利算法</h4>
              <p>优点: 全局最优匹配</p>
              <p>缺点: 计算复杂度高</p>
              <p>适用: 批处理派单</p>
            </div>
          </div>
        </el-card>

        <el-card style="margin-top: 20px;">
          <template #header>
            <span>使用说明</span>
          </template>
          <el-timeline>
            <el-timeline-item
              timestamp="1. 启动服务"
              placement="top"
            >
              先确保后端服务正常运行
            </el-timeline-item>
            <el-timeline-item
              timestamp="2. 配置参数"
              placement="top"
            >
              设置订单生成速率、骑手数量等
            </el-timeline-item>
            <el-timeline-item
              timestamp="3. 选择策略"
              placement="top"
            >
              选择贪心或匈牙利算法
            </el-timeline-item>
            <el-timeline-item
              timestamp="4. 启动模拟"
              placement="top"
            >
              点击启动开始模拟
            </el-timeline-item>
            <el-timeline-item
              timestamp="5. 查看效果"
              placement="top"
            >
              在调度面板查看实时数据
            </el-timeline-item>
          </el-timeline>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { storeToRefs } from 'pinia'
import { useDispatchStore } from '@/stores/dispatch'
import { ElMessage } from 'element-plus'
import api from '@/utils/api'

const dispatchStore = useDispatchStore()
const { kpi } = storeToRefs(dispatchStore)

const simulatorRunning = ref(false)
const strategy = ref('greedy')
const enableLunchPeak = ref(true)
const enableDinnerPeak = ref(true)

const config = ref({
  orders_per_minute: 2,
  num_riders: 10,
  radius_km: 5,
  center_lat: 39.9042,
  center_lng: 116.4074,
  hotspots: [],
  peak_hours: []
})

onMounted(() => {
  checkStatus()
  dispatchStore.fetchKPI()
})

async function checkStatus() {
  try {
    const res = await api.get('/dispatch/simulator/status')
    simulatorRunning.value = res.data.running
  } catch (e) {
    console.error('Check status error:', e)
  }
}

async function startSimulator() {
  try {
    const peakHours = []
    if (enableLunchPeak.value) {
      peakHours.push({ start_hour: 11, end_hour: 13, multiplier: 2 })
    }
    if (enableDinnerPeak.value) {
      peakHours.push({ start_hour: 17, end_hour: 19, multiplier: 2.5 })
    }

    await api.post('/dispatch/simulator/start', {
      ...config.value,
      peak_hours: peakHours
    })
    simulatorRunning.value = true
    ElMessage.success('模拟器已启动')
  } catch (e) {
    ElMessage.error('启动失败')
  }
}

async function stopSimulator() {
  try {
    await api.post('/dispatch/simulator/stop')
    simulatorRunning.value = false
    ElMessage.success('模拟器已停止')
  } catch (e) {
    ElMessage.error('停止失败')
  }
}

async function setStrategy() {
  try {
    await api.post('/dispatch/strategy', { strategy: strategy.value })
    ElMessage.success('策略已设置')
  } catch (e) {
    ElMessage.error('设置失败')
  }
}
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.strategy-compare {
  display: flex;
  gap: 20px;
}

.compare-item {
  flex: 1;
  padding: 15px;
  background: #f5f7fa;
  border-radius: 4px;
}

.compare-item h4 {
  margin: 0 0 10px 0;
  color: #409eff;
}

.compare-item p {
  margin: 5px 0;
  font-size: 13px;
  color: #606266;
}
</style>
