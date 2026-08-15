<template>
  <div class="riders-page">
    <el-card>
      <template #header>
        <div class="card-header">
          <span>骑手管理</span>
          <el-button type="primary" @click="showCreateDialog = true">
            <el-icon><Plus /></el-icon>
            新增骑手
          </el-button>
        </div>
      </template>

      <el-table :data="riders" v-loading="loading">
        <el-table-column prop="name" label="姓名" width="120" />
        <el-table-column prop="phone" label="电话" width="130" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)" size="small">
              {{ getStatusLabel(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="位置" width="180">
          <template #default="{ row }">
            {{ row.current_lat?.toFixed(4) }}, {{ row.current_lng?.toFixed(4) }}
          </template>
        </el-table-column>
        <el-table-column label="负载" width="100">
          <template #default="{ row }">
            <el-progress
              :percentage="(row.current_load / row.max_capacity) * 100"
              :stroke-width="10"
            />
          </template>
        </el-table-column>
        <el-table-column prop="today_orders" label="今日单量" width="100" />
        <el-table-column prop="delivery_zone" label="配送区域" width="120" />
        <el-table-column label="最后更新" width="160">
          <template #default="{ row }">
            {{ formatTime(row.last_gps_update) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button
              v-if="row.status === 'offline'"
              size="small"
              type="success"
              @click="goOnline(row)"
            >
              上线
            </el-button>
            <el-button
              v-else
              size="small"
              @click="goOffline(row)"
            >
              下线
            </el-button>
            <el-button
              v-if="row.status !== 'offline'"
              size="small"
              :type="row.status === 'resting' ? 'warning' : 'info'"
              @click="toggleRest(row)"
            >
              {{ row.status === 'resting' ? '恢复' : '休息' }}
            </el-button>
            <el-button size="small" @click="viewRoute(row)">
              路线
            </el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog v-model="showCreateDialog" title="新增骑手" width="500px">
      <el-form :model="newRider" label-width="100px">
        <el-form-item label="姓名">
          <el-input v-model="newRider.name" />
        </el-form-item>
        <el-form-item label="电话">
          <el-input v-model="newRider.phone" />
        </el-form-item>
        <el-form-item label="最大负载">
          <el-input-number v-model="newRider.max_capacity" :min="1" />
        </el-form-item>
        <el-form-item label="配送区域">
          <el-input v-model="newRider.delivery_zone" placeholder="可选" />
        </el-form-item>
        <el-form-item label="初始纬度">
          <el-input-number v-model="newRider.lat" :precision="6" />
        </el-form-item>
        <el-form-item label="初始经度">
          <el-input-number v-model="newRider.lng" :precision="6" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" @click="createRider">确定</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="showRouteDialog" title="骑手路线" width="800px">
      <div class="route-map" ref="routeMap"></div>
      <el-table :data="routePoints" size="small" style="margin-top: 20px;">
        <el-table-column prop="sequence" label="序号" width="60" />
        <el-table-column prop="point_type" label="类型" width="80">
          <template #default="{ row }">
            <el-tag :type="row.point_type === 'pickup' ? 'primary' : 'success'" size="small">
              {{ row.point_type === 'pickup' ? '取货' : '送货' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="位置" width="180">
          <template #default="{ row }">
            {{ row.lat?.toFixed(4) }}, {{ row.lng?.toFixed(4) }}
          </template>
        </el-table-column>
        <el-table-column prop="eta" label="预计到达" width="160">
          <template #default="{ row }">
            {{ formatTime(row.eta) }}
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useDispatchStore } from '@/stores/dispatch'
import { ElMessage } from 'element-plus'
import api from '@/utils/api'
import dayjs from 'dayjs'
import L from 'leaflet'
import { storeToRefs } from 'pinia'

const dispatchStore = useDispatchStore()
const { riders } = storeToRefs(dispatchStore)

const loading = ref(false)
const showCreateDialog = ref(false)
const showRouteDialog = ref(false)
const selectedRider = ref(null)
const routePoints = ref([])
const routeMap = ref(null)
let map = null

const newRider = ref({
  name: '',
  phone: '',
  max_capacity: 5,
  delivery_zone: '',
  lat: 39.9042,
  lng: 116.4074
})

onMounted(() => {
  fetchRiders()
})

async function fetchRiders() {
  loading.value = true
  await dispatchStore.fetchRiders()
  loading.value = false
}

async function createRider() {
  try {
    await api.post('/riders', newRider.value)
    ElMessage.success('骑手创建成功')
    showCreateDialog.value = false
    fetchRiders()
    newRider.value = {
      name: '',
      phone: '',
      max_capacity: 5,
      delivery_zone: '',
      lat: 39.9042,
      lng: 116.4074
    }
  } catch (e) {
    ElMessage.error('创建失败')
  }
}

async function goOnline(rider) {
  try {
    await api.post(`/riders/${rider.id}/online`)
    ElMessage.success('骑手已上线')
    fetchRiders()
  } catch (e) {
    ElMessage.error('操作失败')
  }
}

async function goOffline(rider) {
  try {
    await api.post(`/riders/${rider.id}/offline`)
    ElMessage.success('骑手已下线')
    fetchRiders()
  } catch (e) {
    ElMessage.error('操作失败')
  }
}

async function toggleRest(rider) {
  try {
    const resting = rider.status !== 'resting'
    await api.post(`/riders/${rider.id}/rest`, { resting })
    ElMessage.success(resting ? '骑手已休息' : '骑手已恢复')
    fetchRiders()
  } catch (e) {
    ElMessage.error('操作失败')
  }
}

async function viewRoute(rider) {
  selectedRider.value = rider
  try {
    const res = await api.get(`/riders/${rider.id}/route`)
    routePoints.value = res.data
    showRouteDialog.value = true
    
    setTimeout(() => {
      initRouteMap()
    }, 100)
  } catch (e) {
    ElMessage.error('获取路线失败')
  }
}

function initRouteMap() {
  if (!routeMap.value) return
  
  if (map) {
    map.remove()
  }
  
  map = L.map(routeMap.value).setView([39.9042, 116.4074], 12)
  
  L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png').addTo(map)
  
  if (routePoints.value.length > 0) {
    const latlngs = routePoints.value.map(p => [p.lat, p.lng])
    L.polyline(latlngs, { color: '#409eff', weight: 3 }).addTo(map)
    
    routePoints.value.forEach((point, index) => {
      const icon = L.divIcon({
        className: 'custom-marker',
        html: `<div style="background: ${point.point_type === 'pickup' ? '#409eff' : '#67c23a'}; 
               width: 25px; height: 25px; border-radius: 50%; display: flex; 
               align-items: center; justify-content: center; color: white; 
               font-weight: bold; font-size: 12px;">${index + 1}</div>`,
        iconSize: [25, 25],
        iconAnchor: [12.5, 12.5]
      })
      
      L.marker([point.lat, point.lng], { icon }).addTo(map)
    })
    
    map.fitBounds(latlngs, { padding: [50, 50] })
  }
}

function getStatusType(status) {
  switch (status) {
    case 'idle': return 'success'
    case 'delivering': return 'warning'
    case 'resting': return 'info'
    case 'offline': return 'info'
    default: return 'info'
  }
}

function getStatusLabel(status) {
  switch (status) {
    case 'idle': return '空闲'
    case 'delivering': return '配送中'
    case 'resting': return '休息'
    case 'offline': return '离线'
    default: return status
  }
}

function formatTime(time) {
  return time ? dayjs(time).format('YYYY-MM-DD HH:mm:ss') : ' - '
}
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.route-map {
  width: 100%;
  height: 300px;
}

:deep(.custom-marker) {
  background: transparent;
  border: none;
}
</style>
